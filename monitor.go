package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// ---- sensors: only what a container can read without any host folder or the Docker socket

type point struct{ CPU, Temp, Mem float64 } // NaN = no data

func readFirst(path string) string {
	b, _ := os.ReadFile(path)
	return strings.TrimSpace(string(b))
}

func cpuTimes() (busy, total float64) {
	line, _, _ := strings.Cut(readFirst("/proc/stat"), "\n")
	f := strings.Fields(line)
	if len(f) < 6 {
		return
	}
	for i, s := range f[1:min(len(f), 9)] { // guest time is already part of user time
		v, _ := strconv.ParseFloat(s, 64)
		total += v
		if i != 3 && i != 4 { // idle, iowait
			busy += v
		}
	}
	return
}

func memPercent() float64 {
	var total, avail float64
	for _, l := range strings.Split(readFirst("/proc/meminfo"), "\n") {
		f := strings.Fields(l)
		if len(f) > 1 {
			switch f[0] {
			case "MemTotal:":
				total, _ = strconv.ParseFloat(f[1], 64)
			case "MemAvailable:":
				avail, _ = strconv.ParseFloat(f[1], 64)
			}
		}
	}
	if total == 0 {
		return math.NaN()
	}
	return (total - avail) / total * 100
}

func milli(path string) float64 {
	v, err := strconv.ParseFloat(readFirst(path), 64)
	if v /= 1000; err != nil || v < 1 || v > 150 {
		return math.NaN()
	}
	return v
}

func cpuTemp() float64 {
	best, rank := math.NaN(), 0
	dirs, _ := filepath.Glob("/sys/class/hwmon/hwmon*")
	for _, d := range dirs {
		name := readFirst(d + "/name")
		switch name {
		case "coretemp", "k10temp", "zenpower", "cpu_thermal", "soc_thermal", "cputemp":
		default:
			continue
		}
		in, _ := filepath.Glob(d + "/temp*_input")
		for _, p := range in {
			label := strings.ToLower(readFirst(strings.TrimSuffix(p, "_input") + "_label"))
			r := 1
			if strings.HasPrefix(label, "package") || label == "tdie" {
				r = 3
			} else if label == "tctl" {
				r = 2
			}
			if v := milli(p); !math.IsNaN(v) && (r > rank || r == rank && v > best) {
				best, rank = v, r
			}
		}
	}
	if rank > 0 {
		return best
	}
	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*")
	for _, z := range zones {
		t := strings.ToLower(readFirst(z + "/type"))
		if strings.Contains(t, "cpu") || strings.Contains(t, "pkg") || strings.Contains(t, "soc") {
			if v := milli(z + "/temp"); !math.IsNaN(v) && !(v <= best) {
				best = v
			}
		}
	}
	return best
}

func hostUptime() int64 {
	s, _, _ := strings.Cut(readFirst("/proc/uptime"), " ")
	v, _ := strconv.ParseFloat(s, 64)
	return int64(v)
}

type disk struct {
	Name string  `json:"name"`
	Used float64 `json:"used"`
}

func diskUse(path string) (float64, bool) {
	var s syscall.Statfs_t
	if syscall.Statfs(path, &s) != nil || s.Blocks == 0 {
		return 0, false
	}
	used := float64(s.Blocks - s.Bfree)
	return round1(used / (used + float64(s.Bavail)) * 100), true
}

// disks: the system disk, and every folder mounted under /disks (an empty folder of the drive is enough)
func disks() []disk {
	out := []disk{}
	if v, ok := diskUse("/"); ok {
		out = append(out, disk{"", v})
	}
	ds, _ := os.ReadDir("/disks")
	for _, d := range ds {
		if v, ok := diskUse("/disks/" + d.Name()); ok {
			out = append(out, disk{d.Name(), v})
		}
	}
	return out
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// num is a number that is written as null when there is no data
type num float64

func (n num) MarshalJSON() ([]byte, error) {
	if math.IsNaN(float64(n)) {
		return []byte("null"), nil
	}
	return strconv.AppendFloat(nil, round1(float64(n)), 'f', -1, 64), nil
}

func (n *num) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*n = num(math.NaN())
		return nil
	}
	v, err := strconv.ParseFloat(string(b), 64)
	*n = num(v)
	return err
}

const slots = 360

// ring: averages over fixed steps, aligned to the clock
type ring struct {
	Step int64  `json:"step"`
	Last int64  `json:"last"` // index (unix time / step) of the newest slot
	CPU  []num  `json:"cpu"`
	Temp []num  `json:"temp"`
	Mem  []num  `json:"mem"`
	n    [3]int // samples in the newest slot
}

func newRing(step int64) *ring { return &ring{Step: step} }

func (r *ring) add(t int64, p point) {
	i := t / r.Step
	if r.Last == 0 || i < r.Last || i-r.Last > slots {
		*r = ring{Step: r.Step, Last: i - 1}
	}
	for r.Last < i {
		r.Last++
		r.n = [3]int{}
		for _, s := range []*[]num{&r.CPU, &r.Temp, &r.Mem} {
			*s = append(*s, num(math.NaN()))
			if len(*s) > slots {
				*s = append([]num(nil), (*s)[len(*s)-slots:]...)
			}
		}
	}
	for k, s := range [][]num{r.CPU, r.Temp, r.Mem} {
		v := []float64{p.CPU, p.Temp, p.Mem}[k]
		if math.IsNaN(v) {
			continue
		}
		last := &s[len(s)-1]
		if math.IsNaN(float64(*last)) {
			r.n[k] = 0
			*last = 0
		}
		r.n[k]++
		*last += (num(v) - *last) / num(r.n[k])
	}
}

// ---- links

type hour struct {
	H       int64
	Ok, All int
}

type linkState struct {
	Status int    `json:"status"` // -1 not known yet, 0 down, 1 up
	Hours  []hour `json:"hours"`
	next   time.Time
	busy   bool
}

func (s *linkState) record(ok bool, now time.Time) {
	h := now.Unix() / 3600
	if n := len(s.Hours); n == 0 || s.Hours[n-1].H != h {
		s.Hours = append(s.Hours, hour{H: h})
		if len(s.Hours) > 24 {
			s.Hours = s.Hours[1:]
		}
	}
	c := &s.Hours[len(s.Hours)-1]
	c.All++
	s.Status = 0
	if ok {
		c.Ok++
		s.Status = 1
	}
}

type linkInfo struct {
	S int   `json:"s"`
	P num   `json:"p"`
	H []num `json:"h"`
}

func (s *linkState) info(now time.Time) linkInfo {
	h := now.Unix() / 3600
	out := linkInfo{S: s.Status, P: num(math.NaN()), H: make([]num, 24)}
	for i := range out.H {
		out.H[i] = num(math.NaN())
	}
	ok, all := 0, 0
	for _, c := range s.Hours {
		if i := 23 - int(h-c.H); i >= 0 && i < 24 && c.All > 0 {
			out.H[i] = num(100 * float64(c.Ok) / float64(c.All))
			ok, all = ok+c.Ok, all+c.All
		}
	}
	if all > 0 {
		out.P = num(math.Floor(1000*float64(ok)/float64(all)) / 10) // never rounded up to 100
	}
	return out
}

// checkURL: nil if the address answers. trusted: a self-signed certificate is fine there (home network)
func checkURL(raw string, trusted bool) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if u.Scheme == "tcp" {
		c, err := (&net.Dialer{}).DialContext(ctx, "tcp", u.Host)
		if err == nil {
			c.Close()
		}
		return err
	}
	cl := &http.Client{
		Transport: &http.Transport{DisableKeepAlives: true, ForceAttemptHTTP2: true, MaxResponseHeaderBytes: 256 << 10,
			TLSClientConfig: &tls.Config{InsecureSkipVerify: trusted}},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return http.ErrUseLastResponse
			}
			return nil
		}}
	req, err := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; KMDashboard)")
	res, err := cl.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return err
	}
	res.Body.Close()
	// a sign-in page or "too many requests" also means that the service is running
	if c := res.StatusCode; c < 400 || c == 401 || c == 403 || c == 405 || c == 429 {
		return nil
	}
	return fmt.Errorf("HTTP %d", res.StatusCode)
}

func trustedTarget(raw string, explicit bool) bool {
	u, err := url.Parse(raw)
	return explicit || err == nil && privateHost(u.Hostname())
}

// ---- weather (Open-Meteo), fetched by the server: visitors never contact a third party

type weather struct {
	T    num `json:"t"`
	Code int `json:"code"`
	Hi   num `json:"hi"`
	Lo   num `json:"lo"`
	next time.Time
	busy bool
	ok   bool
}

func getJSON(u string, v any) error {
	cl := &http.Client{Timeout: 15 * time.Second}
	res, err := cl.Get(u)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(v)
}

func fetchWeather(place string) (w weather, err error) {
	var g struct {
		Results []struct{ Latitude, Longitude float64 }
	}
	if err = getJSON("https://geocoding-api.open-meteo.com/v1/search?count=1&name="+url.QueryEscape(place), &g); err != nil {
		return
	}
	if len(g.Results) == 0 {
		return w, errors.New("unknown place")
	}
	var f struct {
		Current struct {
			T    float64 `json:"temperature_2m"`
			Code int     `json:"weather_code"`
		}
		Daily struct {
			Hi []float64 `json:"temperature_2m_max"`
			Lo []float64 `json:"temperature_2m_min"`
		}
	}
	err = getJSON(fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.2f&longitude=%.2f&current=temperature_2m,weather_code&daily=temperature_2m_max,temperature_2m_min&timezone=auto&forecast_days=1",
		g.Results[0].Latitude, g.Results[0].Longitude), &f)
	if err == nil && (len(f.Daily.Hi) == 0 || len(f.Daily.Lo) == 0) {
		err = errors.New("no forecast")
	}
	if err != nil {
		return
	}
	return weather{T: num(f.Current.T), Code: f.Current.Code, Hi: num(f.Daily.Hi[0]), Lo: num(f.Daily.Lo[0]), ok: true}, nil
}

// ---- monitor: one loop measures everything, page loads only read the result

type monitor struct {
	mu     sync.Mutex
	now    point
	up     int64
	disks  []disk
	tick   int64
	rings  map[string]*ring
	links  map[string]*linkState // by checked address
	wx     map[string]*weather
	sem    chan struct{}
	pb, pt float64
}

func newMonitor() *monitor {
	return &monitor{rings: map[string]*ring{"5m": newRing(2), "1h": newRing(10), "24h": newRing(240)},
		links: map[string]*linkState{}, wx: map[string]*weather{}, sem: make(chan struct{}, 8), disks: []disk{}}
}

type savedState struct {
	Rings map[string]*ring      `json:"rings"`
	Links map[string]*linkState `json:"links"`
}

func (m *monitor) load(path string) {
	var s savedState
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &s) != nil {
		return
	}
	for k, r := range s.Rings {
		if o := m.rings[k]; o != nil && r != nil && r.Step == o.Step && len(r.CPU) <= slots && len(r.CPU) > 0 &&
			len(r.CPU) == len(r.Temp) && len(r.CPU) == len(r.Mem) {
			m.rings[k] = r
		}
	}
	for k, l := range s.Links {
		if l != nil {
			l.Status = -1
			m.links[k] = l
		}
	}
}

func (m *monitor) save(path string) error {
	m.mu.Lock()
	b, err := json.Marshal(savedState{m.rings, m.links})
	m.mu.Unlock()
	if err != nil {
		return err
	}
	return writeFile(path, b)
}

func (m *monitor) sample(now time.Time) {
	p := point{math.NaN(), cpuTemp(), memPercent()}
	b, t := cpuTimes()
	if m.pt > 0 && t > m.pt {
		p.CPU = math.Max(0, math.Min(100, (b-m.pb)/(t-m.pt)*100))
	}
	m.pb, m.pt = b, t
	up := hostUptime()
	var ds []disk
	if m.tick%15 == 0 {
		ds = disks()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tick++
	m.now, m.up = p, up
	if ds != nil {
		m.disks = ds
	}
	for _, r := range m.rings {
		r.add(now.Unix(), p)
	}
}

// refresh starts the checks that are due. drop: forget addresses that are no longer used
func (m *monitor) refresh(links []Link, places []string, every time.Duration, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	used := map[string]bool{}
	for _, k := range links {
		if !k.Check {
			continue
		}
		t := k.target()
		used[t] = true
		s := m.links[t]
		if s == nil {
			s = &linkState{Status: -1}
			m.links[t] = s
		}
		if s.busy || now.Before(s.next) {
			continue
		}
		s.busy, s.next = true, now.Add(every)
		trusted := trustedTarget(t, k.CheckURL != "")
		go func() {
			m.sem <- struct{}{}
			err := checkURL(t, trusted)
			if err != nil { // one lost packet is not an outage
				time.Sleep(2 * time.Second)
				err = checkURL(t, trusted)
			}
			<-m.sem
			m.mu.Lock()
			s.record(err == nil, time.Now())
			s.busy = false
			m.mu.Unlock()
		}()
	}
	for t := range m.links {
		if !used[t] {
			delete(m.links, t)
		}
	}
	want := map[string]bool{}
	for _, p := range places {
		want[p] = true
		w := m.wx[p]
		if w == nil {
			w = &weather{}
			m.wx[p] = w
		}
		if w.busy || now.Before(w.next) {
			continue
		}
		w.busy = true
		go func() {
			n, err := fetchWeather(p)
			m.mu.Lock()
			defer m.mu.Unlock()
			if err == nil {
				*w = n
				w.next = time.Now().Add(20 * time.Minute)
			} else {
				w.next = time.Now().Add(2 * time.Minute)
			}
			w.busy = false
		}()
	}
	for p := range m.wx {
		if !want[p] {
			delete(m.wx, p)
		}
	}
}

type series struct {
	Step int64 `json:"step"`
	End  int64 `json:"end"`
	N    int   `json:"n"`
	CPU  []num `json:"cpu,omitempty"`
	Temp []num `json:"temp,omitempty"`
	Mem  []num `json:"mem,omitempty"`
}

type liveData struct {
	V      string              `json:"v"`
	Up     int64               `json:"up,omitempty"`
	CPU    *num                `json:"cpu,omitempty"`
	Temp   *num                `json:"temp,omitempty"`
	Mem    *num                `json:"mem,omitempty"`
	Disks  []disk              `json:"disks,omitempty"`
	Series series              `json:"series"`
	Links  map[string]linkInfo `json:"links"`
	Wx     map[string]weather  `json:"wx,omitempty"`
}

// data for one page: a value whose widget is not on the page is not sent at all
func (m *monitor) data(c Config, v, rng string) liveData {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	r := m.rings[rng]
	n := slots
	if rng == "5m" {
		n = 150
	}
	tail := func(s []num) []num { return append([]num{}, s[max(0, len(s)-n):]...) }
	d := liveData{V: v, Links: map[string]linkInfo{}, Series: series{Step: r.Step, End: (r.Last + 1) * r.Step, N: n}}
	val := func(f float64) *num { x := num(f); return &x }
	if c.has("uptime") {
		d.Up = m.up
	}
	if c.has("cpu") {
		d.CPU, d.Series.CPU = val(m.now.CPU), tail(r.CPU)
	}
	if c.has("temp") {
		d.Temp, d.Series.Temp = val(m.now.Temp), tail(r.Temp)
	}
	if c.has("memory") {
		d.Mem, d.Series.Mem = val(m.now.Mem), tail(r.Mem)
	}
	if c.has("disk") {
		d.Disks = m.disks
	}
	for _, k := range c.Links {
		if s := m.links[k.target()]; s != nil && k.Check && !k.Hidden {
			d.Links[k.ID] = s.info(now)
		}
	}
	for _, p := range c.places() {
		if w := m.wx[p]; w != nil && w.ok {
			if d.Wx == nil {
				d.Wx = map[string]weather{}
			}
			d.Wx[p] = *w
		}
	}
	return d
}
