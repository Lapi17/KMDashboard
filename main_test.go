package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestEnvLinks(t *testing.T) {
	l := parseEnvLinks([]string{"KMD_LINK_2=B|https://b.example", "KMD_LINK_1=A|https://a.example|desc|icon=🎬|check=http://10.0.0.5:1", "KMD_LINKS=c.example; X|javascript:alert(1);Y|https://u:p@y.example", "KMD_LINK_3="})
	if len(l) != 3 || l[0].URL != "https://c.example" || l[1].Name != "A" || l[1].Desc != "desc" || l[1].Icon != "🎬" || l[1].CheckURL != "http://10.0.0.5:1" || l[2].Name != "B" {
		t.Fatalf("%+v", l)
	}
}

func TestMergeEnv(t *testing.T) {
	c := defaultConfig()
	p := func(s string) []envLink { return parseEnvLinks([]string{"KMD_LINKS=" + s}) }
	old := mergeEnv(&c, nil, p("A|https://a.example;B|https://b.example"))
	c.Links[0].Name = "Edited"
	old = mergeEnv(&c, old, p("A|https://a.example;B|https://b.example"))
	if c.Links[0].Name != "Edited" || len(c.Links) != 2 {
		t.Fatal("an unchanged setting must not undo the edit", c.Links)
	}
	c.Links = c.Links[1:] // deleted on the admin page
	old = mergeEnv(&c, old, p("A|https://a.example;New|https://b.example;C|https://c.example"))
	if len(c.Links) != 2 || c.Links[0].Name != "New" || c.Links[1].Name != "C" {
		t.Fatal(c.Links)
	}
	mergeEnv(&c, old, nil)
	if len(c.Links) != 0 {
		t.Fatal("removed settings must remove their links", c.Links)
	}
}

func testServer(t *testing.T) *server {
	t.Setenv("KMD_ADMIN_PASSWORD", "correct horse")
	s, err := newServer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func call(h http.Handler, method, path, body string, hd ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "192.168.0.5:1234"
	for i := 0; i+1 < len(hd); i += 2 {
		if hd[i] == "Remote" {
			r.RemoteAddr = hd[i+1]
		} else {
			r.Header.Set(hd[i], hd[i+1])
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestPublicHidesPrivateData(t *testing.T) {
	s := testServer(t)
	c := defaultConfig()
	c.Title = "</script><script>alert(1)</script>"
	c.Widgets = []Widget{{Type: "clock", Size: 2, Text: "leftover-secret"}}
	c.Links = []Link{{ID: "a1", Name: "LAN", URL: "http://192.168.77.1:99", Check: true},
		{ID: "a2", Name: "Web", URL: "https://web.example", CheckURL: "http://10.9.8.7", Check: true}, {ID: "a3", Name: "HiddenOne", URL: "https://hid.example", Hidden: true}}
	c, probs := normalize(c)
	if len(probs) != 0 {
		t.Fatal(probs)
	}
	s.st.Config, s.v = c, version(c)
	s.mon.sample(time.Now())
	for _, p := range []string{"/", "/api/config", "/api/data?r=24h"} {
		w := call(s.public(), "GET", p, "")
		if w.Code != 200 {
			t.Fatal(p, w.Code)
		}
		for _, bad := range []string{"192.168.77", "10.9.8.7", "hid.example", "HiddenOne", "leftover-secret", "<script>alert", `"cpu":`, `"up":`, `"disks"`} {
			if strings.Contains(w.Body.String(), bad) {
				t.Errorf("%s contains %q", p, bad)
			}
		}
	}
	for _, p := range []string{"/preview", "/api/login", "/api/upload", "/assets/admin.js", "/img/../config.json", "/config.json"} {
		if w := call(s.public(), "GET", p, ""); w.Code < 300 {
			t.Error("public port serves", p)
		}
	}
	if w := call(s.public(), "PUT", "/api/config", "{}", "X-KMD", "1"); w.Code < 400 {
		t.Error("public port accepts changes")
	}
}

func TestAdminAccess(t *testing.T) {
	s := testServer(t)
	h := s.admin()
	for _, p := range []string{"/api/config", "/preview", "/api/data", "/img/x.png"} {
		if w := call(h, "GET", p, ""); w.Code != 401 {
			t.Error(p, w.Code)
		}
	}
	if w := call(h, "GET", "/", "", "Remote", "8.8.8.8:1"); w.Code != 403 {
		t.Error("internet address", w.Code)
	}
	if w := call(h, "GET", "/", "", "Cf-Connecting-Ip", "8.8.8.8"); w.Code != 403 {
		t.Error("tunnel", w.Code)
	}
	if w := call(h, "POST", "/api/login", `{"password":"correct horse"}`); w.Code != 403 {
		t.Error("missing header", w.Code)
	}
	w := call(h, "POST", "/api/login", `{"password":"correct horse"}`, "X-KMD", "1")
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	ck := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	b, _ := json.Marshal(defaultConfig())
	if w := call(h, "PUT", "/api/config", string(b), "X-KMD", "1", "Cookie", ck, "X-KMD-Base", "old"); w.Code != 409 {
		t.Error("stale base", w.Code)
	}
	if w := call(h, "PUT", "/api/config", string(b), "X-KMD", "1", "Cookie", ck, "X-KMD-Base", s.v); w.Code != 200 {
		t.Error(w.Code, w.Body)
	}
	if w := call(h, "POST", "/api/upload", "<svg onload=alert(1)>", "X-KMD", "1", "Cookie", ck); w.Code != 415 {
		t.Error("svg upload", w.Code)
	}
	s.fails["192.168.0.5"] = &failure{8, time.Now()}
	if w := call(h, "POST", "/api/login", `{"password":"correct horse"}`, "X-KMD", "1"); w.Code != 429 {
		t.Error("no limit", w.Code)
	}
}

func TestRing(t *testing.T) {
	r := newRing(10)
	r.add(1000, point{10, math.NaN(), 50})
	r.add(1002, point{20, 40, 50})
	r.add(1030, point{5, 5, 5})
	if len(r.CPU) != 4 || r.CPU[0] != 15 || r.Temp[0] != 40 || !math.IsNaN(float64(r.CPU[1])) {
		t.Fatal(r.CPU, r.Temp)
	}
	r.add(1000+10*slots*3, point{1, 1, 1})
	if len(r.CPU) != 1 {
		t.Fatal(len(r.CPU))
	}
}

func TestCheck(t *testing.T) {
	code := 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
	for c, ok := range map[int]bool{200: true, 401: true, 404: false, 502: false} {
		code = c
		if (checkURL(srv.URL, true) == nil) != ok {
			t.Error(c)
		}
	}
	if checkURL(strings.Replace(srv.URL, "http", "tcp", 1), true) != nil {
		t.Error("tcp")
	}
	srv.Close()
	if checkURL(srv.URL, true) == nil {
		t.Error("closed")
	}
}
