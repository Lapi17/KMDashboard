// KM Dashboard: a public home server page (live charts, link list with status) and a private admin page on another port.
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed web
var webFS embed.FS

const (
	publicAddr = ":8080"
	adminAddr  = ":8081"
	sessionTTL = 7 * 24 * time.Hour
	cookieName = "kmd_admin"
)

var pages = template.Must(template.ParseFS(webFS, "web/index.html", "web/admin.html"))

type cached struct {
	tick     int64
	v        string
	raw, zip []byte
}

type failure struct {
	n     int
	since time.Time
}

type server struct {
	dir      string
	mon      *monitor
	password [32]byte
	remote   bool // KMD_ADMIN_REMOTE=true: the admin page also answers through a proxy or from the internet

	mu       sync.Mutex
	st       stored
	v        string
	draft    *Config
	draftAt  time.Time
	cache    map[string]cached
	sessions map[string]time.Time
	fails    map[string]*failure
}

func version(c Config) string {
	b, _ := json.Marshal(c)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:6])
}

func (s *server) current() (Config, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.st.Config, s.v
}

// ---- common

func headers(w http.ResponseWriter, csp string) {
	h := w.Header()
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cache-Control", "no-store")
}

func sendJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	sendJSON(w, code, map[string]string{"error": msg})
}

var assetTypes = map[string]string{".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
	".woff2": "font/woff2", ".svg": "image/svg+xml", ".png": "image/png"}

func asset(names ...string) http.HandlerFunc {
	allowed := map[string]bool{}
	for _, n := range names {
		allowed[n] = true
	}
	return func(w http.ResponseWriter, r *http.Request) {
		n := r.PathValue("file")
		if !allowed[n] {
			http.NotFound(w, r)
			return
		}
		b, err := webFS.ReadFile("web/" + n)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", assetTypes[filepath.Ext(n)])
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Write(b)
	}
}

var assetVersion = func() string {
	h := sha256.New()
	for _, n := range []string{"app.js", "app.css", "admin.js", "admin.css"} {
		b, _ := webFS.ReadFile("web/" + n)
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)[:5])
}()

func (s *server) image(allowed func(string) bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n := r.PathValue("file")
		g := imgRef.FindStringSubmatch("img:" + n)
		if g == nil || !allowed(n) {
			http.NotFound(w, r)
			return
		}
		b, err := os.ReadFile(filepath.Join(s.dir, "img", n))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", map[string]string{"png": "image/png", "jpg": "image/jpeg", "webp": "image/webp", "gif": "image/gif"}[g[2]])
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(b)
	}
}

type pageData struct {
	Title, Desc, Lang, URL, V string
	Index                     bool
	Config                    template.JS
}

func (s *server) page(w http.ResponseWriter, name string, c Config, v string) {
	j, _ := json.Marshal(c.publicView(v)) // < > & are written as <, so the block cannot be closed from inside
	lang := c.Lang
	if lang == "auto" {
		lang = "en"
	}
	var b bytes.Buffer
	if err := pages.ExecuteTemplate(&b, name, pageData{c.Title, strings.ReplaceAll(c.Subtitle, "\n", " "), lang, c.PublicURL, assetVersion, c.Index, template.JS(j)}); err != nil {
		http.Error(w, "error", 500)
		log.Print(err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(b.Bytes())
}

func pageCSP(c Config, ancestors string) string {
	frames := "'none'"
	var hosts []string
	for _, w := range c.Widgets {
		if u, err := url.Parse(w.URL); w.Type == "embed" && err == nil && u.Host != "" && !strings.ContainsAny(u.Host, " ;,'\"") {
			hosts = append(hosts, "https://"+u.Host)
		}
	}
	if len(hosts) > 0 {
		frames = strings.Join(hosts, " ")
	}
	if ancestors != "'none'" {
		frames = "https:" // preview: the draft changes without a reload
	}
	return "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self'; " +
		"base-uri 'none'; form-action 'none'; frame-src " + frames + "; frame-ancestors " + ancestors
}

func ranged(r *http.Request) string { return oneOf(r.URL.Query().Get("r"), "1h", "5m", "24h") }

func (s *server) sendData(w http.ResponseWriter, r *http.Request, c cached) {
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Vary", "Accept-Encoding")
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		w.Write(c.zip)
		return
	}
	w.Write(c.raw)
}

// ---- public port: read-only, no sign-in, no input besides the time range

func (s *server) public() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c, v := s.current()
		w.Header().Set("Content-Security-Policy", pageCSP(c, "'none'"))
		if !c.Index {
			w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		}
		s.page(w, "index.html", c, v)
	})
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		c, v := s.current()
		sendJSON(w, 200, c.publicView(v))
	})
	mux.HandleFunc("GET /api/data", func(w http.ResponseWriter, r *http.Request) {
		rng := ranged(r)
		s.mon.mu.Lock()
		tick := s.mon.tick
		s.mon.mu.Unlock()
		s.mu.Lock()
		e, ok := s.cache[rng]
		if !ok || e.tick != tick || e.v != s.v {
			raw, err := json.Marshal(s.mon.data(s.st.Config, s.v, rng))
			if err != nil {
				s.mu.Unlock()
				fail(w, 500, "error")
				return
			}
			var z bytes.Buffer
			g := gzip.NewWriter(&z)
			g.Write(raw)
			g.Close()
			e = cached{tick, s.v, raw, z.Bytes()}
			s.cache[rng] = e
		}
		s.mu.Unlock()
		s.sendData(w, r, e)
	})
	mux.HandleFunc("GET /img/{file}", s.image(func(n string) bool {
		c, _ := s.current()
		return c.images()[n]
	}))
	mux.HandleFunc("GET /assets/{file}", asset("app.js", "app.css", "icon.svg", "hanken-latin.woff2", "hanken-latin-ext.woff2"))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers(w, "default-src 'none'; frame-ancestors 'none'")
		mux.ServeHTTP(w, r)
	})
}

// ---- admin port

func clientIP(r *http.Request) string {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	return h
}

func (s *server) session(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.sessions[c.Value]
	if ok && time.Now().After(t) {
		delete(s.sessions, c.Value)
		return false
	}
	return ok
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil {
		fail(w, 400, "Bad request.")
		return
	}
	ip, now := clientIP(r), time.Now()
	got := sha256.Sum256([]byte(in.Password))
	s.mu.Lock()
	for k, f := range s.fails {
		if now.Sub(f.since) > 10*time.Minute {
			delete(s.fails, k)
		}
	}
	f := s.fails[ip]
	if f != nil && f.n >= 8 {
		s.mu.Unlock()
		fail(w, 429, "Too many failed attempts. Try again in 10 minutes.")
		return
	}
	if subtle.ConstantTimeCompare(got[:], s.password[:]) != 1 {
		if f == nil {
			f = &failure{}
			s.fails[ip] = f
		}
		f.n++
		f.since = now
		s.mu.Unlock()
		time.Sleep(500 * time.Millisecond)
		fail(w, 401, "Wrong password.")
		return
	}
	delete(s.fails, ip)
	for k, t := range s.sessions {
		if now.After(t) {
			delete(s.sessions, k)
		}
	}
	tok := rand.Text() + rand.Text()
	s.sessions[tok] = now.Add(sessionTTL)
	s.mu.Unlock()
	s.setCookie(w, r, tok, int(sessionTTL.Seconds()))
	sendJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) setCookie(w http.ResponseWriter, r *http.Request, v string, age int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: v, Path: "/", MaxAge: age, HttpOnly: true,
		SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"})
}

func (s *server) readConfig(w http.ResponseWriter, r *http.Request) (Config, bool) {
	c := defaultConfig()
	c.Widgets = nil
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&c); err != nil {
		fail(w, 400, "These settings cannot be read.")
		return c, false
	}
	return c, true
}

func (s *server) upload(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
	if err != nil {
		fail(w, 413, "The image is too large.")
		return
	}
	ext := map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp", "image/gif": "gif"}[http.DetectContentType(b)]
	if ext == "" {
		fail(w, 415, "Only PNG, JPEG, WebP and GIF images can be used.")
		return
	}
	h := sha256.Sum256(b)
	n := hex.EncodeToString(h[:16]) + "." + ext
	dir := filepath.Join(s.dir, "img")
	err = os.MkdirAll(dir, 0o700)
	if err == nil {
		s.pruneImages(n)
		err = writeFile(filepath.Join(dir, n), b)
	}
	if err != nil {
		log.Print(err)
		fail(w, 500, "The image could not be saved. Check the data folder.")
		return
	}
	sendJSON(w, 200, map[string]string{"image": "img:" + n})
}

// pruneImages removes files older than a day that neither the page nor the draft uses
func (s *server) pruneImages(keep string) {
	s.mu.Lock()
	used := s.st.Config.images()
	if s.draft != nil {
		for k := range s.draft.images() {
			used[k] = true
		}
	}
	for _, k := range s.st.Config.Links { // hidden links keep their icons
		used[strings.TrimPrefix(k.Icon, "img:")] = true
	}
	s.mu.Unlock()
	es, _ := os.ReadDir(filepath.Join(s.dir, "img"))
	for _, e := range es {
		if i, err := e.Info(); err == nil && !used[e.Name()] && e.Name() != keep && time.Since(i.ModTime()) > 24*time.Hour {
			os.Remove(filepath.Join(s.dir, "img", e.Name()))
		}
	}
}

func (s *server) admin() http.Handler {
	const csp = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' blob:; connect-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
	open := http.NewServeMux()
	open.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c, _ := s.current()
		s.page(w, "admin.html", Config{Title: c.Title, Lang: c.Lang}, "")
	})
	open.HandleFunc("GET /assets/{file}", asset("app.js", "app.css", "admin.js", "admin.css", "icon.svg", "hanken-latin.woff2", "hanken-latin-ext.woff2"))
	open.HandleFunc("POST /api/login", s.login)

	in := http.NewServeMux()
	in.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(cookieName); err == nil {
			s.mu.Lock()
			delete(s.sessions, c.Value)
			s.mu.Unlock()
		}
		s.setCookie(w, r, "", -1)
		sendJSON(w, 200, map[string]bool{"ok": true})
	})
	in.HandleFunc("GET /preview", func(w http.ResponseWriter, r *http.Request) {
		c, v := s.current()
		w.Header().Set("Content-Security-Policy", pageCSP(c, "'self'"))
		s.page(w, "index.html", c, v)
	})
	in.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		c, v := s.current()
		sendJSON(w, 200, map[string]any{"config": c, "v": v, "defaults": defaultConfig()})
	})
	in.HandleFunc("POST /api/preview", func(w http.ResponseWriter, r *http.Request) {
		c, ok := s.readConfig(w, r)
		if !ok {
			return
		}
		c, probs := normalize(c)
		s.mu.Lock()
		s.draft, s.draftAt = &c, time.Now()
		s.mu.Unlock()
		sendJSON(w, 200, map[string]any{"public": c.publicView("draft"), "problems": probs})
	})
	in.HandleFunc("PUT /api/config", func(w http.ResponseWriter, r *http.Request) {
		c, ok := s.readConfig(w, r)
		if !ok {
			return
		}
		c, probs := normalize(c)
		if len(probs) > 0 {
			sendJSON(w, 422, map[string]any{"error": "Some settings need to be corrected.", "problems": probs})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if base := r.Header.Get("X-KMD-Base"); base != s.v {
			fail(w, 409, "The page was changed in another window. Reload to see the newest settings.")
			return
		}
		n := stored{c, s.st.EnvLinks}
		if err := saveConfig(s.dir, n); err != nil {
			log.Print(err)
			fail(w, 500, "The settings could not be saved. Check the data folder.")
			return
		}
		s.st, s.v, s.draft = n, version(c), nil
		sendJSON(w, 200, map[string]any{"config": c, "v": s.v})
	})
	in.HandleFunc("GET /api/data", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		c := s.st.Config
		if s.draft != nil {
			c = *s.draft
		}
		s.mu.Unlock()
		sendJSON(w, 200, s.mon.data(c, "draft", ranged(r)))
	})
	in.HandleFunc("POST /api/check", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ URL, CheckURL string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&q) != nil {
			fail(w, 400, "Bad request.")
			return
		}
		t, explicit := strings.TrimSpace(q.CheckURL), true
		if t == "" {
			t, explicit = strings.TrimSpace(q.URL), false
		}
		if _, e := webURL(t, "https", "http", "tcp"); e != "" {
			fail(w, 422, e)
			return
		}
		out := map[string]any{"ok": true}
		if err := checkURL(t, trustedTarget(t, explicit)); err != nil {
			out["ok"], out["reason"] = false, err.Error()
		}
		sendJSON(w, 200, out)
	})
	in.HandleFunc("POST /api/upload", s.upload)
	in.HandleFunc("GET /img/{file}", s.image(func(string) bool { return true }))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers(w, csp)
		if ip := net.ParseIP(clientIP(r)); !s.remote && (ip == nil || !(ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || privateHost(ip.String())) ||
			r.Header.Get("Cf-Connecting-Ip") != "" || r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("Forwarded") != "") {
			http.Error(w, "The admin page is only available on the home network.", 403)
			return
		}
		// other sites cannot send this header without permission, which is never given
		if r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("X-KMD") != "1" {
			fail(w, 403, "Bad request.")
			return
		}
		if _, p := open.Handler(r); p != "" {
			open.ServeHTTP(w, r)
			return
		}
		if !s.session(r) {
			fail(w, 401, "Sign in again.")
			return
		}
		in.ServeHTTP(w, r)
	})
}

// ---- start

func adminPassword(dir string) (string, error) {
	if p := os.Getenv("KMD_ADMIN_PASSWORD"); p != "" {
		if len(p) < 8 {
			return "", fmt.Errorf("KMD_ADMIN_PASSWORD must be at least 8 characters long")
		}
		return p, nil
	}
	path := filepath.Join(dir, "admin-password")
	if b, err := os.ReadFile(path); err == nil && len(b) >= 8 {
		return strings.TrimSpace(string(b)), nil
	}
	p := strings.ToLower(rand.Text())[:16]
	if err := writeFile(path, []byte(p+"\n")); err != nil {
		return "", err
	}
	log.Printf("KMD_ADMIN_PASSWORD is not set. Generated admin password: %s", p)
	return p, nil
}

func newServer(dir string) (*server, error) {
	st, err := loadConfig(dir, os.Environ())
	if err != nil {
		return nil, fmt.Errorf("data folder: %w", err)
	}
	pw, err := adminPassword(dir)
	if err != nil {
		return nil, err
	}
	s := &server{dir: dir, mon: newMonitor(), password: sha256.Sum256([]byte(pw)), remote: os.Getenv("KMD_ADMIN_REMOTE") == "true",
		st: st, v: version(st.Config), cache: map[string]cached{}, sessions: map[string]time.Time{}, fails: map[string]*failure{}}
	s.mon.load(filepath.Join(dir, "history.json"))
	return s, nil
}

func (s *server) measure(now time.Time) {
	s.mon.sample(now)
	s.mu.Lock()
	c := s.st.Config
	links, places := c.Links, c.places()
	if s.draft != nil && now.Sub(s.draftAt) < 30*time.Minute {
		links = append(append([]Link{}, links...), s.draft.Links...)
		places = append(places, s.draft.places()...)
	}
	s.mu.Unlock()
	s.mon.refresh(links, places, time.Duration(c.Interval)*time.Second, now)
}

func main() {
	log.SetFlags(log.LstdFlags)
	if len(os.Args) > 1 && os.Args[1] == "-health" {
		res, err := (&http.Client{Timeout: 3 * time.Second}).Get("http://127.0.0.1" + publicAddr + "/healthz")
		if err != nil || res.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	dir := os.Getenv("KMD_DATA")
	if dir == "" {
		dir = "/data"
	}
	s, err := newServer(dir)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	run := func(addr string, h http.Handler) *http.Server {
		srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second,
			WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
		go func() {
			if err := srv.ListenAndServe(); err != http.ErrServerClosed {
				log.Fatal(err)
			}
		}()
		return srv
	}
	a, b := run(publicAddr, s.public()), run(adminAddr, s.admin())
	log.Print("KM Dashboard is running: public page on container port 8080, admin page on container port 8081")
	hist := filepath.Join(dir, "history.json")
	tick, save := time.NewTicker(2*time.Second), time.NewTicker(5*time.Minute)
	s.measure(time.Now())
	for {
		select {
		case now := <-tick.C:
			s.measure(now)
		case <-save.C:
			if err := s.mon.save(hist); err != nil {
				log.Print(err)
			}
		case <-ctx.Done():
			s.mon.save(hist)
			c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			a.Shutdown(c)
			b.Shutdown(c)
			return
		}
	}
}
