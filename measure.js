// measure.js: what a page is, once drawn. It measures and judges nothing:
// webdesign.Check does. Run before any script of the page, it gives the
// function that measures, called when the page is ready:
//
//	measure({ roots, errors }) // both may be left out
//
// Ready is once its pictures are there and it was scrolled through, for what
// shows as it passes: measure waits for nothing. measure.passing(roots),
// called at each stop, remembers what is seen there and hides again.
//
// roots are the document and its shadow roots, when known; errors what its
// scripts did wrong, as text.
(() => {
  // What a page names its own way later is taken now.
  const { Map, Set, Math, String, Number, Range, CSSStyleSheet, DOMPoint, DOMMatrix, WeakSet, WeakMap, Node, Element, HTMLElement, Document, DocumentFragment, ShadowRoot, parseFloat, innerWidth, innerHeight } = window;
  const { stringify } = window.JSON, now = performance.now.bind(performance), context = HTMLCanvasElement.prototype.getContext;
  const style = getComputedStyle.bind(window), scroll = scrollTo.bind(window);
  const most = { els: 5000, texts: 1500, boxes: 20, deep: 40, pairs: 40, icons: 60, ms: 1500 };
  const nothing = /^(HEAD|SCRIPT|STYLE|NOSCRIPT|TEMPLATE|OPTION|OPTGROUP|TITLE|LINK|META|BR|WBR|SOURCE|TRACK|PARAM)$/i;
  const control = "button,a[href],select,textarea,summary,input:not([type=hidden]),[role=button],[role=tab],[role=checkbox],[role=switch],[role=menuitem]";
  const written = "input:not([type=hidden],[type=checkbox],[type=radio],[type=range],[type=color],[type=file],[type=password],[type=image]),textarea";

  // a field named "matches" takes the place of what its form has by that
  // name: all is asked of what forms, documents and roots are made of
  const { getOwnPropertyDescriptor } = window.Object, { apply } = window.Reflect;
  const ask = (kind, name) => {
    const x = getOwnPropertyDescriptor(kind.prototype, name), f = x.get ?? x.value;
    return (of, ...args) => apply(f, of, args);
  };
  const either = (name) => { const a = ask(Document, name), b = ask(ShadowRoot, name); return (root, ...args) => (root === document ? a : b)(root, ...args); };
  const [tagOf, childrenOf, attribute, matches, closest, visible, boxOf, shadowOf, wideOf, tallOf, sideOf, topOf, fullOf, longOf] =
    ["tagName", "children", "getAttribute", "matches", "closest", "checkVisibility", "getBoundingClientRect", "shadowRoot", "clientWidth", "clientHeight", "clientLeft", "clientTop", "scrollWidth", "scrollHeight"].map((n) => ask(Element, n));
  const nodesOf = ask(Node, "childNodes"), parentOf = ask(Node, "parentElement"), rootOf = ask(Node, "getRootNode"), placerOf = ask(HTMLElement, "offsetParent"), says = ask(HTMLElement, "innerText");
  const moves = ask(Element, "getAnimations"), htmlOf = ask(Document, "documentElement"), bodyOf = ask(Document, "body");
  const front = either("elementsFromPoint"), sheets = either("adoptedStyleSheets"), inDocument = ask(Document, "querySelectorAll"), inRoot = ask(DocumentFragment, "querySelectorAll");
  const dress = (root, all) => apply(getOwnPropertyDescriptor((root === document ? Document : ShadowRoot).prototype, "adoptedStyleSheets").set, root, [all]);
  const every = (root) => (root === document ? inDocument : inRoot)(root, "*");

  // what is measured is a number, and none is past what is read
  const round = (v) => Math.max(-1e6, Math.min(1e6, Math.round(v * 100) / 100)) || 0;
  const short = (s, n) => String(s ?? "").slice(0, 400).replace(/\s+/g, " ").trim().slice(0, n);
  const up = (e) => parentOf(e) ?? rootOf(e).host;
  const own = (e) => [...nodesOf(e)].filter((n) => n.nodeType === 3 && n.data.trim());
  const shows = (e) => visible(e, { opacityProperty: true, visibilityProperty: true });
  const placed = (b) => [b.left + window.scrollX, b.top + window.scrollY, b.width, b.height].map(round);

  // colour is r, g, b, and how opaque, whatever way it is written
  const pen = Object.assign(document.createElement("canvas"), { width: 1, height: 1 });
  const ink = context.call(pen, "2d", { willReadFrequently: true }), inks = new Map();
  const colour = (c) => {
    if (!inks.has(c)) {
      ink.clearRect(0, 0, 1, 1);
      ink.fillStyle = "#000";
      ink.fillStyle = c;
      ink.fillRect(0, 0, 1, 1);
      const [r, g, b, a] = ink.getImageData(0, 0, 1, 1).data;
      inks.set(c, [r, g, b, round(a / 255)]);
    }
    return inks.get(c);
  };
  const edge = (s, side) => (s[`border${side}Style`] === "none" || colour(s[`border${side}Color`])[3] < 0.1 ? 0 : round(parseFloat(s[`border${side}Width`])));
  const none = (v) => !v || v === "none" || v === "normal";
  const looks = (s) => ({
    c: colour(s.color), b: colour(s.backgroundColor), o: Number(s.opacity), f: round(parseFloat(s.fontSize)), w: Number(s.fontWeight),
    d: s.display, p: s.position, x: s.overflowX, y: s.overflowY, j: s.objectFit,
    n: ["Top", "Right", "Bottom", "Left"].map((x) => edge(s, x)),
    i: s.backgroundImage !== "none", // a picture or a shade
    z: !/^(auto|cover|100%( 100%| auto)?)$/.test(s.backgroundSize) || /rgba\([^)]*, 0\)|transparent/.test(s.backgroundImage), // not on all of it
    m: !none(s.filter) || !none(s.mixBlendMode) || !none(s.backdropFilter), // its colours are not those written
    h: parseFloat(s.webkitTextStrokeWidth) > 0 || s.textShadow !== "none" || s.webkitTextFillColor !== s.color || s.backgroundClip === "text", // nor its letters'
    e: s.textOverflow === "ellipsis" || !none(s.webkitLineClamp),
    k: s.clip !== "auto" || s.clipPath !== "none",
    t: s.transform !== "none" || !none(s.translate),
  });

  // extras is where a ::before and an ::after of e are, when laid out by
  // themselves, and whether they paint what is under them: no list of what is
  // at a point has them
  const extras = (e) => !(e instanceof HTMLElement) ? [] : ["::before", "::after"].flatMap((x) => {
    const s = style(e, x);
    if (none(s.content) || !/absolute|fixed/.test(s.position)) return [];
    const paints = s.backgroundImage !== "none" || colour(s.backgroundColor)[3] > 0.1 ? 1 : 0;
    if (s.position === "fixed") return [[0, 0, innerWidth, longOf(htmlOf(document)), paints]];
    const c = style(e).position === "static" ? placerOf(e) ?? htmlOf(document) : e, b = boxOf(c);
    const sum = (...names) => names.reduce((all, n) => all + (parseFloat(s[n]) || 0), 0), m = new DOMMatrix(s.transform === "none" ? "" : s.transform);
    if (!(parseFloat(s.left) + parseFloat(s.top) > -Infinity) || !none(s.translate) || Math.abs(m.b) + Math.abs(m.c) > 0.01) return [[...placed(b), paints]]; // near enough
    const around = s.boxSizing === "border-box" ? [0, 0] : [sum("paddingLeft", "paddingRight", "borderLeftWidth", "borderRightWidth"), sum("paddingTop", "paddingBottom", "borderTopWidth", "borderBottomWidth")];
    return [[b.left + window.scrollX + sideOf(c) + sum("left", "marginLeft") + m.e, b.top + window.scrollY + topOf(c) + sum("top", "marginTop") + m.f, sum("width") + around[0], sum("height") + around[1]].map(round).concat(paints)];
  });

  // weight is where the drawing of an icon is, and where its weight is, by
  // asking its shapes: no pixel is read. Nothing when it has none.
  const weight = (svg, until) => {
    const b = boxOf(svg), n = 32;
    const shapes = [...svg.querySelectorAll("path,circle,rect,line,polygon,polyline,ellipse")].slice(0, 20).flatMap((p) => {
      const s = style(p), to = p.getScreenCTM()?.inverse(), fill = s.fill !== "none", stroke = s.stroke !== "none";
      return to && (fill || stroke) && visible(p) && !closest(p, "defs,clipPath,mask,symbol") && !(attribute(p, "d")?.length > 5000) ? [{ p, to, fill, stroke }] : [];
    });
    let l = Infinity, t = Infinity, r = -Infinity, d = -Infinity, x = 0, y = 0, all = 0;
    for (let i = 0; i < n * n; i++) {
      if (i % n === 0 && now() > until) return null;
      const at = new DOMPoint(b.left + ((i % n) + 0.5) * b.width / n, b.top + (Math.floor(i / n) + 0.5) * b.height / n);
      if (!shapes.some(({ p, to, fill, stroke }) => { const q = at.matrixTransform(to); return (fill && p.isPointInFill(q)) || (stroke && p.isPointInStroke(q)); })) continue;
      l = Math.min(l, at.x); r = Math.max(r, at.x); t = Math.min(t, at.y); d = Math.max(d, at.y);
      x += at.x; y += at.y; all++;
    }
    const over = [window.scrollX, window.scrollY];
    return all ? { d: [l + over[0], t + over[1], r - l, d - t].map(round), m: [round(x / all + over[0]), round(y / all + over[1])] } : null;
  };

  const seen = new WeakSet();
  const measure = ({ roots = [document], errors = [] } = {}) => {
    const was = [window.scrollX, window.scrollY], page = htmlOf(document), body = bodyOf(document);
    let until = now() + most.ms, drawings = 0; // once to look, once to ask what is where
    scroll({ left: 0, top: 0, behavior: "instant" });
    const ids = new Map(), rows = new Map(), els = [], texts = [], pictures = [], icons = [], range = new Range();
    const said = { dark: /dark/.test(style(page).colorScheme), w: innerWidth, h: innerHeight, wide: round(fullOf(page)), left: 0, unseen: 0, all: 0, hidden: 0, veil: -1 };
    const id = (e) => { for (; e; e = up(e)) if (ids.has(e)) return ids.get(e); return -1; };

    const spoken = new WeakMap(); // asked once: a parent may have thousands
    const speaks = (e) => { if (!spoken.has(e)) spoken.set(e, own(e).length > 0); return spoken.get(e); };
    const look = (e, s) => {
      const row = looks(s), key = stringify(row);
      if (!rows.has(key)) rows.set(key, [rows.size, row]);
      const used = matches(e, control) && !(/^(checkbox|radio|file)$/.test(e.type) && e.labels?.length), parent = up(e);
      const at = attribute(e, "data-wd-at"), b = boxOf(e), extra = extras(e);
      ids.set(e, els.length);
      els.push({
        t: tagOf(e).toLowerCase(), p: parent ? id(parent) : -1, r: /^\d{1,9}$/.test(at) ? +at : -1, b: placed(b), s: rows.get(key)[0],
        g: extra.length ? extra : undefined,
        o: (tagOf(e) === "IMG" && (!e.alt || s.pointerEvents === "none")) || undefined, // an ornament
        k: used || undefined, // used by a click
        i: (used && s.display === "inline" && !!parent && speaks(parent)) || undefined, // in a sentence
        x: matches(e, ":disabled,:disabled *,[aria-disabled=true]") || undefined,
        a: moves(e).length > 0 || undefined,
        w: used || tagOf(e) === "IMG" ? short(attribute(e, "aria-label") || e.alt || (e instanceof HTMLElement ? says(e) : e.textContent) || attribute(e, "title") || attribute(e, "src")?.replace(/^data:.*/s, "").split(/[?#]/)[0].split("/").pop(), 40) : undefined,
      });
    };
    const write = (e, words, boxes, more) => {
      if (texts.length >= most.texts) return void said.unseen++;
      texts.push({ e: ids.get(e), w: short(words, 40), n: words.trim().length, l: /[\p{L}\p{N}]/u.test(words), b: boxes.slice(0, most.boxes), u: [], ...more });
    };
    // same says whether something seen is in the place of e, or next to it in
    // the same one: a tab, a slide, of which e is another
    const same = (e) => {
      const b = boxOf(e);
      return [...(parentOf(e) ? childrenOf(parentOf(e)) : [])].slice(0, 40).some((x) => {
        const c = x === e || !shows(x) ? null : boxOf(x);
        return c && Math.min(b.right, c.right) - Math.max(b.left, c.left) > b.width / 2 && Math.min(b.bottom, c.bottom) - Math.max(b.top, c.top) > Math.min(b.height, c.height) / 2;
      });
    };
    // veil is what keeps e from being seen, when it takes its place all the
    // same: what is laid over, closed, or on its way waits its turn
    const veils = new Map();
    const veil = (e) => {
      const chain = [];
      for (; e && !veils.has(e); e = up(e)) chain.push(e);
      let top = e ? veils.get(e) : undefined; // null for what waits
      for (const a of chain.reverse()) {
        const s = style(a);
        if (top !== null && (/absolute|fixed/.test(s.position) || matches(a, "dialog,details,[role=dialog],[role=menu],[role=tabpanel],[role=tooltip]") || moves(a).length || (/hidden|clip/.test(s.overflowY) && tallOf(a) < 3))) top = null;
        else if (top === undefined && (+s.opacity <= 0.02 || s.visibility !== "visible")) top = same(a) ? null : a;
        veils.set(a, top);
      }
      return top;
    };
    const read = (e, s) => {
      const quiet = closest(e, "svg,[aria-hidden=true]"), words = own(e);
      if (quiet) return;
      if (matches(e, written)) {
        if (e.value.trim() && shows(e)) write(e, e.value, [placed(boxOf(e))], { f: true });
        return;
      }
      if (!words.length) return;
      const text = words.map((n) => n.data).join(" "), n = text.trim().length;
      said.all += n;
      if (!shows(e)) {
        const over = seen.has(e) ? null : veil(e);
        if (over) { said.hidden += n; if (said.veil < 0) said.veil = id(over); }
        return;
      }
      const boxes = words.flatMap((w) => { range.selectNodeContents(w); return [...range.getClientRects()]; }).filter((b) => b.width > 1 && b.height > 1).map(placed);
      if (boxes.length) write(e, text, boxes);
    };
    const picture = (e, s) => {
      if (!shows(e)) return;
      const inside = (a, b) => parseFloat(s["padding" + a]) + parseFloat(s["padding" + b]), src = e.currentSrc || e.src;
      const state = e.naturalWidth ? 0 : e.complete ? 1 : 2; // there, missing, on its way
      pictures.push({ e: ids.get(e), w: e.naturalWidth, h: e.naturalHeight, bw: round(wideOf(e) - inside("Left", "Right")), bh: round(tallOf(e) - inside("Top", "Bottom")), q: state, v: /\.svgz?([?#]|$)|^data:image\/svg/i.test(src) || undefined });
    };
    // icon: a drawing alone in what holds it, a button or a painted box
    const icon = (e) => {
      if (drawings >= most.icons || !shows(e)) return;
      drawings++;
      let host = e;
      for (let i = 0; i < 3; i++) {
        host = up(host);
        if (!host || own(host).length || childrenOf(host).length !== 1) return;
        const s = style(host);
        if (matches(host, control) || colour(s.backgroundColor)[3] > 0.1 || edge(s, "Left")) break;
        if (i === 2) return;
      }
      const at = weight(e, until);
      if (at) icons.push({ e: ids.get(e), h: id(host), ...at });
    };

    // stack is what is at a point of the page, brought into the window, the
    // first in front, inside web components too
    const stack = (x, y, root = document) => front(root, x, y).flatMap((e) => (shadowOf(e) && root !== shadowOf(e) ? [...stack(x, y, shadowOf(e)).filter((i) => rootOf(i) === shadowOf(e)), e] : [e]));
    const at = (x, y) => {
      if (y < window.scrollY + 1 || y > window.scrollY + innerHeight - 1) scroll({ top: y - innerHeight / 2, behavior: "instant" });
      return [...new Set(stack(x - window.scrollX, y - window.scrollY).map(id))].filter((i) => i >= 0).slice(0, most.deep);
    };
    const under = () => {
      for (const t of texts.toSorted((a, b) => a.b[0][1] - b.b[0][1])) {
        if (now() > until) { said.unseen++; continue; }
        const [x, y, w, h] = t.b[0];
        t.u = (w < 40 ? [1 / 2] : [1 / 2, 1 / 8, 7 / 8]).map((p) => at(x + w * p, y + h / 2));
      }
    };
    // pairs are the texts whose letters share a place: lines close together
    // touch, their letters do not
    const pairs = () => {
      const found = [], boxes = texts.flatMap((t, i) => t.b.map(([x, y, w, h]) => {
        const half = Math.min(h, els[t.e] ? rowOf(t.e).f * 0.7 : h) / 2;
        return { i, l: x, r: x + w, t: y + h / 2 - half, d: y + h / 2 + half };
      })).sort((a, b) => a.t - b.t);
      for (let i = 0; i < boxes.length; i++)
        for (let j = i + 1; j < boxes.length && boxes[j].t < boxes[i].d; j++) {
          const a = boxes[i], b = boxes[j], w = Math.min(a.r, b.r) - Math.max(a.l, b.l), h = Math.min(a.d, b.d) - b.t;
          if (a.i === b.i || w < 4 || h < 4 || w * h < 0.2 * Math.min((a.r - a.l) * (a.d - a.t), (b.r - b.l) * (b.d - b.t))) continue;
          if (found.length >= most.pairs || now() > until) { said.unseen++; return found; }
          found.push({ a: a.i, b: b.i, u: at(Math.max(a.l, b.l) + w / 2, b.t + h / 2) });
        }
      return found;
    };
    const list = [], rowOf = (e) => list[els[e].s];

    const reach = new CSSStyleSheet();
    reach.replaceSync("*{pointer-events:auto!important;transition:none!important}");
    for (const root of roots) {
      for (const e of every(root)) {
        if (nothing.test(tagOf(e)) || (closest(e, "svg") ?? e) !== e || !visible(e)) continue;
        if (els.length >= most.els || now() > until) { said.left++; continue; }
        try {
          const s = style(e);
          look(e, s);
          read(e, s);
          if (tagOf(e) === "IMG") picture(e, s);
          if (tagOf(e) === "svg") icon(e);
        } catch { said.left++; } // one the page made odd is not worth the others
      }
    }
    for (const [i, row] of rows.values()) list[i] = row;
    const way = style(page).overflowX, rolls = way === "visible" && body ? style(body).overflowX : way;
    said.side = said.wide > innerWidth && !/hidden|clip/.test(rolls);
    until = now() + most.ms;
    try {
      for (const root of roots) dress(root, [...sheets(root), reach]);
      under();
      said.pairs = pairs();
    } finally {
      for (const root of roots) dress(root, [...sheets(root)].filter((x) => x !== reach));
      scroll({ left: was[0], top: was[1], behavior: "instant" });
    }
    return stringify({ ...said, styles: list, els, texts, pictures, icons, errors: errors.slice(0, 20).map((x) => short(x, 300)) });
  };
  // what shows only while it is passed by is not hidden
  measure.passing = (roots = [document]) => {
    for (const root of roots) for (const e of every(root)) if (!seen.has(e) && own(e).length && shows(e)) seen.add(e);
  };
  return measure;
})()
