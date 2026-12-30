package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Config is everything the owner can change on the admin page. Only publicView() of it ever leaves on the public port.
type Config struct {
	Title       string   `json:"title"`
	Subtitle    string   `json:"subtitle"`
	Avatar      string   `json:"avatar"` // emoji, initials or "img:<file>"
	Footer      string   `json:"footer"`
	Lang        string   `json:"lang"`
	PublicURL   string   `json:"publicUrl"`
	Index       bool     `json:"index"`
	ThemeToggle bool     `json:"themeToggle"`
	Theme       Theme    `json:"theme"`
	Layout      Layout   `json:"layout"`
	Widgets     []Widget `json:"widgets"`
	Links       []Link   `json:"links"`
	ShowPrivate bool     `json:"showPrivate"`
	Interval    int      `json:"interval"`
}

type Palette struct {
	Bg   string `json:"bg"`
	Card string `json:"card"`
	Text string `json:"text"`
}

type Theme struct {
	Mode       string  `json:"mode"`
	Accent     string  `json:"accent"`
	Light      Palette `json:"light"`
	Dark       Palette `json:"dark"`
	Font       string  `json:"font"`
	Radius     int     `json:"radius"`
	Card       string  `json:"card"`
	Background string  `json:"background"` // "img:<file>"
	Dim        int     `json:"dim"`
	CSS        string  `json:"css"`
}

type Layout struct {
	Links     string `json:"links"` // left, right, top, bottom
	LinkStyle string `json:"linkStyle"`
	Width     int    `json:"width"`
	Range     string `json:"range"`
	History   bool   `json:"history"`
}

type Widget struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Size    int    `json:"size"`
	Title   string `json:"title"`
	Style   string `json:"style,omitempty"`
	Color   string `json:"color,omitempty"`
	Text    string `json:"text,omitempty"`
	Date    string `json:"date,omitempty"`
	Place   string `json:"place,omitempty"`
	Image   string `json:"image,omitempty"`
	URL     string `json:"url,omitempty"`
	Height  int    `json:"height,omitempty"`
	Seconds bool   `json:"seconds,omitempty"`
}

type Link struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Desc     string `json:"desc"`
	Icon     string `json:"icon"`
	Group    string `json:"group"`
	Color    string `json:"color"`
	Check    bool   `json:"check"`
	CheckURL string `json:"checkUrl"`
	Hidden   bool   `json:"hidden"`
}

type Problem struct {
	Path string `json:"path"`
	Msg  string `json:"msg"`
}

// envLink remembers what the Docker settings said last time, so that a later change there is noticed
type envLink struct {
	ID, Name, URL, Desc, Icon, CheckURL string
	NoCheck                             bool
}

type stored struct {
	Config   Config    `json:"config"`
	EnvLinks []envLink `json:"envLinks"`
}

func newID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func defaultConfig() Config {
	c := Config{Title: "KM Dashboard", Lang: "auto", ThemeToggle: true, Interval: 60,
		Theme:  Theme{Mode: "auto", Accent: "#0f7c80", Font: "hanken", Radius: 14, Card: "flat", Dim: 30},
		Layout: Layout{Links: "left", LinkStyle: "list", Width: 1240, Range: "5m", History: true}}
	for _, w := range []Widget{{Type: "cpu", Size: 2, Style: "chart"}, {Type: "temp", Size: 2, Style: "chart"},
		{Type: "clock", Size: 2}, {Type: "uptime", Size: 2}, {Type: "memory", Size: 2, Style: "meter"}, {Type: "disk", Size: 2}} {
		w.ID = newID()
		c.Widgets = append(c.Widgets, w)
	}
	return c
}

var (
	hexColor  = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	imgRef    = regexp.MustCompile(`^img:([0-9a-f]{32}\.(png|jpg|webp|gif))$`)
	idPattern = regexp.MustCompile(`^[a-z0-9]{1,24}$`)
	widgets   = map[string]bool{"clock": true, "uptime": true, "cpu": true, "temp": true, "memory": true, "disk": true,
		"status": true, "weather": true, "countdown": true, "text": true, "image": true, "embed": true}
)

func clean(s string, max int, multiline bool) string {
	s = strings.Map(func(r rune) rune {
		if multiline && (r == '\n' || r == '\t') {
			return r
		}
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return s
}

func oneOf(v, def string, allowed ...string) string {
	for _, a := range allowed {
		if v == a {
			return v
		}
	}
	return def
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

func color(v string) string {
	if hexColor.MatchString(v) {
		return strings.ToLower(v)
	}
	return ""
}

func icon(v string) string {
	if imgRef.MatchString(v) {
		return v
	}
	if strings.HasPrefix(v, "img:") {
		return ""
	}
	return clean(v, 8, false)
}

func webURL(raw string, schemes ...string) (*url.URL, string) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return nil, "This is not a valid address."
	}
	ok := false
	for _, s := range schemes {
		ok = ok || u.Scheme == s
	}
	if !ok {
		return nil, "The address must start with " + strings.Join(schemes, ":// or ") + "://"
	}
	if u.User != nil {
		return nil, "The address must not contain a username or password."
	}
	return u, ""
}

// privateHost: addresses that mean something only on the home network
func privateHost(h string) bool {
	h = strings.ToLower(strings.TrimSuffix(h, "."))
	if ip := net.ParseIP(h); ip != nil {
		_, cgnat, _ := net.ParseCIDR("100.64.0.0/10")
		return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || cgnat.Contains(ip)
	}
	if !strings.Contains(h, ".") || strings.Contains(h, ":") {
		return true
	}
	for _, s := range []string{".local", ".lan", ".home", ".internal", ".home.arpa", ".localhost", ".localdomain", ".ts.net"} {
		if strings.HasSuffix(h, s) {
			return true
		}
	}
	return false
}

// normalize returns a config that is safe to publish, and what had to be left out of it
func normalize(c Config) (Config, []Problem) {
	probs := []Problem{}
	bad := func(path, msg string) { probs = append(probs, Problem{path, msg}) }
	c.Title = clean(c.Title, 80, false)
	if c.Title == "" {
		c.Title = "KM Dashboard"
	}
	c.Subtitle, c.Footer = clean(c.Subtitle, 300, true), clean(c.Footer, 500, true)
	c.Avatar, c.Lang = icon(c.Avatar), oneOf(c.Lang, "auto", "hu", "en")
	if c.PublicURL = strings.TrimSpace(c.PublicURL); c.PublicURL != "" {
		if _, e := webURL(c.PublicURL, "https", "http"); e != "" {
			bad("publicUrl", e)
			c.PublicURL = ""
		}
	}
	c.Interval = clamp(c.Interval, 15, 3600)
	t := &c.Theme
	t.Mode, t.Font = oneOf(t.Mode, "auto", "light", "dark"), oneOf(t.Font, "hanken", "system", "serif", "mono", "rounded")
	t.Card = oneOf(t.Card, "flat", "outline", "shadow", "glass")
	if t.Accent = color(t.Accent); t.Accent == "" {
		t.Accent = "#0f7c80"
	}
	for _, p := range []*Palette{&t.Light, &t.Dark} {
		p.Bg, p.Card, p.Text = color(p.Bg), color(p.Card), color(p.Text)
	}
	t.Radius, t.Dim = clamp(t.Radius, 0, 32), clamp(t.Dim, 0, 90)
	if !imgRef.MatchString(t.Background) {
		t.Background = ""
	}
	t.CSS = clean(t.CSS, 20000, true)
	l := &c.Layout
	l.Links, l.LinkStyle = oneOf(l.Links, "left", "right", "top", "bottom"), oneOf(l.LinkStyle, "list", "tiles", "compact")
	l.Width, l.Range = clamp(l.Width, 640, 2400), oneOf(l.Range, "1h", "5m", "24h")

	seen := map[string]bool{}
	id := func(v string) string {
		if !idPattern.MatchString(v) || seen[v] {
			v = newID()
		}
		seen[v] = true
		return v
	}
	ws := []Widget{}
	for _, w := range c.Widgets {
		if !widgets[w.Type] || len(ws) >= 60 {
			continue
		}
		w.ID, w.Size = id(w.ID), clamp(w.Size, 1, 4)
		w.Title, w.Text, w.Color = clean(w.Title, 80, false), clean(w.Text, 5000, true), color(w.Color)
		w.Style = oneOf(w.Style, "chart", "number", "meter")
		w.Height = clamp(w.Height, 0, 1200)
		w.Place = clean(w.Place, 80, false)
		p := "widgets." + w.ID
		if w.Image != "" && !imgRef.MatchString(w.Image) {
			w.Image = ""
		}
		if w.Date != "" {
			if _, err := time.Parse("2006-01-02T15:04", w.Date); err != nil {
				bad(p+".date", "This is not a valid date.")
				w.Date = ""
			}
		}
		if w.URL = strings.TrimSpace(w.URL); w.URL != "" {
			sch := []string{"https", "http"}
			if w.Type == "embed" {
				sch = sch[:1]
			}
			u, e := webURL(w.URL, sch...)
			if e == "" && !c.ShowPrivate && privateHost(u.Hostname()) {
				e = "This address only works on your home network."
			}
			if e != "" {
				bad(p+".url", e)
				w.URL = ""
			} else {
				w.URL = u.String()
			}
		}
		ws = append(ws, w)
	}
	c.Widgets = ws
	ls := []Link{}
	for _, k := range c.Links {
		if len(ls) >= 100 {
			break
		}
		k.ID = id(k.ID)
		p := "links." + k.ID
		k.Name, k.Desc, k.Group = clean(k.Name, 80, false), clean(k.Desc, 200, false), clean(k.Group, 60, false)
		k.Icon, k.Color = icon(k.Icon), color(k.Color)
		u, e := webURL(strings.TrimSpace(k.URL), "https", "http")
		if e != "" {
			bad(p+".url", e)
			continue
		}
		k.URL = u.String()
		if k.Name == "" {
			k.Name = u.Hostname()
			if !c.ShowPrivate && privateHost(k.Name) {
				bad(p+".name", "Give this link a name.")
				continue
			}
		}
		if k.CheckURL = strings.TrimSpace(k.CheckURL); k.CheckURL != "" {
			cu, e := webURL(k.CheckURL, "https", "http", "tcp")
			if e == "" && cu.Scheme == "tcp" && cu.Port() == "" {
				e = "A tcp:// address needs a port number."
			}
			if e != "" {
				bad(p+".checkUrl", e)
				k.CheckURL = ""
			}
		}
		ls = append(ls, k)
	}
	c.Links = ls
	return c, probs
}

func (k Link) target() string {
	if k.CheckURL != "" {
		return k.CheckURL
	}
	return k.URL
}

// images lists the uploaded files the config uses: nothing else is served on the public port
func (c Config) images() map[string]bool {
	m := map[string]bool{}
	add := func(v string) {
		if g := imgRef.FindStringSubmatch(v); g != nil {
			m[g[1]] = true
		}
	}
	add(c.Avatar)
	add(c.Theme.Background)
	for _, w := range c.Widgets {
		if w.Type == "image" {
			add(w.Image)
		}
	}
	for _, k := range c.Links {
		if !k.Hidden {
			add(k.Icon)
		}
	}
	return m
}

func (c Config) has(kind string) bool {
	for _, w := range c.Widgets {
		if w.Type == kind {
			return true
		}
	}
	return false
}

func (c Config) places() []string {
	var out []string
	for _, w := range c.Widgets {
		if w.Type == "weather" && w.Place != "" {
			out = append(out, w.Place)
		}
	}
	return out
}

type PublicLink struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	URL   string `json:"url,omitempty"`
	Desc  string `json:"desc,omitempty"`
	Icon  string `json:"icon,omitempty"`
	Group string `json:"group,omitempty"`
	Color string `json:"color,omitempty"`
	Check bool   `json:"check"`
	Local bool   `json:"local,omitempty"`
}

type PublicConfig struct {
	V           string       `json:"v"`
	Title       string       `json:"title"`
	Subtitle    string       `json:"subtitle"`
	Avatar      string       `json:"avatar"`
	Footer      string       `json:"footer"`
	Lang        string       `json:"lang"`
	ThemeToggle bool         `json:"themeToggle"`
	Theme       Theme        `json:"theme"`
	Layout      Layout       `json:"layout"`
	Widgets     []Widget     `json:"widgets"`
	Links       []PublicLink `json:"links"`
}

// publicView is an allowlist: a field that is not copied here cannot reach the visitors
func (c Config) publicView(v string) PublicConfig {
	p := PublicConfig{V: v, Title: c.Title, Subtitle: c.Subtitle, Avatar: c.Avatar, Footer: c.Footer, Lang: c.Lang,
		ThemeToggle: c.ThemeToggle, Theme: c.Theme, Layout: c.Layout, Widgets: []Widget{}, Links: []PublicLink{}}
	for _, w := range c.Widgets {
		// what was typed for another widget type stays on the server
		o := Widget{ID: w.ID, Type: w.Type, Size: w.Size, Title: w.Title, Color: w.Color}
		switch w.Type {
		case "cpu", "temp", "memory":
			o.Style = w.Style
		case "clock":
			o.Seconds = w.Seconds
		case "text":
			o.Text = w.Text
		case "countdown":
			o.Date, o.Text = w.Date, w.Text
		case "weather":
			o.Place = w.Place
		case "image":
			o.Image, o.URL, o.Text = w.Image, w.URL, w.Text
		case "embed":
			o.URL, o.Height = w.URL, w.Height
		}
		p.Widgets = append(p.Widgets, o)
	}
	for _, k := range c.Links {
		if k.Hidden {
			continue
		}
		o := PublicLink{ID: k.ID, Name: k.Name, URL: k.URL, Desc: k.Desc, Icon: k.Icon, Group: k.Group, Color: k.Color, Check: k.Check}
		if u, err := url.Parse(k.URL); !c.ShowPrivate && (err != nil || privateHost(u.Hostname())) {
			o.URL, o.Local = "", true
		}
		p.Links = append(p.Links, o)
	}
	return p
}

// ---- links given in the Docker settings: KMD_LINKS, KMD_LINK_1, KMD_LINK_2 ...
// "Name|https://address|description|icon=🎬|check=http://10.0.0.5:8096"; several are separated by ; or a new line

func parseEnvLinks(environ []string) []envLink {
	type kv struct {
		n int
		v string
	}
	var vals []kv
	for _, e := range environ {
		k, v, _ := strings.Cut(e, "=")
		if k == "KMD_LINKS" {
			vals = append(vals, kv{-1, v})
		} else if s, ok := strings.CutPrefix(k, "KMD_LINK_"); ok {
			n := 0
			if _, err := fmt.Sscanf(s, "%d", &n); err == nil {
				vals = append(vals, kv{n, v})
			}
		}
	}
	sort.SliceStable(vals, func(i, j int) bool { return vals[i].n < vals[j].n })
	var out []envLink
	seen := map[string]bool{}
	for _, val := range vals {
		for _, item := range strings.FieldsFunc(val.v, func(r rune) bool { return r == ';' || r == '\n' }) {
			if strings.TrimSpace(item) == "" {
				continue
			}
			var l envLink
			for _, part := range strings.Split(item, "|") {
				part = strings.TrimSpace(part)
				low := strings.ToLower(part)
				switch {
				case strings.HasPrefix(low, "icon="):
					l.Icon = part[5:]
				case strings.HasPrefix(low, "check="):
					if v := part[6:]; strings.EqualFold(v, "off") {
						l.NoCheck = true
					} else {
						l.CheckURL = v
					}
				case l.URL == "" && (strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://")):
					l.URL = part
				case l.URL == "" && l.Name == "":
					l.Name = part
				case l.URL != "" && l.Desc == "":
					l.Desc = part
				}
			}
			if l.URL == "" && l.Name != "" && strings.Contains(l.Name, ".") && !strings.Contains(l.Name, " ") {
				l.URL, l.Name = "https://"+l.Name, ""
			}
			if _, e := webURL(l.URL, "https", "http"); e != "" {
				log.Printf("Docker settings: link %q left out: %s", l.Name, e)
				continue
			}
			if !seen[l.URL] {
				seen[l.URL] = true
				out = append(out, l)
			}
		}
	}
	return out
}

func (e envLink) link() Link {
	return Link{ID: e.ID, Name: e.Name, URL: e.URL, Desc: e.Desc, Icon: e.Icon, CheckURL: e.CheckURL, Check: !e.NoCheck}
}

// mergeEnv applies only what changed in the Docker settings since the last start: what was edited or deleted on the
// admin page stays that way.
func mergeEnv(c *Config, old, now []envLink) []envLink {
	prev := map[string]envLink{}
	for _, o := range old {
		prev[o.URL] = o
	}
	kept := map[string]bool{}
	for i := range now {
		n := &now[i]
		o, known := prev[n.URL]
		if known {
			n.ID = o.ID
			kept[n.URL] = true
			if *n != o {
				for j := range c.Links {
					if k := &c.Links[j]; k.ID == n.ID {
						k.Name, k.Desc, k.Icon, k.CheckURL, k.Check = n.Name, n.Desc, n.Icon, n.CheckURL, !n.NoCheck
					}
				}
			}
			continue
		}
		n.ID = newID()
		c.Links = append(c.Links, n.link())
	}
	for _, o := range old {
		if kept[o.URL] {
			continue
		}
		rest := c.Links[:0]
		for _, k := range c.Links {
			if k.ID != o.ID {
				rest = append(rest, k)
			}
		}
		c.Links = rest
	}
	return now
}

func writeFile(path string, data []byte) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func loadConfig(dir string, environ []string) (stored, error) {
	var s stored
	path := filepath.Join(dir, "config.json")
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		s.Config = defaultConfig()
		s.Config.Widgets = nil
		if err := json.Unmarshal(raw, &s); err != nil {
			return s, fmt.Errorf("%s is damaged: %w", path, err)
		}
	case os.IsNotExist(err):
		s.Config = defaultConfig()
		if t := os.Getenv("KMD_TITLE"); t != "" {
			s.Config.Title = t
		}
		s.Config.Lang = strings.ToLower(os.Getenv("KMD_LANG"))
	default:
		return s, err
	}
	s.EnvLinks = mergeEnv(&s.Config, s.EnvLinks, parseEnvLinks(environ))
	s.Config, _ = normalize(s.Config)
	return s, saveConfig(dir, s)
}

func saveConfig(dir string, s stored) error {
	b, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(dir, "config.json"), b)
}
