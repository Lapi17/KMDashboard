"use strict";
// The public page. The admin preview runs the same code and sends the draft in a message.
(() => {
  const preview = location.pathname.endsWith("/preview");
  const HU = {
    "CPU load": "Processzor terheltsége", "CPU temperature": "Processzor hőmérséklete", "Memory": "Memória", "Storage": "Tárhely",
    "Date and time": "Dátum és idő", "Uptime": "Üzemidő", "Links": "Linkek", "Services": "Szolgáltatások", "Weather": "Időjárás", "Countdown": "Visszaszámlálás",
    "Online": "Elérhető", "Offline": "Nem elérhető", "Checking": "Ellenőrzés", "Home network only": "Csak otthoni hálózaton", "Opens in a new tab": "Új lapon nyílik",
    "5 min": "5 perc", "1 hour": "1 óra", "24 hours": "24 óra", "Time range": "Időtáv", "Change theme": "Világos vagy sötét téma",
    "average {}": "átlag {}", "highest {}": "legmagasabb {}", "No sensor data": "Nincs szenzoradat", "Collecting data": "Adatgyűjtés folyamatban", "now": "most",
    "{} days": "{} nap", "{} hours": "{} óra", "{} min": "{} perc", "without a restart": "újraindítás nélkül", "System disk": "Rendszerlemez",
    "{} available in the last 24 hours": "{} rendelkezésre állás az elmúlt 24 órában", "No data yet": "Még nincs adat",
    "All services are online": "Minden szolgáltatás elérhető", "{} not available": "{} nem elérhető", "of {} online": "/ {} elérhető",
    "The time has come": "Elérkezett", "No connection to the server. Retrying…": "Nincs kapcsolat a szerverrel. Újrapróbálás…",
    "Loading": "Betöltés", "highest {}, lowest {}": "legmagasabb {}, legalacsonyabb {}",
    "Clear": "Derült", "Partly cloudy": "Részben felhős", "Cloudy": "Borult", "Fog": "Köd", "Rain": "Eső", "Snow": "Havazás", "Thunderstorm": "Zivatar",
  };
  let cfg = JSON.parse(document.getElementById("cfg").textContent), lang = "en", data = null, range = null, widgets = [], linkEls = {}, sheet = null, timer = 0;
  const store = { get: k => { try { return localStorage.getItem(k); } catch { return null; } }, set: (k, v) => { try { localStorage.setItem(k, v); } catch { /* private window */ } } };

  const t = (s, ...a) => { let o = lang === "hu" ? HU[s] || s : s; for (const v of a) o = o.replace("{}", v); return o; };
  const nf = (v, d = 0) => v.toLocaleString(lang, { minimumFractionDigits: d, maximumFractionDigits: d });
  const pct = v => nf(v) + "%", deg = v => nf(v) + " °C";

  function el(tag, attrs = {}, ...kids) {
    const e = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs)) {
      if (v == null || v === false) continue;
      if (k === "class") e.className = v;
      else if (k === "vars") for (const [p, x] of Object.entries(v)) { if (x) e.style.setProperty(p, x); }
      else if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
      else e.setAttribute(k, v === true ? "" : v);
    }
    e.append(...kids.filter(k => k != null && k !== false));
    return e;
  }
  const svg = (tag, attrs = {}) => { const e = document.createElementNS("http://www.w3.org/2000/svg", tag); for (const k in attrs) e.setAttribute(k, attrs[k]); return e; };
  const imgURL = ref => "img/" + ref.slice(4);
  const pic = (ref, fallback) => ref && ref.startsWith("img:") ? el("img", { src: imgURL(ref), alt: "" }) : (ref || fallback);
  const initial = s => [...s.trim()][0]?.toLocaleUpperCase() || "•";
  const lum = hex => { const c = [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16) / 255).map(v => v <= .04045 ? v / 12.92 : ((v + .055) / 1.055) ** 2.4); return .2126 * c[0] + .7152 * c[1] + .0722 * c[2]; };

  // ---- look
  const systemDark = matchMedia("(prefers-color-scheme: dark)");
  const FONTS = { hanken: "Hanken,system-ui,sans-serif", system: "system-ui,sans-serif", serif: "Charter,'Bitstream Charter',Cambria,Georgia,serif", mono: "ui-monospace,'Cascadia Code',Menlo,Consolas,monospace", rounded: "ui-rounded,'Arial Rounded MT Bold',Nunito,Quicksand,system-ui,sans-serif" };
  function applyTheme() {
    const root = document.documentElement, th = cfg.theme;
    const own = !preview && cfg.themeToggle ? store.get("kmd-theme") : null;
    const mode = own || th.mode, dark = mode === "dark" || mode === "auto" && systemDark.matches;
    root.dataset.theme = dark ? "dark" : "light";
    const p = dark ? th.dark : th.light, set = (k, v) => v ? root.style.setProperty(k, v) : root.style.removeProperty(k);
    set("--bg", p.bg); set("--card", p.card); set("--text", p.text);
    set("--accent", th.accent); set("--on-accent", lum(th.accent) > .36 ? "#10171d" : "#fff");
    set("--font", FONTS[th.font]); set("--radius", th.radius + "px"); set("--width", cfg.layout.width + "px");
    set("--bg-image", th.background && `url("${new URL(imgURL(th.background), location.href).href}")`); set("--dim", String(th.dim / 100));
    document.body.classList.toggle("has-bg", !!th.background);
    document.body.dataset.card = th.card;
    if (!sheet) { sheet = new CSSStyleSheet(); document.adoptedStyleSheets = [sheet]; }
    sheet.replaceSync(th.css || "");
  }
  systemDark.addEventListener("change", applyTheme);

  // ---- text widget: a small safe subset of Markdown, built from DOM nodes only
  function inline(s) {
    const out = [], re = /\*\*(.+?)\*\*|\*(.+?)\*|\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g; let i = 0, m;
    while ((m = re.exec(s))) {
      out.push(s.slice(i, m.index)); i = re.lastIndex;
      if (m[1]) out.push(el("strong", {}, m[1])); else if (m[2]) out.push(el("em", {}, m[2]));
      else out.push(el("a", { href: m[4], target: "_blank", rel: "noopener noreferrer" }, m[3]));
    }
    return [...out, s.slice(i)];
  }
  function markdown(src) {
    const box = el("div", { class: "md" }); let ul = null, p = null;
    for (const line of src.split("\n")) {
      const li = line.match(/^\s*[-*]\s+(.*)/), h = line.match(/^#{1,3}\s+(.*)/);
      if (li) { p = null; if (!ul) box.append(ul = el("ul")); ul.append(el("li", {}, ...inline(li[1]))); continue; }
      ul = null;
      if (h) { p = null; box.append(el("h3", {}, ...inline(h[1]))); }
      else if (!line.trim()) p = null;
      else if (p) p.append(el("br"), ...inline(line));
      else box.append(p = el("p", {}, ...inline(line)));
    }
    return box;
  }

  // ---- chart: one series, so the widget's title names it; crosshair and value on hover, touch and arrow keys
  function chart(fmt, fixed) {
    const box = el("div", { class: "chart", tabindex: "0", role: "img" }), s = svg("svg"), tip = el("div", { class: "tip", hidden: true });
    box.append(s, tip);
    let vals = [], meta = null, geo = null, hover = null;
    const time = (ms, sec) => new Date(ms).toLocaleTimeString(lang, { hour: "2-digit", minute: "2-digit", second: sec ? "2-digit" : undefined });
    function draw() {
      const W = box.clientWidth, H = box.clientHeight; if (!W || !meta) return;
      s.replaceChildren(); s.setAttribute("viewBox", `0 0 ${W} ${H}`);
      const real = vals.filter(v => v != null);
      let lo = 0, hi = 100;
      if (!fixed && real.length) { lo = Math.floor((Math.min(...real) - 4) / 10) * 10; hi = Math.ceil((Math.max(...real) + 4) / 10) * 10; if (hi - lo < 20) hi = lo + 20; }
      const L = 42, R = 6, T = 8, B = 24, pw = W - L - R, ph = H - T - B;
      const x = i => L + (meta.n - vals.length + i) / (meta.n - 1) * pw, y = v => T + (hi - v) / (hi - lo) * ph;
      for (const v of [lo, (lo + hi) / 2, hi]) {
        s.append(svg("line", { class: "gridline", x1: L, x2: W - R, y1: y(v), y2: y(v) }));
        const tx = svg("text", { x: L - 8, y: y(v) + 4, "text-anchor": "end" }); tx.textContent = fixed ? v + "%" : v + "°"; s.append(tx);
      }
      const start = meta.end - meta.n * meta.step;
      [[start, L, "start"], [(start + meta.end) / 2, L + pw / 2, "middle"], [null, W - R, "end"]].forEach(([at, px, a]) => {
        const tx = svg("text", { x: px, y: H - 4, "text-anchor": a }); tx.textContent = at == null ? t("now") : time(at * 1000); s.append(tx);
      });
      let line = "", area = "", from = null, last = null;
      const close = i => { if (from != null) area += `L${x(i)} ${y(lo)}L${x(from)} ${y(lo)}Z`; from = null; };
      vals.forEach((v, i) => {
        if (v == null) { close(i - 1); return; }
        const c = `${from == null ? "M" : "L"}${x(i).toFixed(1)} ${y(v).toFixed(1)}`;
        if (from == null) from = i;
        line += c; area += c; last = i;
      });
      close(vals.length - 1);
      s.append(svg("path", { class: "area", d: area }), svg("path", { class: "line", d: line }));
      geo = { x, y, L, pw };
      const at = hover != null && vals[hover] != null ? hover : last;
      if (at != null) {
        if (hover != null) s.append(svg("line", { class: "cross", x1: x(at), x2: x(at), y1: T, y2: T + ph }));
        s.append(svg("circle", { class: "dot", cx: x(at), cy: y(vals[at]), r: 4.5 }));
      }
      tip.hidden = hover == null || at == null;
      if (!tip.hidden) {
        const ms = (meta.end - (vals.length - at) * meta.step) * 1000;
        tip.textContent = `${fmt(vals[at])}, ${time(ms, meta.step < 60)}`;
        const half = tip.offsetWidth / 2; tip.style.left = Math.max(half, Math.min(W - half, x(at))) + "px";
      }
    }
    const pick = i => { hover = i == null ? null : Math.max(0, Math.min(vals.length - 1, i)); draw(); };
    box.addEventListener("pointermove", e => { if (geo && vals.length) pick(Math.round((e.clientX - box.getBoundingClientRect().left - geo.L) / geo.pw * (meta.n - 1)) - (meta.n - vals.length)); });
    box.addEventListener("pointerleave", () => pick(null)); box.addEventListener("blur", () => pick(null));
    box.addEventListener("keydown", e => { const d = { ArrowLeft: -1, ArrowRight: 1 }[e.key]; if (d) { e.preventDefault(); pick((hover ?? vals.length) + d * Math.max(1, Math.round(meta.n / 60))); } });
    new ResizeObserver(draw).observe(box);
    return { box, set(v, m, label) { vals = v; meta = m; box.setAttribute("aria-label", label); draw(); } };
  }

  // ---- widgets: each returns its element and what to do when new data arrives
  const names = { cpu: "CPU load", temp: "CPU temperature", memory: "Memory", disk: "Storage", clock: "Date and time", uptime: "Uptime", status: "Services", weather: "Weather", countdown: "Countdown" };
  function sensor(w, body, key, skey, fmt, unit, fixed) {
    const big = el("p", { class: "big" }), sub = el("p", { class: "sub" }), bar = el("i"), ch = w.style === "chart" ? chart(fmt, fixed) : null;
    body.append(big, sub);
    if (ch) body.append(ch.box);
    if (w.style === "meter") body.append(el("div", { class: "meter" }, bar));
    return d => {
      const v = d[key];
      if (v == null) big.textContent = "–"; else big.replaceChildren(nf(v), el("small", {}, unit));
      const vals = d.series[skey] || [], real = vals.filter(x => x != null);
      const avg = real.reduce((a, b) => a + b, 0) / real.length, max = Math.max(...real);
      sub.textContent = real.length ? `${t("average {}", fmt(avg))}, ${t("highest {}", fmt(max))}` : t(v == null && key === "temp" ? "No sensor data" : "Collecting data");
      if (ch) ch.set(vals, d.series, `${w.title || t(names[w.type])}: ${sub.textContent}`);
      bar.style.width = Math.min(100, v ?? 0) + "%";
    };
  }
  const wxKinds = [[0, "☀️", "Clear"], [2, "⛅", "Partly cloudy"], [3, "☁️", "Cloudy"], [48, "🌫️", "Fog"], [67, "🌧️", "Rain"], [77, "🌨️", "Snow"], [82, "🌧️", "Rain"], [86, "🌨️", "Snow"], [99, "⛈️", "Thunderstorm"]];
  const build = {
    cpu: (w, b) => sensor(w, b, "cpu", "cpu", pct, "%", true),
    temp: (w, b) => sensor(w, b, "temp", "temp", deg, "°C", false),
    memory: (w, b) => sensor(w, b, "mem", "mem", pct, "%", true),
    disk: (w, b) => { const box = el("div"); b.append(box); return d => box.replaceChildren(...(d.disks || []).map(k => el("div", { class: "disk" }, el("p", {}, el("span", {}, k.name || t("System disk")), el("span", {}, pct(k.used))), el("div", { class: "meter" }, el("i", { vars: { width: k.used + "%" } }))))); },
    clock: (w, b) => {
      const a = el("p", { class: "time" }), c = el("p", { class: "date" }); b.append(a, c);
      const f = () => { const n = new Date(); a.textContent = n.toLocaleTimeString(lang, { hour: "2-digit", minute: "2-digit", second: w.seconds ? "2-digit" : undefined }); c.textContent = n.toLocaleDateString(lang, { weekday: "long", year: "numeric", month: "long", day: "numeric" }); };
      f(); f.everySecond = true; return f;
    },
    uptime: (w, b) => {
      const a = el("p", { class: "big" }), c = el("p", { class: "sub" }, t("without a restart")); b.append(a, c);
      return d => { const s = d.up || 0, dd = Math.floor(s / 86400), h = Math.floor(s % 86400 / 3600), m = Math.floor(s % 3600 / 60); a.textContent = (dd ? [t("{} days", dd), t("{} hours", h)] : [t("{} hours", h), t("{} min", m)]).join(" "); };
    },
    status: (w, b) => {
      const a = el("p", { class: "big" }), c = el("p", { class: "sub" }); b.append(a, c);
      return d => { const l = Object.values(d.links), up = l.filter(x => x.s === 1).length, down = l.filter(x => x.s === 0).length; a.replaceChildren(String(up), el("small", {}, " " + t("of {} online", l.length))); c.textContent = down ? t("{} not available", down) : up === l.length && up ? t("All services are online") : t("Checking"); };
    },
    weather: (w, b) => {
      const box = el("div"); b.append(box);
      return d => {
        const x = d.wx?.[w.place]; if (!x) { box.replaceChildren(el("p", { class: "sub" }, t(w.place ? "Loading" : "No data yet"))); return; }
        const k = wxKinds.find(k => x.code <= k[0]) || wxKinds[8];
        box.replaceChildren(el("div", { class: "wx" }, el("span", { class: "em", "aria-hidden": "true" }, k[1]), el("p", { class: "big" }, nf(x.t), el("small", {}, "°C"))), el("p", { class: "sub" }, `${t(k[2])}, ${t("highest {}, lowest {}", nf(x.hi) + "°", nf(x.lo) + "°").toLowerCase()}`));
      };
    },
    countdown: (w, b) => {
      const a = el("p", { class: "big" }), c = el("p", { class: "sub" }, w.text || ""); b.append(a, c);
      const f = () => { const s = Math.floor((new Date(w.date) - Date.now()) / 1000); if (isNaN(s)) { a.textContent = "–"; return; } a.textContent = s <= 0 ? t("The time has come") : (s >= 86400 ? [t("{} days", Math.floor(s / 86400)), t("{} hours", Math.floor(s % 86400 / 3600))] : [t("{} hours", Math.floor(s / 3600)), t("{} min", Math.floor(s % 3600 / 60))]).join(" "); };
      f(); f.everySecond = true; return f;
    },
    text: (w, b) => { b.append(markdown(w.text || "")); },
    image: (w, b, card) => { card.classList.add("w-image"); if (w.image) b.append(el("img", { src: imgURL(w.image), alt: w.text || "" })); if (w.text) b.append(el("p", { class: "cap sub" }, w.text)); },
    embed: (w, b, card) => { card.classList.add("w-embed"); if (w.url) b.append(el("iframe", { src: w.url, title: w.title || new URL(w.url).hostname, sandbox: "allow-scripts allow-same-origin allow-popups allow-forms", referrerpolicy: "strict-origin-when-cross-origin", allowfullscreen: true, loading: "lazy", vars: { "--h": (w.height || 320) + "px" } })); },
  };
  function widget(w) {
    const linked = w.type === "image" && w.url, title = w.title || (names[w.type] ? t(names[w.type]) : "");
    const place = w.type === "weather" && !w.title && w.place ? w.place : title;
    const card = el(linked ? "a" : "section", { class: "card w", "data-size": w.size, "data-type": w.type, "data-id": w.id, vars: { "--size": String(w.size), "--s": w.color || `var(--${{ cpu: "cpu", temp: "temp", memory: "memory" }[w.type] || "accent"})` }, href: linked && w.url, target: linked && "_blank", rel: linked && "noopener noreferrer" });
    if (place && w.type !== "image") card.append(el("h2", {}, place));
    return { card, update: build[w.type](w, card, card) };
  }

  // ---- links
  function linkCard(k) {
    const l = cfg.layout, st = k.check ? el("span", { class: "state", "data-s": "-1" }, el("i"), el("span", {}, t("Checking"))) : null;
    const hours = k.check && l.history ? el("span", { class: "hours", role: "img" }) : null, desc = [k.desc, k.local && t("Home network only")].filter(Boolean).join(" · ");
    const a = el(k.url ? "a" : "div", { class: "card link" + (desc ? "" : " bare"), "data-id": k.id, href: k.url, target: k.url && "_blank", rel: k.url && "noopener noreferrer", vars: { "--c": k.color } },
      el("span", { class: "link-icon", "aria-hidden": "true" }, pic(k.icon, initial(k.name))), el("span", { class: "link-name" }, k.name), st, desc && el("span", { class: "link-desc" }, desc), hours);
    linkEls[k.id] = { st, hours };
    return el("li", {}, a);
  }
  function updateLinks(d) {
    for (const [id, x] of Object.entries(d.links)) {
      const e = linkEls[id]; if (!e?.st) continue;
      e.st.dataset.s = x.s; e.st.lastChild.textContent = t(["Checking", "Offline", "Online"][x.s + 1]);
      if (!e.hours) continue;
      const label = x.p == null ? t("No data yet") : t("{} available in the last 24 hours", nf(x.p, x.p === 100 ? 0 : 1) + "%");
      e.hours.title = label; e.hours.setAttribute("aria-label", label);
      e.hours.replaceChildren(...x.h.map(v => el("i", { "data-s": v == null ? null : v >= 99.5 ? "ok" : v > 0 ? "part" : "bad" })));
    }
  }

  // ---- page
  const stale = el("div", { class: "stale", role: "status", hidden: true });
  function render() {
    lang = cfg.lang === "auto" ? ((navigator.language || "en").toLowerCase().startsWith("hu") ? "hu" : "en") : cfg.lang;
    document.documentElement.lang = lang; document.title = cfg.title; range ||= cfg.layout.range;
    applyTheme(); linkEls = {};
    const y = scrollY, groups = new Map();
    for (const k of cfg.links) { if (!groups.has(k.group || "")) groups.set(k.group || "", []); groups.get(k.group || "").push(k); }
    const nav = cfg.links.length ? el("nav", { class: "links", "aria-label": t("Links"), "data-style": cfg.layout.linkStyle }, ...[...groups].map(([g, ks]) => el("section", {}, g && el("h2", {}, g), el("ul", {}, ...ks.map(linkCard))))) : null;
    const side = el("div", { class: "side" }, el("header", { class: "profile" }, el("div", { class: "avatar", "aria-hidden": "true" }, pic(cfg.avatar, initial(cfg.title))), el("div", {}, el("h1", {}, cfg.title), cfg.subtitle && el("p", {}, cfg.subtitle))), nav);
    widgets = cfg.widgets.map(widget);
    const charts = cfg.widgets.some(w => ["cpu", "temp", "memory"].includes(w.type));
    const seg = charts && el("div", { class: "seg", role: "group", "aria-label": t("Time range") }, ...[["5m", "5 min"], ["1h", "1 hour"], ["24h", "24 hours"]].map(([r, n]) => el("button", { type: "button", "aria-pressed": String(r === range), onclick: e => { range = r; for (const b of e.currentTarget.parentNode.children) b.setAttribute("aria-pressed", String(b === e.currentTarget)); poll(); } }, t(n))));
    const toggle = cfg.themeToggle && el("button", { type: "button", class: "icon-btn", "aria-label": t("Change theme"), title: t("Change theme"), onclick: () => { store.set("kmd-theme", document.documentElement.dataset.theme === "dark" ? "light" : "dark"); applyTheme(); } });
    if (toggle) { const s = svg("svg", { viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", "stroke-width": 2 }); s.append(svg("circle", { cx: 12, cy: 12, r: 8.5 }), svg("path", { d: "M12 3.5a8.5 8.5 0 0 1 0 17z", fill: "currentColor" })); toggle.append(s); }
    const main = widgets.length || toggle ? el("main", { class: "main" }, (seg || toggle) && el("div", { class: "bar" }, seg, toggle), el("div", { class: "grid" }, ...widgets.map(w => w.card))) : null;
    document.getElementById("page").replaceChildren(el("div", { class: "page", "data-links": cfg.layout.links }, side, main, cfg.footer && el("footer", { class: "foot" }, cfg.footer)), stale);
    if (data) update(data);
    scrollTo(0, y);
  }
  function update(d) { for (const w of widgets) if (w.update && !w.update.everySecond) w.update(d); updateLinks(d); }
  setInterval(() => { for (const w of widgets) if (w.update?.everySecond) w.update(); }, 1000);

  let run = 0, misses = 0;
  async function poll() {
    clearTimeout(timer); const me = ++run;
    try {
      const r = await fetch("api/data?r=" + range); if (!r.ok) throw 0;
      const d = await r.json(); if (me !== run) return;
      if (!preview && d.v !== cfg.v) { const c = await fetch("api/config"); if (c.ok) { cfg = await c.json(); data = d; render(); } }
      data = d; misses = 0; stale.hidden = true; update(d);
    } catch { if (me !== run) return; if (++misses > 1) { stale.textContent = t("No connection to the server. Retrying…"); stale.hidden = false; } }
    if (!document.hidden) timer = setTimeout(poll, range === "5m" || misses ? 2000 : 5000);
  }
  document.addEventListener("visibilitychange", () => { if (document.hidden) clearTimeout(timer); else poll(); });
  if (preview) {
    addEventListener("message", e => { if (e.origin !== location.origin || e.source !== parent) return; if (e.data.config) { const r = cfg.layout.range; cfg = e.data.config; if (cfg.layout.range !== r) range = cfg.layout.range; render(); poll(); } if (e.data.focus) document.querySelector(`[data-id="${CSS.escape(e.data.focus)}"]`)?.scrollIntoView({ block: "center", behavior: "smooth" }); });
    addEventListener("click", e => { const c = e.target.closest?.("[data-id]"); if (c) { e.preventDefault(); parent.postMessage({ select: c.dataset.id }, location.origin); } else if (e.target.closest?.("a")) e.preventDefault(); }, true);
    parent.postMessage({ ready: true }, location.origin);
  }
  render(); poll();
})();
