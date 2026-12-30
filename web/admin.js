"use strict";
(() => {
  const HU = {
    "Sign in": "Belépés", "Admin password": "Admin jelszó", "Set in the Docker settings of the container.": "A konténer Docker beállításaiban adható meg.",
    "Wrong password.": "Hibás jelszó.", "Too many failed attempts. Try again in 10 minutes.": "Túl sok hibás próbálkozás. Próbáld újra 10 perc múlva.",
    "Sign in again.": "Jelentkezz be újra.", "Bad request.": "Hibás kérés.", "The server cannot be reached.": "A szerver nem érhető el.",
    "Links": "Linkek", "Widgets": "Widgetek", "Appearance": "Megjelenés", "Page": "Oldal", "Advanced": "Haladó", "Preview": "Előnézet",
    "Publish": "Közzététel", "Discard changes": "Módosítások elvetése", "Sign out": "Kilépés", "Open public page": "Nyilvános oldal",
    "Unpublished changes": "Nem közzétett módosítások", "Everything is published": "Minden közzétéve", "Published": "Közzétéve", "Changes discarded": "Módosítások elvetve", "Undo": "Visszavonás",
    "Computer": "Számítógép", "Phone": "Telefon", "Click an item to edit it": "Kattints egy elemre a szerkesztéséhez",
    "Add link": "Link hozzáadása", "New link": "Új link", "Name": "Név", "Address": "Cím", "Description": "Leírás", "Group": "Csoport", "Icon": "Ikon", "Color": "Szín", "Default": "Alap",
    "No links yet. Add the first one, and it appears on the public page with its status.": "Még nincs link. Add hozzá az elsőt, és az állapotával együtt megjelenik a nyilvános oldalon.",
    "Links with the same group name appear together under a heading.": "Az azonos csoportnevű linkek közös címsor alá kerülnek.",
    "Show whether it is available": "Elérhetőség mutatása", "Address to check (optional)": "Ellenőrzött cím (nem kötelező)",
    "Use it when the server reaches the service at another address, for example http://192.168.0.10:8096 or tcp://192.168.0.10:25565. Visitors never see it.": "Akkor kell, ha a szerver más címen éri el a szolgáltatást, például http://192.168.0.10:8096 vagy tcp://192.168.0.10:25565. A látogatók soha nem látják.",
    "Check now": "Ellenőrzés most", "Checking…": "Ellenőrzés…", "It is available.": "Elérhető.", "Not available: {}": "Nem elérhető: {}",
    "Delete": "Törlés", "Move up": "Feljebb", "Move down": "Lejjebb", "Hide": "Elrejtés", "Show": "Megjelenítés", "Drag to reorder": "Húzd az átrendezéshez", "Hidden": "Rejtett", "{} deleted": "{} törölve", "Duplicate": "Másolat",
    "Visitors from the internet cannot open this address, so the page shows the name and the status without the address.": "Ezt a címet az internetről nem lehet megnyitni, ezért az oldalon csak a név és az állapot látszik, a cím nem.",
    "Add widget": "Widget hozzáadása", "No widgets. Choose one below.": "Nincs widget. Válassz egyet lent.",
    "CPU load": "Processzor terheltsége", "CPU temperature": "Processzor hőmérséklete", "Memory": "Memória", "Storage": "Tárhely", "Date and time": "Dátum és idő", "Uptime": "Üzemidő",
    "Services": "Szolgáltatások", "Weather": "Időjárás", "Countdown": "Visszaszámlálás", "Text": "Szöveg", "Image": "Kép", "Embedded page": "Beágyazott oldal",
    "Title": "Cím", "Leave empty for the default": "Üresen hagyva az alapértelmezett", "Width": "Szélesség", "Quarter": "Negyed", "Half": "Fél", "Three quarters": "Háromnegyed", "Full": "Teljes",
    "Display": "Megjelenítés módja", "Chart": "Grafikon", "Number": "Szám", "Bar": "Sáv", "Show seconds": "Másodpercek mutatása",
    "# Heading, **bold**, *italic*, - list, [link](https://…)": "# Címsor, **félkövér**, *dőlt*, - lista, [link](https://…)",
    "Date": "Dátum", "Text below": "Alatta lévő szöveg", "City": "Város", "The city is visible to everyone. The data comes from Open-Meteo.": "A várost mindenki látja. Az adat az Open-Meteótól jön.",
    "Caption": "Képaláírás", "Address opened on click (optional)": "Kattintásra megnyíló cím (nem kötelező)", "Height (pixels)": "Magasság (képpont)",
    "Only https:// addresses work, and the other site must allow embedding.": "Csak https:// cím használható, és a másik oldalnak engednie kell a beágyazást.",
    "Ready-made looks": "Kész kinézetek", "Harbor": "Kikötő", "Forest": "Erdő", "Plum": "Szilva", "Graphite": "Grafit", "Sunrise": "Napkelte", "Terminal": "Terminál",
    "Colors": "Színek", "Theme": "Téma", "Follow the visitor's device": "A látogató eszköze szerint", "Light": "Világos", "Dark": "Sötét", "Visitors can switch between light and dark": "A látogatók válthatnak világos és sötét között",
    "Accent color": "Kiemelő szín", "Light theme": "Világos téma", "Dark theme": "Sötét téma", "Background": "Háttér", "Cards": "Kártyák", "Letters": "Betűk",
    "The letters are hard to read on this card color.": "Ezen a kártyaszínen nehezen olvashatók a betűk.",
    "Shapes and letters": "Formák és betűk", "Font": "Betűtípus", "System font": "Rendszer-betű", "Serif": "Talpas", "Monospace": "Írógépes", "Rounded": "Lekerekített", "Card style": "Kártyastílus", "Plain": "Sima", "Outlined": "Keretes", "Shadow": "Árnyékos", "Frosted glass": "Tejüveg",
    "Corner rounding": "Sarkok lekerekítése", "Background image": "Háttérkép", "Fade the image": "Kép halványítása",
    "Layout": "Elrendezés", "Place of the links": "Linkek helye", "Left": "Bal oldalon", "Right": "Jobb oldalon", "Above the widgets": "A widgetek felett", "Below the widgets": "A widgetek alatt",
    "Link style": "Linkek stílusa", "List": "Lista", "Tiles": "Csempék", "Compact": "Tömör", "Show the last 24 hours of the links": "Linkek elmúlt 24 órájának mutatása", "Page width": "Oldal szélessége",
    "Charts start with": "Grafikonok kezdő időtávja", "5 minutes": "5 perc", "1 hour": "1 óra", "24 hours": "24 óra",
    "Introduction": "Bemutatkozás", "Logo": "Logó", "Emoji or letters": "Emoji vagy betűk", "Upload image": "Kép feltöltése", "Remove image": "Kép eltávolítása", "Footer": "Lábléc", "Language": "Nyelv", "Visitor's language": "A látogató nyelve", "Address of the public page": "A nyilvános oldal címe",
    "Used by the button above and in shared previews.": "A fenti gomb és a megosztási előnézet használja.", "Search engines may list the page": "A keresők megjeleníthetik az oldalt",
    "Checking the links": "Linkek ellenőrzése", "Seconds between checks": "Ellenőrzések közti idő (másodperc)", "Show home network addresses": "Otthoni hálózati címek mutatása",
    "Makes links such as http://192.168.0.10 clickable. Turn it on only if the page is not public, because it reveals addresses of your network.": "A http://192.168.0.10-hez hasonló linkek is kattinthatók lesznek. Csak akkor kapcsold be, ha az oldal nem nyilvános, mert a hálózatod címei látszanak.",
    "Your own CSS": "Saját CSS", "Changes any part of the page. External files are not loaded.": "Az oldal bármely részét módosíthatja. Külső fájlt nem tölt be.",
    "Backup": "Biztonsági mentés", "Download settings": "Beállítások letöltése", "Load settings": "Beállítások betöltése", "Reset everything": "Minden alaphelyzetbe", "Uploaded images are not part of the file.": "A feltöltött képek nincsenek benne a fájlban.",
    "Settings loaded. Publish them to make them visible.": "Beállítások betöltve. A közzététel után lesznek láthatók.", "Reset. Publish it to make it visible.": "Alaphelyzetbe állítva. A közzététel után lesz látható.", "This is not a settings file.": "Ez nem beállításfájl.",
    "This is not a valid address.": "Ez nem érvényes cím.", "The address must start with https:// or http://": "A címnek így kell kezdődnie: https:// vagy http://", "The address must start with https://": "A címnek így kell kezdődnie: https://", "The address must start with https:// or http:// or tcp://": "A címnek így kell kezdődnie: https://, http:// vagy tcp://",
    "The address must not contain a username or password.": "A cím nem tartalmazhat felhasználónevet vagy jelszót.", "This is not a valid date.": "Ez nem érvényes dátum.", "This address only works on your home network.": "Ez a cím csak az otthoni hálózaton működik.",
    "Give this link a name.": "Adj nevet ennek a linknek.", "A tcp:// address needs a port number.": "A tcp:// címhez portszám is kell.", "Some settings need to be corrected.": "Néhány beállítást javítani kell.",
    "The page was changed in another window. Reload to see the newest settings.": "Az oldalt egy másik ablakban módosították. Töltsd újra a legfrissebb beállításokhoz.",
    "The settings could not be saved. Check the data folder.": "A beállításokat nem sikerült menteni. Ellenőrizd az adatmappát.", "The image could not be saved. Check the data folder.": "A képet nem sikerült menteni. Ellenőrizd az adatmappát.",
    "The image is too large.": "A kép túl nagy.", "Only PNG, JPEG, WebP and GIF images can be used.": "Csak PNG, JPEG, WebP és GIF kép használható.", "These settings cannot be read.": "Ezek a beállítások nem olvashatók.",
  };
  const boot = JSON.parse(document.getElementById("cfg").textContent), app = document.getElementById("app");
  let lang = "en", cfg, saved, base, defaults, problems = [], tab = "links", open = null, publicView = null, live = {}, frame, timer, seq = 0, ready = false;
  const setLang = l => { lang = l === "hu" || l === "en" ? l : (navigator.language || "en").toLowerCase().startsWith("hu") ? "hu" : "en"; document.documentElement.lang = lang; };
  const t = (s, ...a) => { let o = lang === "hu" ? HU[s] || s : s; for (const v of a) o = o.replace("{}", v); return o; };
  const dark = matchMedia("(prefers-color-scheme: dark)"), theme = () => { document.documentElement.dataset.theme = dark.matches ? "dark" : "light"; };
  dark.addEventListener("change", theme); theme(); setLang(boot.lang);

  function el(tag, attrs = {}, ...kids) {
    const e = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs)) {
      if (v == null || v === false) continue;
      if (k === "class") e.className = v; else if (k === "value") e.value = v; else if (k === "vars") for (const [p, x] of Object.entries(v)) e.style.setProperty(p, x);
      else if (k.startsWith("on")) e.addEventListener(k.slice(2), v); else e.setAttribute(k, v === true ? "" : v);
    }
    if (tag === "select" && attrs.value != null) queueMicrotask(() => { e.value = attrs.value; });
    e.append(...kids.flat().filter(k => k != null && k !== false)); return e;
  }
  const ICONS = { up: "M6 14l6-6 6 6", down: "M6 10l6 6 6-6", eye: "M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12zM12 9.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5", off: "M4 4l16 16M9.5 5.4A10 10 0 0 1 12 5c6 0 10 7 10 7a17 17 0 0 1-3 3.600M6 7.500A17 17 0 0 0 2 12s4 7 10 7a10 10 0 0 0 4-.9", grip: "M9 6h.01M15 6h.01M9 12h.01M15 12h.01M9 18h.01M15 18h.01" };
  const ico = n => { const s = document.createElementNS("http://www.w3.org/2000/svg", "svg"), p = document.createElementNS("http://www.w3.org/2000/svg", "path"); s.setAttribute("viewBox", "0 0 24 24"); s.setAttribute("aria-hidden", "true"); p.setAttribute("d", ICONS[n]); if (n === "grip") p.setAttribute("stroke-width", "3"); s.append(p); return s; };
  const id = () => [...crypto.getRandomValues(new Uint8Array(6))].map(b => b.toString(16).padStart(2, "0")).join("");
  const copy = o => JSON.parse(JSON.stringify(o));

  async function api(method, path, body, extra = {}) {
    let r;
    try { r = await fetch("api/" + path, { method, headers: { "X-KMD": "1", ...extra }, body: body instanceof Blob ? body : body === undefined ? undefined : JSON.stringify(body) }); }
    catch { throw new Error(t("The server cannot be reached.")); }
    const j = await r.json().catch(() => ({}));
    if (r.status === 401 && path !== "login") { if (cfg) sessionStorage.setItem("kmd-draft", JSON.stringify({ cfg, base })); login(); }
    if (!r.ok) { const e = new Error(t(j.error || "Bad request.")); e.status = r.status; e.problems = j.problems; throw e; }
    return j;
  }
  function toast(msg, undo) {
    document.querySelector(".toast")?.remove();
    const x = el("div", { class: "toast" + (undo ? "" : " plain"), role: "status" }, msg, undo && el("button", { type: "button", onclick: () => { undo(); x.remove(); } }, t("Undo")));
    document.body.append(x); setTimeout(() => x.remove(), undo ? 9000 : 4500);
  }

  // ---- sign-in
  function login() {
    ready = false; clearTimeout(timer);
    if (document.querySelector(".login")) return;
    const pw = el("input", { type: "password", id: "pw", autocomplete: "current-password", required: true }), err = el("p", { class: "err", role: "alert" }), b = el("button", { class: "btn main" }, t("Sign in"));
    app.replaceChildren(el("div", { class: "login" }, el("form", { onsubmit: async e => {
      e.preventDefault(); b.disabled = true; err.textContent = "";
      try { await api("POST", "login", { password: pw.value }); await start(); } catch (x) { err.textContent = x.message; pw.select(); } b.disabled = false;
    } }, el("img", { src: "assets/icon.svg", alt: "" }), el("h1", {}, boot.title), el("div", { class: "f" }, el("label", { for: "pw" }, t("Admin password")), pw, el("p", { class: "hint" }, t("Set in the Docker settings of the container."))), err, b)));
    pw.focus();
  }

  // ---- fields: they read and write one property of the draft
  let n = 0;
  const problem = path => problems.find(p => p.path === path);
  function wrap(label, input, o = {}) {
    const i = "f" + ++n; input.id = i;
    const f = el("div", { class: "f" }, el("label", { for: i }, t(label)), o.around ? o.around(input) : input, o.hint && el("p", { class: "hint" }, t(o.hint)));
    if (o.path) { f.dataset.path = o.path; f.append(el("p", { class: "err", role: "alert" })); }
    return f;
  }
  const text = (obj, key, label, o = {}) => wrap(label, el(o.area ? "textarea" : "input", { type: o.area ? null : o.type || "text", value: obj[key] ?? "", placeholder: o.ph, class: o.cls, spellcheck: o.cls ? "false" : null, maxlength: o.max, oninput: e => { obj[key] = e.target.value; o.after?.(); changed(); } }), o);
  const num = (obj, key, label, min, max, o = {}) => wrap(label, el("input", { type: "number", min, max, value: obj[key], onchange: e => { obj[key] = e.target.value = Math.max(min, Math.min(max, Math.round(+e.target.value) || min)); changed(); } }), o);
  const slide = (obj, key, label, min, max, unit) => { const out = el("span", { class: "hint" }, obj[key] + unit); const f = wrap(label, el("input", { type: "range", min, max, step: max > 1000 ? 20 : 1, value: obj[key], oninput: e => { obj[key] = +e.target.value; out.textContent = obj[key] + unit; changed(); } })); f.firstChild.append(" ", out); return f; };
  const pick = (obj, key, label, opts, o = {}) => wrap(label, el("select", { value: String(obj[key]), onchange: e => { obj[key] = typeof opts[0][0] === "number" ? +e.target.value : e.target.value; changed(); if (o.redraw) panel(); } }, opts.map(([v, x]) => el("option", { value: v }, t(x)))), o);
  const tick = (obj, key, label, hint, redraw) => { const c = el("input", { type: "checkbox", onchange: e => { obj[key] = e.target.checked; changed(); if (redraw) panel(); } }); c.checked = !!obj[key]; return el("label", { class: "check" }, c, el("b", {}, t(label)), hint && el("span", { class: "hint" }, t(hint))); };
  const colorField = (obj, key, label, fallback, after) => {
    const clear = el("button", { type: "button", onclick: () => { obj[key] = ""; i.value = fallback; clear.hidden = true; after?.(); changed(); } }, t("Default"));
    const i = el("input", { type: "color", value: obj[key] || fallback, oninput: e => { obj[key] = e.target.value; clear.hidden = false; after?.(); changed(); } }); clear.hidden = !obj[key];
    return wrap(label, i, { around: x => el("div", { class: "colr" }, x, clear) });
  };
  // images are redrawn in the browser before upload: smaller, and without hidden data such as the place where a photo was taken
  async function shrink(file, max) {
    const bmp = await createImageBitmap(file).catch(() => { throw new Error(t("Only PNG, JPEG, WebP and GIF images can be used.")); });
    const k = Math.min(1, max / Math.max(bmp.width, bmp.height)), c = el("canvas"); c.width = Math.max(1, Math.round(bmp.width * k)); c.height = Math.max(1, Math.round(bmp.height * k));
    c.getContext("2d").drawImage(bmp, 0, 0, c.width, c.height);
    return new Promise((ok, no) => c.toBlob(b => b ? ok(b) : no(new Error("canvas")), "image/webp", .86));
  }
  function image(obj, key, label, max, emoji) {
    const box = el("div", { class: "up" }), file = el("input", { type: "file", accept: "image/png,image/jpeg,image/webp,image/gif", hidden: true, onchange: async () => {
      const f = file.files[0]; if (!f) return; file.value = "";
      try { obj[key] = (await api("POST", "upload", await shrink(f, max))).image; draw(); changed(); refreshHeads(); } catch (e) { toast(e.message); }
    } });
    const draw = () => {
      const img = (obj[key] || "").startsWith("img:");
      box.replaceChildren(...[img && el("img", { class: "th", src: "img/" + obj[key].slice(4), alt: "" }), !img && emoji && el("input", { type: "text", value: obj[key] || "", maxlength: 8, "aria-label": t("Emoji or letters"), placeholder: t("Emoji or letters"), oninput: e => { obj[key] = e.target.value; changed(); refreshHeads(); } }),
        el("button", { type: "button", class: "btn", onclick: () => file.click() }, t("Upload image")), img && el("button", { type: "button", class: "mini", onclick: () => { obj[key] = ""; draw(); changed(); refreshHeads(); } }, t("Remove image")), file].filter(Boolean));
    };
    draw(); return el("div", { class: "f" }, el("span", { class: "lab" }, t(label)), box);
  }

  // ---- lists of links and widgets
  const KINDS = { cpu: "CPU load", temp: "CPU temperature", memory: "Memory", disk: "Storage", clock: "Date and time", uptime: "Uptime", status: "Services", weather: "Weather", countdown: "Countdown", text: "Text", image: "Image", embed: "Embedded page" };
  const GLYPH = { cpu: "%", temp: "°C", memory: "M", disk: "T", clock: "⏱", uptime: "↑", status: "✓", weather: "☀", countdown: "⏳", text: "A", image: "▣", embed: "⧉" };
  const SIZES = [[1, "Quarter"], [2, "Half"], [3, "Three quarters"], [4, "Full"]];
  const isPrivate = u => { try { const h = new URL(u).hostname; return /^(10\.|127\.|192\.168\.|169\.254\.|172\.(1[6-9]|2\d|3[01])\.|100\.(6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.)/.test(h) || !h.includes(".") || /\.(local|lan|home|internal|home\.arpa|localhost|localdomain|ts\.net)$/.test(h); } catch { return false; } };
  let heads = [], dragging = null;
  const refreshHeads = () => heads.forEach(f => f());

  function list(arr, kind, describe, editor) {
    const box = el("div", { class: "items" });
    arr.forEach((it, i) => {
      const isOpen = open === it.id, nm = el("b"), sub = el("span"), ic = el("span", { class: "ic", "aria-hidden": "true" }), dot = kind === "links" ? el("span", { class: "dot" }) : null;
      const move = d => { arr.splice(i, 1); arr.splice(i + d, 0, it); changed(); panel(); document.querySelector(`[data-item="${it.id}"] .sq[data-d="${d}"]:not(:disabled)`)?.focus(); };
      const e = el("div", { class: "item" + (isOpen ? " open" : ""), "data-item": it.id,
        ondragover: x => { if (dragging?.arr === arr) { x.preventDefault(); e.classList.add("over"); } }, ondragleave: () => e.classList.remove("over"),
        ondrop: x => { x.preventDefault(); if (dragging?.arr !== arr) return; const from = arr.indexOf(dragging.it); arr.splice(from, 1); arr.splice(i, 0, dragging.it); changed(); panel(); } },
        el("div", { class: "row" },
          el("span", { class: "grip", draggable: "true", title: t("Drag to reorder"), ondragstart: x => { dragging = { arr, it }; x.dataTransfer.setData("text/plain", it.id); x.dataTransfer.setDragImage(e, 10, 10); }, ondragend: () => { dragging = null; document.querySelectorAll(".over").forEach(o => o.classList.remove("over")); } }, ico("grip")),
          el("button", { type: "button", class: "head", "aria-expanded": String(isOpen), onclick: () => { open = isOpen ? null : it.id; panel(); if (open) frame?.contentWindow.postMessage({ focus: it.id }, location.origin); } }, ic, el("span", { class: "nm" }, nm, sub)), dot,
          kind === "links" && el("button", { type: "button", class: "sq", title: t(it.hidden ? "Show" : "Hide"), "aria-label": t(it.hidden ? "Show" : "Hide"), onclick: () => { it.hidden = !it.hidden; changed(); panel(); } }, ico(it.hidden ? "off" : "eye")),
          el("button", { type: "button", class: "sq", "data-d": "-1", disabled: i === 0, title: t("Move up"), "aria-label": t("Move up"), onclick: () => move(-1) }, ico("up")),
          el("button", { type: "button", class: "sq", "data-d": "1", disabled: i === arr.length - 1, title: t("Move down"), "aria-label": t("Move down"), onclick: () => move(1) }, ico("down"))),
        isOpen && el("div", { class: "edit" }, editor(it), el("div", { class: "actions" },
          el("button", { type: "button", class: "btn", onclick: () => { const c = { ...copy(it), id: id() }; arr.splice(i + 1, 0, c); open = c.id; changed(); panel(); } }, t("Duplicate")),
          el("button", { type: "button", class: "btn danger", onclick: () => { arr.splice(i, 1); open = null; changed(); panel(); toast(t("{} deleted", describe(it).name), () => { arr.splice(i, 0, it); changed(); panel(); }); } }, t("Delete")))));
      heads.push(() => {
        const d = describe(it); nm.textContent = d.name; sub.textContent = d.sub; ic.replaceChildren(d.icon.startsWith("img:") ? el("img", { src: "img/" + d.icon.slice(4), alt: "" }) : d.icon);
        e.classList.toggle("off", !!it.hidden); e.classList.toggle("has-err", problems.some(p => p.path.startsWith(`${kind}.${it.id}.`))); if (dot) dot.dataset.s = it.check ? live[it.id]?.s ?? "" : "";
      });
      box.append(e);
    });
    return box;
  }

  function linkEditor(k) {
    const p = `links.${k.id}.`, groups = [...new Set(cfg.links.map(l => l.group).filter(Boolean))], note = el("p", { class: "hint" }, t("Visitors from the internet cannot open this address, so the page shows the name and the status without the address."));
    const upd = () => { refreshHeads(); note.hidden = cfg.showPrivate || !isPrivate(k.url); }; upd();
    const res = el("span", { class: "hint", role: "status" });
    const g = text(k, "group", "Group", { hint: "Links with the same group name appear together under a heading.", after: refreshHeads }); g.querySelector("input").setAttribute("list", "groups");
    return [text(k, "name", "Name", { path: p + "name", max: 80, after: upd }), text(k, "url", "Address", { type: "url", ph: "https://", path: p + "url", after: upd }), note, text(k, "desc", "Description", { max: 200 }),
      image(k, "icon", "Icon", 128, true), colorField(k, "color", "Color", cfg.theme.accent), g, el("datalist", { id: "groups" }, groups.map(x => el("option", { value: x }))),
      tick(k, "check", "Show whether it is available", null, true),
      k.check && text(k, "checkUrl", "Address to check (optional)", { path: p + "checkUrl", hint: "Use it when the server reaches the service at another address, for example http://192.168.0.10:8096 or tcp://192.168.0.10:25565. Visitors never see it." }),
      k.check && el("div", { class: "actions" }, el("button", { type: "button", class: "btn", onclick: async e => { const b = e.currentTarget; b.disabled = true; res.textContent = t("Checking…"); try { const r = await api("POST", "check", { url: k.url, checkUrl: k.checkUrl }); res.textContent = r.ok ? t("It is available.") : t("Not available: {}", r.reason); } catch (x) { res.textContent = x.message; } b.disabled = false; } }, t("Check now")), res)];
  }
  function widgetEditor(w) {
    const p = `widgets.${w.id}.`, c = { cpu: ["#257de0"], temp: ["#f47230"], memory: ["#00b894"], disk: [cfg.theme.accent] }[w.type];
    return [w.type !== "image" && text(w, "title", "Title", { ph: t("Leave empty for the default"), max: 80, after: refreshHeads }), pick(w, "size", "Width", SIZES),
      ["cpu", "temp", "memory"].includes(w.type) && pick(w, "style", "Display", [["chart", "Chart"], ["number", "Number"], ["meter", "Bar"]]), c && colorField(w, "color", "Color", c[0]),
      w.type === "clock" && tick(w, "seconds", "Show seconds"),
      w.type === "text" && text(w, "text", "Text", { area: true, hint: "# Heading, **bold**, *italic*, - list, [link](https://…)", max: 5000, after: refreshHeads }),
      w.type === "countdown" && [text(w, "date", "Date", { type: "datetime-local", path: p + "date" }), text(w, "text", "Text below")],
      w.type === "weather" && text(w, "place", "City", { hint: "The city is visible to everyone. The data comes from Open-Meteo.", after: refreshHeads }),
      w.type === "image" && [image(w, "image", "Image", 1800), text(w, "text", "Caption"), text(w, "url", "Address opened on click (optional)", { type: "url", ph: "https://", path: p + "url" })],
      w.type === "embed" && [text(w, "url", "Address", { type: "url", ph: "https://", path: p + "url", hint: "Only https:// addresses work, and the other site must allow embedding." }), num(w, "height", "Height (pixels)", 80, 1200)]].flat();
  }

  const PRESETS = [
    ["Harbor", { accent: "#0f7c80", light: {}, dark: {} }],
    ["Forest", { accent: "#3d7a3a", light: { bg: "#e4eadf", card: "#fafcf7", text: "#1c2a1b" }, dark: { bg: "#111911", card: "#1a251a", text: "#e3ecdf" } }],
    ["Plum", { accent: "#a03a78", light: { bg: "#efe6ee", card: "#fffbfe", text: "#2d1a2b" }, dark: { bg: "#1a1119", card: "#271a26", text: "#f1e4ee" } }],
    ["Graphite", { accent: "#4a5562", light: { bg: "#e3e5e8", card: "#ffffff", text: "#1b1f24" }, dark: { bg: "#16181b", card: "#212429", text: "#eceef0" } }],
    ["Sunrise", { accent: "#d1572b", light: { bg: "#fbdcc4", card: "#fffaf5", text: "#33201a" }, dark: { bg: "#241612", card: "#33211b", text: "#f8e8de" } }],
    ["Terminal", { accent: "#1f9d55", light: { bg: "#dfe8e2", card: "#f6faf7", text: "#0f2418" }, dark: { bg: "#050a07", card: "#0d1611", text: "#c9f2d8" }, font: "mono", radius: 2, card: "outline" }],
  ];
  const lum = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16) / 255).map(v => v <= .04045 ? v / 12.92 : ((v + .055) / 1.055) ** 2.4).reduce((s, v, i) => s + v * [.2126, .7152, .0722][i], 0);
  function palette(p, label, def) {
    const warn = el("p", { class: "err" }, t("The letters are hard to read on this card color."));
    const chk = () => { const a = lum(p.card || def.card), b = lum(p.text || def.text); warn.hidden = (Math.max(a, b) + .05) / (Math.min(a, b) + .05) >= 4.5; }; chk();
    return el("div", { class: "f" }, el("span", { class: "lab" }, t(label)), el("div", { class: "three" }, colorField(p, "bg", "Background", def.bg, chk), colorField(p, "card", "Cards", def.card, chk), colorField(p, "text", "Letters", def.text, chk)), warn);
  }
  const sect = (title, ...k) => el("section", { class: "sect" }, title && el("h2", {}, t(title)), ...k);

  const TABS = {
    links: () => [el("div", { class: "actions" }, el("button", { type: "button", class: "btn main", onclick: () => { const k = { id: id(), name: "", url: "https://", desc: "", icon: "", group: "", color: "", check: true, checkUrl: "", hidden: false }; cfg.links.push(k); open = k.id; changed(); panel(); const i = document.querySelector(`[data-item="${k.id}"] .edit input`); i?.scrollIntoView({ block: "center" }); i?.focus(); } }, t("Add link"))),
      cfg.links.length ? list(cfg.links, "links", k => ({ name: k.name || t("New link"), sub: [k.hidden && t("Hidden"), k.group, k.url].filter(Boolean).join(" · "), icon: k.icon || ([...(k.name || "").trim()][0] || "•").toUpperCase() }), linkEditor) : el("p", { class: "empty" }, t("No links yet. Add the first one, and it appears on the public page with its status."))],
    widgets: () => [cfg.widgets.length ? list(cfg.widgets, "widgets", w => ({ name: w.title || t(KINDS[w.type]), sub: [w.title && t(KINDS[w.type]), t(SIZES[w.size - 1]?.[1] || "Half"), w.place || (w.type === "text" && (w.text || "").slice(0, 40))].filter(Boolean).join(" · "), icon: GLYPH[w.type] }), widgetEditor) : el("p", { class: "empty" }, t("No widgets. Choose one below.")),
      sect("Add widget", el("div", { class: "kinds" }, Object.entries(KINDS).map(([k, name]) => el("button", { type: "button", class: "btn", onclick: () => { const w = { id: id(), type: k, size: 2, title: "", style: "chart", height: 320 }; cfg.widgets.push(w); open = w.id; changed(); panel(); document.querySelector(`[data-item="${w.id}"]`)?.scrollIntoView({ block: "start", behavior: "smooth" }); } }, t(name)))))],
    look: () => { const th = cfg.theme, l = cfg.layout; return [
      sect("Ready-made looks", el("div", { class: "presets" }, PRESETS.map(([name, p]) => { const b = p.light.bg || "#e6ebee", d = p.dark.bg || "#10171d"; return el("button", { type: "button", class: "preset", onclick: () => { const old = copy(th); Object.assign(th, { font: "hanken", radius: 14, card: "flat" }, copy(p)); for (const m of ["light", "dark"]) th[m] = { bg: "", card: "", text: "", ...p[m] }; changed(); panel(); toast(t(name), () => { cfg.theme = old; changed(); panel(); }); } }, el("i", {}, [b, p.accent, d].map(c => el("b", { vars: { background: c } }))), el("span", {}, t(name))); }))),
      sect("Colors", pick(th, "mode", "Theme", [["auto", "Follow the visitor's device"], ["light", "Light"], ["dark", "Dark"]]), tick(cfg, "themeToggle", "Visitors can switch between light and dark"), colorField(th, "accent", "Accent color", "#0f7c80"),
        palette(th.light, "Light theme", { bg: "#e6ebee", card: "#ffffff", text: "#17212b" }), palette(th.dark, "Dark theme", { bg: "#10171d", card: "#18222a", text: "#e6edf2" }), image(th, "background", "Background image", 2400), slide(th, "dim", "Fade the image", 0, 90, "%")),
      sect("Shapes and letters", el("div", { class: "two" }, pick(th, "font", "Font", [["hanken", "Hanken Grotesk"], ["system", "System font"], ["serif", "Serif"], ["mono", "Monospace"], ["rounded", "Rounded"]]), pick(th, "card", "Card style", [["flat", "Plain"], ["outline", "Outlined"], ["shadow", "Shadow"], ["glass", "Frosted glass"]])), slide(th, "radius", "Corner rounding", 0, 32, " px")),
      sect("Layout", el("div", { class: "two" }, pick(l, "links", "Place of the links", [["left", "Left"], ["right", "Right"], ["top", "Above the widgets"], ["bottom", "Below the widgets"]]), pick(l, "linkStyle", "Link style", [["list", "List"], ["tiles", "Tiles"], ["compact", "Compact"]])), tick(l, "history", "Show the last 24 hours of the links"), slide(l, "width", "Page width", 640, 2400, " px"), pick(l, "range", "Charts start with", [["5m", "5 minutes"], ["1h", "1 hour"], ["24h", "24 hours"]]))]; },
    page: () => [text(cfg, "title", "Title", { max: 80 }), text(cfg, "subtitle", "Introduction", { area: true, max: 300 }), image(cfg, "avatar", "Logo", 256, true), text(cfg, "footer", "Footer", { area: true, max: 500 }),
      pick(cfg, "lang", "Language", [["auto", "Visitor's language"], ["hu", "Magyar"], ["en", "English"]]), text(cfg, "publicUrl", "Address of the public page", { type: "url", ph: "https://", path: "publicUrl", hint: "Used by the button above and in shared previews." }), tick(cfg, "index", "Search engines may list the page")],
    more: () => {
      const file = el("input", { type: "file", accept: "application/json,.json", hidden: true, onchange: async () => { const f = file.files[0]; file.value = ""; if (!f) return; const old = cfg; try { const j = JSON.parse(await f.text()); if (!Array.isArray(j.links) || !Array.isArray(j.widgets) || !j.theme?.light || !j.theme?.dark || !j.layout) throw 0; cfg = { ...copy(defaults), ...j }; for (const a of [cfg.links, cfg.widgets]) for (const x of a) x.id ||= id(); changed(); panel(); toast(t("Settings loaded. Publish them to make them visible."), () => { cfg = old; changed(); panel(); }); } catch { toast(t("This is not a settings file.")); } } });
      return [sect("Checking the links", num(cfg, "interval", "Seconds between checks", 15, 3600), tick(cfg, "showPrivate", "Show home network addresses", "Makes links such as http://192.168.0.10 clickable. Turn it on only if the page is not public, because it reveals addresses of your network.")),
        sect("Your own CSS", text(cfg.theme, "css", "CSS", { area: true, cls: "code", hint: "Changes any part of the page. External files are not loaded.", ph: ".profile h1 { font-size: 40px }" })),
        sect("Backup", el("p", { class: "hint" }, t("Uploaded images are not part of the file.")), el("div", { class: "actions" }, el("button", { type: "button", class: "btn", onclick: () => { const u = URL.createObjectURL(new Blob([JSON.stringify(cfg, null, 1)], { type: "application/json" })); el("a", { href: u, download: "kmdashboard.json" }).click(); setTimeout(() => URL.revokeObjectURL(u), 1000); } }, t("Download settings")), el("button", { type: "button", class: "btn", onclick: () => file.click() }, t("Load settings")), file,
          el("button", { type: "button", class: "btn danger", onclick: () => { const old = cfg; cfg = copy(defaults); changed(); panel(); toast(t("Reset. Publish it to make it visible."), () => { cfg = old; changed(); panel(); }); } }, t("Reset everything")))), el("div", { class: "actions only-s" }, signOut("btn"))];
    },
  };
  const TABNAMES = { links: "Links", widgets: "Widgets", look: "Appearance", page: "Page", more: "Advanced" };

  let ui = {};
  function showProblems() {
    document.querySelectorAll("[data-path]").forEach(f => { const p = problem(f.dataset.path), i = f.querySelector("input,textarea"); f.querySelector(".err").textContent = p ? t(p.msg) : ""; i.setAttribute("aria-invalid", String(!!p)); });
    refreshHeads();
  }
  let lastTab = null;
  function panel() {
    const y = ui.body.scrollTop; heads = [];
    ui.body.replaceChildren(...TABS[tab]()); ui.body.scrollTop = lastTab === tab ? y : 0; lastTab = tab;
    for (const b of ui.tabs.children) b.setAttribute("aria-selected", String(b.dataset.tab === tab && !ui.shell.classList.contains("prev") || b.dataset.tab === "prev" && ui.shell.classList.contains("prev")));
    showProblems();
  }
  const dirty = () => JSON.stringify(cfg) !== saved;
  function status() {
    const d = dirty(); ui.state.textContent = t(d ? "Unpublished changes" : "Everything is published"); ui.pub.disabled = ui.undo.disabled = !d;
    ui.open.hidden = !cfg.publicUrl; if (cfg.publicUrl && /^https?:\/\//.test(cfg.publicUrl)) ui.open.href = cfg.publicUrl;
  }
  let deb;
  function changed() { status(); clearTimeout(deb); deb = setTimeout(sendPreview, 220); }
  async function sendPreview() {
    const me = ++seq;
    try { const r = await api("POST", "preview", cfg); if (me !== seq) return; problems = r.problems; publicView = r.public; showProblems(); push(); } catch (e) { if (e.status !== 401) toast(e.message); }
  }
  const push = () => { if (ready && publicView) frame.contentWindow.postMessage({ config: publicView }, location.origin); };
  function goTo(what) {
    const kind = cfg.links.some(k => k.id === what) ? "links" : cfg.widgets.some(w => w.id === what) ? "widgets" : null; if (!kind) return;
    tab = kind; open = what; ui.shell.classList.remove("prev"); panel(); document.querySelector(`[data-item="${what}"]`)?.scrollIntoView({ block: "start", behavior: "smooth" });
  }
  const signOut = cls => el("button", { type: "button", class: cls, onclick: async () => { await api("POST", "logout").catch(() => {}); cfg = null; login(); } }, t("Sign out"));
  async function publish() {
    clearTimeout(deb); ui.pub.disabled = true;
    try { const r = await api("PUT", "config", cfg, { "X-KMD-Base": base }); base = r.v; cfg = r.config; saved = JSON.stringify(cfg); problems = []; setLang(cfg.lang); shell(); toast(t("Published")); }
    catch (e) { if (e.problems) { problems = e.problems; const [kind, what] = problems[0].path.split("."); if (what) goTo(what); else { tab = "page"; panel(); } showProblems(); document.querySelector("[aria-invalid=true]")?.focus(); } if (e.status !== 401) { toast(e.message); status(); } }
  }
  addEventListener("message", e => { if (e.origin !== location.origin || !frame || e.source !== frame.contentWindow) return; if (e.data.ready) { ready = true; push(); } if (e.data.select) goTo(e.data.select); });
  addEventListener("beforeunload", e => { if (cfg && ui.shell?.isConnected && dirty()) e.preventDefault(); });
  async function pollLive() { clearTimeout(timer); if (!ui.shell?.isConnected) return; if (!document.hidden) try { live = (await api("GET", "data?r=5m")).links; refreshHeads(); } catch { /* the next round tries again */ } timer = setTimeout(pollLive, 5000); }

  function shell() {
    ready = false;
    frame = el("iframe", { src: "preview", title: t("Preview") }); const fr = el("div", { class: "frame" }, frame);
    ui = { body: el("div", { class: "body" }), state: el("span", { class: "state-text", role: "status" }) };
    const sel = k => () => { ui.shell.classList.toggle("prev", k === "prev"); if (k !== "prev") tab = k; panel(); };
    ui.tabs = el("div", { class: "tabs", role: "tablist" }, Object.entries(TABNAMES).map(([k, v]) => el("button", { type: "button", role: "tab", "data-tab": k, onclick: sel(k) }, t(v))), el("button", { type: "button", role: "tab", class: "t-prev", "data-tab": "prev", onclick: sel("prev") }, t("Preview")));
    ui.pub = el("button", { type: "button", class: "btn main", onclick: publish }, t("Publish"));
    ui.undo = el("button", { type: "button", class: "btn", onclick: () => { const old = cfg; cfg = JSON.parse(saved); changed(); panel(); toast(t("Changes discarded"), () => { cfg = old; changed(); panel(); }); } }, t("Discard changes"));
    ui.open = el("a", { class: "btn hide-s", target: "_blank", rel: "noopener", hidden: true }, t("Open public page"));
    const dev = (phone, label) => el("button", { type: "button", "aria-pressed": String(!phone), onclick: e => { fr.classList.toggle("phone", phone); for (const b of e.currentTarget.parentNode.children) b.setAttribute("aria-pressed", String(b === e.currentTarget)); } }, t(label));
    ui.shell = el("div", { class: "shell" }, el("header", { class: "top" }, el("img", { src: "assets/icon.svg", alt: "" }), el("strong", {}, "KM Dashboard"), ui.state, ui.open, ui.undo, ui.pub, signOut("btn hide-s")),
      el("div", { class: "panel" }, ui.tabs, ui.body), el("div", { class: "view" }, el("div", { class: "tools" }, el("span", {}, t("Click an item to edit it")), el("div", { class: "seg" }, dev(false, "Computer"), dev(true, "Phone"))), fr));
    app.replaceChildren(ui.shell); panel(); status(); sendPreview(); pollLive();
  }
  async function start() {
    const r = await api("GET", "config"); cfg = r.config; base = r.v; defaults = r.defaults; saved = JSON.stringify(cfg); setLang(cfg.lang);
    try { const d = JSON.parse(sessionStorage.getItem("kmd-draft")); if (d && d.base === base) cfg = d.cfg; } catch { /* no draft */ } sessionStorage.removeItem("kmd-draft");
    shell();
  }
  start().catch(e => { if (e.status !== 401) { login(); toast(e.message); } });
})();
