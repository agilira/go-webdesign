// measure.js: what a page is, once drawn. It measures and judges nothing:
// webdesign.Check does. Run before any script of the page, it gives the
// function that measures, called when the page is ready:
//
//	measure({ roots, errors }) // both may be left out
//
// Ready is once its pictures are there and it was scrolled through, for what
// shows as it passes: measure waits for nothing. measure.ready(roots) is a
// promise, kept once those put behind by a style are there. measure.passing(roots),
// called at each stop, remembers what is seen there and hides again.
//
// roots are the document and its shadow roots, when known; errors what its
// scripts did wrong, as text.
(() => {
  // What a page names its own way later is taken now.
  const { Map, Set, Math, String, Number, Range, CSSStyleSheet, DOMPoint, DOMMatrix, WeakSet, WeakMap, Node, Element, HTMLElement, Document, DocumentFragment, ShadowRoot, Image, Promise, setTimeout, parseFloat, innerWidth, innerHeight, CSSKeyframesRule, RegExp } = window;
  const now = performance.now.bind(performance), context = HTMLCanvasElement.prototype.getContext;
  const style = getComputedStyle.bind(window), scroll = scrollTo.bind(window);
  const most = { els: 5000, texts: 1500, boxes: 20, deep: 40, pairs: 40, icons: 60, ms: 1500 };
  const nothing = /^(HEAD|SCRIPT|STYLE|NOSCRIPT|TEMPLATE|OPTION|OPTGROUP|TITLE|LINK|META|BR|WBR|SOURCE|TRACK|PARAM)$/i;
  const control = "button,a[href],select,textarea,summary,input:not([type=hidden]),[role=button],[role=tab],[role=checkbox],[role=switch],[role=menuitem]";
  const written = "input:not([type=hidden],[type=checkbox],[type=radio],[type=range],[type=color],[type=file],[type=password],[type=image]),textarea";

  const field = `:is(${written},select,input[type=password],[contenteditable]):not([contenteditable=false],[type=submit],[type=button],[type=reset],[readonly])`;

  // a field named "matches" takes the place of what its form has by that
  // name: all is asked of what forms, documents and roots are made of
  const { Array } = window, { getOwnPropertyDescriptor, keys } = window.Object, { apply } = window.Reflect;
  const ask = (kind, name) => {
    const x = getOwnPropertyDescriptor(kind.prototype, name), f = x.get ?? x.value;
    return (of, ...args) => apply(f, of, args);
  };
  const either = (name) => { const a = ask(Document, name), b = ask(ShadowRoot, name); return (root, ...args) => (root === document ? a : b)(root, ...args); };
  const [tagOf, childrenOf, attribute, matches, closest, visible, boxOf, shadowOf, wideOf, tallOf, sideOf, topOf, fullOf, longOf] =
    ["tagName", "children", "getAttribute", "matches", "closest", "checkVisibility", "getBoundingClientRect", "shadowRoot", "clientWidth", "clientHeight", "clientLeft", "clientTop", "scrollWidth", "scrollHeight"].map((n) => ask(Element, n));
  const nextTo = ask(Element, "nextElementSibling"), nodesOf = ask(Node, "childNodes"), parentOf = ask(Node, "parentElement"), rootOf = ask(Node, "getRootNode"), placerOf = ask(HTMLElement, "offsetParent"), breadth = ask(HTMLElement, "offsetWidth"), depth = ask(HTMLElement, "offsetHeight"), says = ask(HTMLElement, "innerText");
  const moves = ask(Element, "getAnimations"), htmlOf = ask(Document, "documentElement"), bodyOf = ask(Document, "body");
  const typed = getOwnPropertyDescriptor(Element.prototype, "computedStyleMap") && ask(Element, "computedStyleMap"), linked = either("styleSheets");
  const front = either("elementsFromPoint"), sheets = either("adoptedStyleSheets"), inDocument = ask(Document, "querySelectorAll"), inRoot = ask(DocumentFragment, "querySelectorAll"), insideOf = ask(Element, "querySelectorAll");
  const dress = (root, all) => apply(getOwnPropertyDescriptor((root === document ? Document : ShadowRoot).prototype, "adoptedStyleSheets").set, root, [all]);
  const shadowHost = ask(ShadowRoot, "host"), slotOf = ask(window.Text, "assignedSlot"), nextOf = ask(Element, "assignedSlot");
  const every = (root) => (root === document ? inDocument : inRoot)(root, "*");

  // JSON with no regard to a toJSON of the page's
  const { stringify: quote } = window.JSON;
  const stringify = (x) => Array.isArray(x) ? `[${x.map((v) => stringify(v) ?? "null").join()}]` :
    x && typeof x === "object" ? `{${keys(x).filter((k) => x[k] !== undefined).map((k) => `${quote(k)}:${stringify(x[k])}`).join()}}` : quote(x);

  // what is measured is a number, and none is past what is read
  const round = (v) => Math.max(-1e6, Math.min(1e6, Math.round(v * 100) / 100)) || 0;
  const short = (s, n) => String(s ?? "").slice(0, 400).replace(/\s+/g, " ").trim().slice(0, n);
  // letters are counted as they are seen: a vowel on another is none, and as
  // many spaces are one
  const many = (s, what) => s.length - s.replace(what, "").length;
  const count = (s) => { const one = s.replace(/\s+/g, " ").trim(); return one.length - many(one, /\p{M}/gu); };
  // hostOf is the component e is in; a document may have a picture called host
  const hostOf = (e) => { const root = rootOf(e); return root instanceof ShadowRoot ? shadowHost(root) : undefined; };
  const up = (e) => parentOf(e) ?? hostOf(e);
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
  const border = (s) => { const side = ["Top", "Right", "Bottom", "Left"].find((x) => edge(s, x)); return side && colour(s[`border${side}Color`]); };
  const none = (v) => !v || v === "none" || v === "normal";
  // shades are the colours of what is painted behind, in front first: of each
  // shade those it goes through, and none for one that is not on all of it;
  // photo is the picture under them all, the at-th of what is painted, and
  // both are nothing when they cannot be told
  const told = new Map();
  const bare = (image) => /^none(, none)*$/.test(image);
  const shades = ({ backgroundImage: image, backgroundSize: size, backgroundPosition: place, backgroundRepeat: again }) => {
    if (bare(image)) return { shades: [], at: 0 };
    const key = [image, size, place, again].join("|");
    if (told.has(key)) return told.get(key);
    const all = image.match(/(?:"(?:[^"\\]|\\.)*"|\((?:"(?:[^"\\]|\\.)*"|[^()"]|\([^()]*\))*\)|[^,()"])+/gs)?.map((x) => x.trim()) ?? ["?"]; // null when it is too long
    const at = all.findLastIndex((x) => x !== "none"), photo = /^url\("(.*)"\)$/s.exec(all[at])?.[1].replace(/\\(.)/gs, "$1");
    const moved = /no-repeat|repeat-|round|space/.test(again) && /[1-9.]\d*px/.test(place);
    const whole = !moved && size.split(",").every((x) => /^(auto|cover|100%( 100%| auto)?)$/.test(x.trim()));
    const drawn = all.slice(0, photo ? at : at + 1).filter((x) => x !== "none").map((x) => {
      const through = (/gradient\(/.test(x) ? x.match(/(?:rgba?|hsla?|oklch|oklab|lab|lch|color)\([^()]*\)/g) ?? [] : []);
      // of so many, those left out would matter; round the wheel, those between
      if (through.length > 9 || /\bin (hsl|hwb|lch|oklch)\b/.test(x)) return [];
      return through.length && !whole ? [...through.map(colour), [0, 0, 0, 0]] : through.map(colour);
    });
    const laid = all.slice(0, 20).map((x, n) => gradient(x, nth(size, n), nth(again, n))).filter(Boolean).slice(0, 6);
    const found = { photo, at, laid, shades: drawn.length < 6 && drawn.every((x) => x.length) ? drawn : null };
    told.set(key, found);
    return found;
  };
  // gradient is one as it is written: its colours, how far they go when that
  // is in px, and how large it is when laid again both ways
  const gradient = (x, size, again) => {
    const [, goes, kind, inside] = /^(?:-webkit-)?(repeating-)?(linear|radial|conic)-gradient\((.*)\)$/s.exec(x) ?? [];
    if (!kind) return;
    const one = /(?:rgba?|hsla?|oklch|oklab|lab|lch|color)\([^()]*\)/, stops = listed(inside).filter((s) => one.test(s)).slice(0, 10);
    const far = stops.flatMap((s) => s.replace(one, "").match(/[\d.]+px/g) ?? []).map(parseFloat).filter((n) => n > 0);
    const tile = /^[\d.]+px [\d.]+px$/.test(size) && /^(repeat|round|space)$/.test(again);
    return stops.length ? { k: { linear: 1, radial: 2, conic: 3 }[kind], a: !!goes || undefined, q: stops.map((s) => colour(one.exec(s)[0])), e: far.length ? round(Math.max(...far)) : undefined, h: far.length ? round(Math.min(...far)) : undefined, t: tile ? size.split(" ").map((n) => round(parseFloat(n))) : undefined } : undefined;
  };
  // washes is the place of the gradients behind something, in the list of them
  // from 1, 0 for none
  const gradients = new Map(), shadows = new Map();
  // listing is the place of some in a list of those met, where a page has the
  // same on thousands; past so many what is new is counted, and not told
  let dropped = 0;
  const listing = (list, all) => {
    if (!all?.length) return undefined;
    const key = stringify(all);
    if (!list.has(key) && list.size >= 500) { dropped++; return undefined; }
    if (!list.has(key)) list.set(key, [list.size + 1, all]);
    return list.get(key)[0];
  };
  const washes = (s) => listing(gradients, shades(s).laid);
  // casts is the place of the shadows of a box, or of letters, that may be
  // seen, in the list of them, as washes
  const casts = (v) => {
    const all = none(v) ? [] : listed(v).slice(0, 20).map((x) => {
      const at = (x.match(/-?[\d.]+px/g) ?? []).map((n) => round(parseFloat(n)));
      return { d: [0, 1, 2, 3].map((n) => at[n] ?? 0), i: /inset/.test(x) || undefined, c: colour(x.replace(/inset|-?[\d.]+px/g, "").trim()) };
    }).filter((x) => x.c[3] > 0.04).slice(0, 6);
    return listing(shadows, all);
  };
  // blurred is how much something is, in px
  const blurred = (s) => round(parseFloat(/blur\(([\d.]+)px\)/.exec(s.filter)?.[1])) || undefined;
  // strong is the colour of the thickest border, when it is not that of the
  // first there is
  const strong = (s) => {
    const sides = ["Top", "Right", "Bottom", "Left"], all = sides.map((x) => edge(s, x)), most = Math.max(...all);
    return most && all.indexOf(most) !== all.findIndex(Boolean) ? colour(s[`border${sides[all.indexOf(most)]}Color`]) : undefined;
  };
  // nth is what a list of a style says of the n-th thing painted
  const nth = (list, n) => { const all = list.split(","); return all[n % all.length].trim(); };
  // mixed says whether the colours of all that is in an element are not those
  // written; the shadow of a card changes none
  const mixed = (s) => !!s.filter.replace(/drop-shadow\((?:[^()]|\([^()]*\))*\)|none/g, "").trim() || !none(s.mixBlendMode) || !none(s.maskImage ?? s.webkitMaskImage);
  // gloom is a shadow inside a box, that may be over all of it
  const gloom = ({ boxShadow: shadow }) => {
    if (!/inset/.test(shadow)) return [];
    const wide = shadow.match(/(?:\([^()]*\)|[^,()])+/g).filter((x) => /inset/.test(x) && (x.replace(/\([^()]*\)/g, "").match(/-?[\d.]+px/g) ?? []).reduce((all, n) => all + Math.abs(parseFloat(n)), 0) > 40);
    return wide.length ? [[...wide.slice(0, 9).map((x) => colour(x.replace(/inset|-?[\d.]+px/g, "").trim())), [0, 0, 0, 0]]] : [];
  };
  // frames says whether what is absolute in an element is laid in it, or, when
  // 2, also cut at its side, though it is static
  const frames = (s) => (/paint|strict|content/.test(s.contain) || s.contentVisibility === "auto" ? 2 :
    [s.transform, s.translate, s.rotate, s.scale, s.perspective, s.filter, s.backdropFilter].some((x) => !none(x)) || /transform|translate|rotate|scale|perspective|filter/.test(s.willChange) || /layout/.test(s.contain) ? 1 : undefined);
  // shut says whether a clip leaves nothing; what is not told is auto
  const shut = ({ clip, position }) => {
    const [t, r, b, l] = (clip.match(/-?[\d.]+(?=px)|auto/g) ?? []).map(Number);
    return /absolute|fixed/.test(position) && (b <= t || r <= l);
  };
  // emptied says whether a shape one is cut to has no room in it
  const emptied = (path) => {
    const [, shape, said] = /^(\w+)\((.*?)( round .*)?\)/.exec(path) ?? [];
    if (!shape || /calc/.test(path)) return false;
    if (shape === "circle" || shape === "ellipse") return said.replace(/(^| )at .*/, "").split(" ").some((x) => parseFloat(x) === 0);
    const of = (x) => /%$/.test(x) ? parseFloat(x) : parseFloat(x) >= 0 ? 0 : -Infinity; // px only add to it
    const [t, r = t, b = t, l = r] = said.split(" ");
    if (shape === "inset") return of(t) + of(b) > 99.9 || of(l) + of(r) > 99.9;
    const points = said.replace(/^(evenodd|nonzero), /, "").split(", ").map((x) => x.split(" ").map((v) => parseFloat(v) === 0 ? 0 : v));
    return shape === "polygon" && [0, 1].some((i) => points.every((x) => x[i] === points[0][i])); // it is a line
  };
  // spaced is the room put between letters: in small capitals it is of use
  const spaced = (s) => {
    const by = parseFloat(s.letterSpacing) || 0;
    return s.fontVariantCaps !== "normal" ? 0 : round(/%$/.test(s.letterSpacing) ? by * parseFloat(s.fontSize) / 100 : by);
  };
  const looks = (s) => {
    const letters = /^text(, text)*$/.test(s.backgroundClip), image = !bare(s.backgroundImage) && !letters, inner = gloom(s); // what is cut in the letters is behind none
    return {
    c: colour(s.color), b: letters ? [0, 0, 0, 0] : colour(s.backgroundColor), o: Number(s.opacity), f: round(parseFloat(s.fontSize)), l: round(parseFloat(s.lineHeight)), w: Number(s.fontWeight),
    d: s.display, p: s.position, x: s.overflowX, y: s.overflowY, j: s.objectFit,
    n: ["Top", "Right", "Bottom", "Left"].map((x) => edge(s, x)),
    i: image, // a picture or a shade
    // its shades when they can be told, with the shadow inside it
    q: !image ? (inner.length ? inner : undefined) : /[a-z]/.test(s.backgroundBlendMode.replace(/normal/g, "")) || !shades(s).shades ? undefined : [...inner, ...shades(s).shades],
    u: (image && !!shades(s).photo) || undefined, // a picture is under them
    z: !/^(auto|cover|100%( 100%| auto)?)$/.test(s.backgroundSize) || /rgba\([\d., ]*, 0\)|transparent/.test(s.backgroundImage) || (s.backgroundSize === "auto" && /no-repeat/.test(s.backgroundRepeat) && /url\(/.test(s.backgroundImage)), // not on all of it
    v: !none(s.backdropFilter) || undefined, // a glass: what is behind is not seen as it is
    m: mixed(s) || undefined,
    r: frames(s),
    a: /^(super|sub)$/.test(s.verticalAlign) || undefined, // beside what is larger
    h: parseFloat(s.webkitTextStrokeWidth) > 0 || s.textShadow !== "none" || s.webkitTextFillColor !== s.color || /text/.test(s.backgroundClip), // nor its letters'
    e: s.textOverflow === "ellipsis" || !none(s.webkitLineClamp),
    k: s.clip !== "auto" || s.clipPath !== "none",
    g: emptied(s.clipPath) || shut(s) || undefined, // nothing of it is left
    t: s.transform !== "none" || !none(s.translate),
    dash: s.borderTopStyle === "dashed" || undefined, // a place to drop a file in
    ls: spaced(s) || undefined,
    ff: short(/^\s*("[^"]*"|'[^']*'|[^,]*)/.exec(s.fontFamily)[1].replace(/["']/g, ""), 80),
    ov: ["TopLeft", "TopRight", "BottomRight", "BottomLeft"].every((x) => s[`border${x}Radius`].split(" ").every((r) => /%$/.test(r) && parseFloat(r) >= 50)) || undefined, // round by half of it, whatever it is
    rad: Math.max(...["TopLeft", "TopRight", "BottomRight", "BottomLeft"].map((x) => { const r = s[`border${x}Radius`].split(" ")[0]; return r.endsWith("%") ? (parseFloat(r) ? 1e4 : 0) : round(parseFloat(r)); })) || undefined, // of its size is taken for as round as can be
    bc: border(s),
    es: strong(s),
    sh: casts(s.boxShadow),
    ts: casts(s.textShadow),
    bl: blurred(s),
    gr: letters ? undefined : washes(s),
    gt: letters && (colour(s.color)[3] < 0.1 || colour(s.webkitTextFillColor)[3] < 0.1) ? washes(s) : undefined, // seen through its letters
    rf: (/(^|[\s,])(ui-)?serif\s*$/.test(s.fontFamily)) || undefined,
    it: /^(italic|oblique)/.test(s.fontStyle) || undefined,
    s: s.visibility !== "visible" || undefined, // not there to be seen
    };
  };

  // tint is the place of some shades in the list of them, -1 for none told: a
  // page has the same on thousands
  const tints = new Map();
  const tint = (all) => {
    if (!all.length) return -1;
    const key = stringify(all);
    if (!tints.has(key)) tints.set(key, [tints.size, all]);
    return tints.get(key)[0];
  };

  // listed are the parts of a list of a style, those in brackets whole
  const listed = (v) => (v.match(/(?:\((?:[^()]|\([^()]*\))*\)|[^,()])+/g) ?? []).map((x) => x.trim());
  const lasts = (v) => (parseFloat(v) || 0) * (/ms$/.test(v) ? 1 : 1000);
  // curve is a way to go from a start to an end, by the four numbers of a
  // cubic-bezier; nothing for one in steps, or of many
  const curves = new Map([["ease", [0.25, 0.1, 0.25, 1]], ["ease-in", [0.42, 0, 1, 1]], ["ease-out", [0, 0, 0.58, 1]], ["ease-in-out", [0.42, 0, 0.58, 1]], ["linear", [0, 0, 1, 1]]]);
  const curve = (v) => curves.get(v) ?? (/^cubic-bezier\(/.test(v) ? v.slice(13).split(",").map((n) => round(parseFloat(n))) : undefined);
  // steps is how far across and down a frame puts what it moves, as written
  const words = (v) => v.match(/(?:\((?:[^()]|\([^()]*\))*\)|[^\s()])+/g) ?? [];
  const steps = (s) => {
    const all = [["left", "0"], ["marginLeft", "0"], ["0", "top"], ["0", "marginTop"]].filter((x) => x.some((n) => s[n])).map((x) => x.map((n) => s[n] || "0"));
    if (s.translate) all.push(words(s.translate));
    for (const [, way, by] of s.transform.matchAll(/translate(X|Y|3d)?\(((?:[^()]|\([^()]*\))*)\)/g)) all.push(way === "Y" ? ["0", by] : by.split(","));
    return all;
  };
  // of is the first of what a page lists, by its place: it may have changed
  // how a list is gone through
  const of = (list, most) => { const all = []; for (let i = 0; i < Math.min(list?.length || 0, most); i++) all.push(list[i]); return all; };

  // styles is what the sheets of a page say of what moves in it: what answers
  // to being pointed at, pressed or given the focus, and by what; what the
  // frames of an animation change, and how far they go; whether it is calm for
  // who asked for less, and whether some of it cannot be read, or, when vague,
  // told. A sheet of fonts alone is no loss.
  const lessMotion = ["prefers", "reduced", "motion"].join("-"); // written so, or this would be found in a page it is put in
  const asks = /\\.|:(?:hover|active|focus(?:-visible|-within)?)(?![\w-])/g; // a name may have one in it, after a backslash
  // then is a selector as if what it asks for were so: what is asked is as
  // anything is, and what is for when it is not so is for this. It is nothing
  // when it asks for none; over is whether it is for what is pointed at, and
  // off for what is not
  const then = (selector) => {
    let to = "", over = false, off = false, asked = false;
    for (let i = 0; i < selector.length; ) {
      if (selector.startsWith(":not(", i)) {
        let end = i + 5;
        for (let open = 1; open && end < selector.length; end++) open += selector[end] === "(" ? 1 : selector[end] === ")" ? -1 : 0;
        const said = selector.slice(i, end), not = [...said.matchAll(asks)].some(([x]) => x[0] !== "\\");
        off ||= not;
        to += not ? ":is(*)" : said;
        i = end;
      } else {
        const next = selector.indexOf(":not(", i), end = next < 0 ? selector.length : next;
        to += selector.slice(i, end).replace(asks, (x) => { if (x[0] === "\\") return x; asked = true; over ||= x === ":hover"; return ":is(*)"; });
        i = end;
      }
    }
    return asked || off ? { to, over, off } : undefined;
  };
  const styles = (roots) => {
    const said = { answers: new Map(), frames: new Map(), calm: false, sealed: false, vague: false }, until = now() + most.ms / 3;
    let left = 20000, kept = 100000;
    const calms = (media) => { said.calm ||= (media ?? "").includes(lessMotion); };
    const framed = (rule) => {
      const names = new Set(), at = [];
      let comes;
      for (const { style: s, keyText } of of(rule.cssRules, 100)) {
        for (const name of of(s, 100)) if (!/^animation/.test(name)) names.add(name);
        at.push(steps(s));
        if (s.opacity === "" || s.opacity >= 0.5) continue;
        if (/(^|, *)(0%|from)/.test(keyText)) comes ??= true;
        if (/100%|to/.test(keyText)) comes = false; // it goes away
      }
      said.frames.set(rule.name, { names: [...names], at, comes: comes || undefined });
    };
    // answer finds what a style is for once it is pointed at. Of one that
    // cannot be told, it matters only if it may show something, or stop it
    const answer = (selector, { style: s }, root) => {
      if (!s.length) return;
      const lost = () => { said.vague ||= of(s, 200).some((n) => /^(opacity|all|animation|--)/.test(n)); };
      if (selector.length > 2000) return lost();
      const is = then(selector);
      if (!is) return;
      if (/::(slotted|part)|:host|:scope/.test(is.to)) return lost(); // it goes out of where it is written
      let all;
      try { all = (root === document ? inDocument : inRoot)(root, is.to); } catch { return lost(); }
      const one = { names: new Set(of(s, 200)), s, over: is.over, off: is.off };
      for (const e of of(all, kept)) {
        if (!said.answers.has(e)) said.answers.set(e, []);
        said.answers.get(e).push(one);
        kept--;
      }
      if (kept <= 0) said.vague = true;
    };
    const read = (rules, root, holds, deep = 0) => {
      for (const rule of of(rules, 20000)) {
        if (left-- < 0 || deep > 20 || now() > until) return void (said.vague = true);
        const media = rule.media?.mediaText;
        calms(media);
        if (/^\s*print\s*$/.test(media) || (media?.includes(lessMotion) && /reduce\s*\)/.test(media) && !/\bnot\b/.test(media))) continue; // not for this window
        if (rule.styleSheet) open(rule.styleSheet, root, deep + 1);
        else if (rule instanceof CSSKeyframesRule) framed(rule);
        else {
          const mine = rule.selectorText, all = !mine ? holds : !holds ? mine : mine.includes("&") ? mine.replaceAll("&", `:is(${holds})`) : `:is(${holds}) ${mine}`;
          if (all && rule.style) answer(all, rule, root); // one with no selector is of what it is in
          if (rule.cssRules) read(rule.cssRules, root, /scope/i.test(rule.constructor.name) ? ":scope" : all, deep + 1);
        }
      }
    };
    const open = (sheet, root, deep) => {
      if (sheet.disabled) return;
      calms(sheet.media?.mediaText);
      let rules;
      try { rules = sheet.cssRules; } catch { said.sealed ||= !/font/i.test(sheet.href ?? ""); return; }
      read(rules, root, undefined, deep); // none while it is on its way
    };
    for (const root of of(roots, 5000)) for (const sheet of [...of(linked(root), 500), ...of(sheets(root), 500)]) try { open(sheet, root); } catch { said.vague = true; }
    for (const e of inDocument(document, "script:not([src])")) calms(e.textContent);
    return said;
  };

  // extras is where a ::before and an ::after of e are, when laid out by
  // themselves, and whether they paint what is under them: no list of what is
  // at a point has them
  const extras = (e) => !(e instanceof HTMLElement) ? [] : ["::before", "::after"].flatMap((x) => {
    const s = style(e, x);
    if (none(s.content)) return [];
    const by = new DOMMatrix(s.transform === "none" ? "" : s.transform);
    if (Math.abs(by.a * by.d - by.b * by.c) < 1e-4) return []; // drawn to nothing, until it is pointed at
    const l = washes(s), f = blurred(s), wears = l || f ? { l, f, o: round(Number(s.opacity)), c: f && colour(s.backgroundColor) } : {};
    const paints = s.backgroundImage !== "none" || colour(s.backgroundColor)[3] > 0.1 ? 1 : 0, back = shades(s);
    // its colours, as opaque as it is; none when they cannot be told
    const colours = tint(!paints || back.photo || !back.shades || mixed(s) || !none(s.backdropFilter) ? [] :
      [...back.shades, [colour(s.backgroundColor)]].map((x) => x.map(([r, g, b, a]) => [r, g, b, round(a * s.opacity)])));
    if (!/absolute|fixed/.test(s.position)) { // one as large as what holds it is laid over the rest of it, or under
      const { width, height } = boxOf(e);
      return paints && parseFloat(s.width) > 0.8 * width && parseFloat(s.height) > 0.8 * height ? [{ b: placed(boxOf(e)), p: 1, q: colours, ...wears }] : [];
    }
    if (s.position === "fixed") return [{ b: [0, 0, innerWidth, longOf(htmlOf(document))], p: paints, q: colours, ...wears }];
    const c = style(e).position === "static" ? placerOf(e) ?? htmlOf(document) : e, b = boxOf(c);
    const sum = (...names) => names.reduce((all, n) => all + (parseFloat(s[n]) || 0), 0), m = by;
    if (!(parseFloat(s.left) + parseFloat(s.top) > -Infinity) || !none(s.translate) || Math.abs(m.b) + Math.abs(m.c) > 0.01) return [{ b: placed(b), p: paints, q: colours, ...wears }]; // near enough
    const around = s.boxSizing === "border-box" ? [0, 0] : [sum("paddingLeft", "paddingRight", "borderLeftWidth", "borderRightWidth"), sum("paddingTop", "paddingBottom", "borderTopWidth", "borderBottomWidth")];
    return [{ p: paints, q: colours, ...wears, b: [b.left + window.scrollX + sideOf(c) + sum("left", "marginLeft") + m.e, b.top + window.scrollY + topOf(c) + sum("top", "marginTop") + m.f, sum("width") + around[0], sum("height") + around[1]].map(round) }];
  });

  // turn is how the styles of an svg, and of what it is in, turn and scale it
  const turn = (svg) => {
    let all = new DOMMatrix();
    for (let a = svg; a; a = up(a)) {
      const s = style(a), one = new DOMMatrix(none(s.rotate) ? "" : `rotate(${s.rotate})`);
      if (!none(s.scale)) one.multiplySelf(new DOMMatrix(`scale(${s.scale.split(" ").join(",")})`));
      if (!none(s.transform)) one.multiplySelf(new DOMMatrix(s.transform));
      all = one.multiply(all);
    }
    // WebKit leaves it out of the matrix of what is drawn
    const is = svg.getScreenCTM(), straight = (m) => Math.abs(m.b) + Math.abs(m.c) < 1e-6 && m.a > 0 && m.d > 0;
    return !is || straight(all) || !straight(is) ? new DOMMatrix() : all;
  };
  // laid is the matrix of a shape as it is seen: turned as told, as large as
  // its box, and there; nothing when its box is not of its shape
  const laid = (p, is, turned) => {
    const m = turned.multiply(new DOMMatrix([is.a, is.b, is.c, is.d, 0, 0])), { x, y, width, height } = p.getBBox(), b = boxOf(p);
    const w = Math.abs(m.a) * width + Math.abs(m.c) * height, h = Math.abs(m.b) * width + Math.abs(m.d) * height, by = w > h ? b.width / w : b.height / h;
    if (!(by > 0 && by < Infinity) || Math.abs(w * by - b.width) + Math.abs(h * by - b.height) > 1) return null;
    const all = new DOMMatrix().scale(by).multiply(m), at = new DOMPoint(x + width / 2, y + height / 2).matrixTransform(all);
    return new DOMMatrix([all.a, all.b, all.c, all.d, (b.left + b.right) / 2 - at.x, (b.top + b.bottom) / 2 - at.y]);
  };

  // a shape with no ink is there to be clicked, or to keep room
  const laysInk = (paint, opacity) => paint !== "none" && colour(paint)[3] * opacity > 0;

  // weight is where the drawing of an icon is, and where its weight is, by
  // asking its shapes: no pixel is read. Nothing when it has none.
  const weight = (svg, until) => {
    const b = boxOf(svg), n = 32, q = new DOMPoint(); // one, moved: to make them takes longer than to ask
    const turned = turn(svg);
    let lost = false;
    const shapes = [...svg.querySelectorAll("path,circle,rect,line,polygon,polyline,ellipse")].slice(0, 20).flatMap((p) => {
      const s = style(p), is = p.getScreenCTM(), fill = laysInk(s.fill, s.fillOpacity), stroke = laysInk(s.stroke, s.strokeOpacity);
      if (!is || Math.abs(is.a * is.d - is.b * is.c) < 1e-9 || !(fill || stroke) || !shows(p) || closest(p, "defs,clipPath,mask,symbol")) return [];
      if (((attribute(p, "d") ?? "") + (attribute(p, "points") ?? "")).length > 5000) return void (lost = true); // it takes too long to ask of
      const dash = stroke && !none(s.strokeDasharray) ? s.strokeDasharray.split(",").reduce((all, x) => all + parseFloat(x), 0) : 0;
      const seen = laid(p, is, turned);
      lost ||= !seen || (dash > 0 && p.getTotalLength() / dash > 500); // dashes without end take as long
      const to = seen?.inverse();
      return to ? [{ p, to: [to.a, to.b, to.c, to.d, to.e, to.f], fill, stroke }] : [];
    });
    if (lost) return null;
    let l = Infinity, t = Infinity, r = -Infinity, d = -Infinity, x = 0, y = 0, all = 0;
    for (let i = 0; i < n * n; i++) {
      if (i % n === 0 && now() > until) return null;
      const h = b.left + ((i % n) + 0.5) * b.width / n, v = b.top + (Math.floor(i / n) + 0.5) * b.height / n;
      if (!shapes.some(({ p, to, fill, stroke }) => {
        q.x = to[0] * h + to[2] * v + to[4];
        q.y = to[1] * h + to[3] * v + to[5];
        return (fill && p.isPointInFill(q)) || (stroke && p.isPointInStroke(q));
      })) continue;
      l = Math.min(l, h); r = Math.max(r, h); t = Math.min(t, v); d = Math.max(d, v);
      x += h; y += v; all++;
    }
    const over = [window.scrollX, window.scrollY];
    return all ? { d: [l + over[0], t + over[1], r - l, d - t].map(round), m: [round(x / all + over[0]), round(y / all + over[1])] } : null;
  };

  // behind are the pictures put behind by a style, by their address: only
  // ready waits for them
  const behind = new Map(), nameOf = (src) => src.replace(/^data:.*/s, "").split(/[?#]/)[0].split("/").pop();
  const vector = (src) => /\.svgz?([?#]|$)|^data:image\/svg/i.test(src);

  // area is where the n-th thing behind e is laid: that of the body is on all
  // the page, and one that is fixed on the window
  const area = (e, s, n) => {
    if (/fixed/.test(s.backgroundAttachment)) return [window.scrollX, window.scrollY, innerWidth, innerHeight];
    const root = htmlOf(document), all = e === bodyOf(document) && style(root).backgroundImage === "none" && !colour(style(root).backgroundColor)[3];
    const on = all ? root : e, c = all ? style(root) : s, b = boxOf(on), from = nth(s.backgroundOrigin, n);
    const [t, r, d, l] = ["Top", "Right", "Bottom", "Left"].map((x) => (from === "border-box" ? 0 : parseFloat(c[`border${x}Width`])) + (from === "content-box" ? parseFloat(c[`padding${x}`]) : 0));
    return [b.left + window.scrollX + l, b.top + window.scrollY + t, b.width - l - r, b.height - t - d];
  };

  // sized is how large a picture is laid in a place, NaN when it is not told
  const sized = (fit, [, , bw, bh], nw, nh) => {
    if (/cover|contain/.test(fit)) { const by = Math[fit === "cover" ? "max" : "min"](bw / nw, bh / nh); return [nw * by, nh * by]; }
    const [w, h] = `${fit} auto`.split(" ").map((x, i) => (x === "auto" ? 0 : /^[\d.]+(px|%)$/.test(x) ? (x.endsWith("%") ? ([bw, bh][i] * parseFloat(x)) / 100 : parseFloat(x)) : NaN));
    return w || h ? [w || (h * nw) / nh, h || (w * nh) / nw] : w + h === 0 ? [nw, nh] : [NaN, NaN];
  };

  // tones are the darker and the lighter colour of what a picture shows at a
  // place of the page, leaving out the quarter past each; nothing when it
  // cannot be read
  const tones = (e, [x, y, w, h]) => {
    const s = style(e), img = tagOf(e) === "IMG", from = img ? e : behind.get(shades(s).photo);
    if (!from?.naturalWidth || (!img && /fixed|local/.test(s.backgroundAttachment))) return;
    const { naturalWidth: nw, naturalHeight: nh } = from, n1 = shades(s).at, all = img ? placed(boxOf(e)) : area(e, s, n1), n = 8;
    if (!img && vector(from.src) && /auto/.test(nth(s.backgroundSize, n1))) return; // it may have no size of its own
    const [tw, th] = img ? sized(s.objectFit === "fill" ? "100% 100%" : s.objectFit, all, nw, nh) : sized(nth(s.backgroundSize, n1), all, nw, nh);
    const at = (img ? s.objectPosition : nth(s.backgroundPosition, n1)).split(" "), again = img ? "no-repeat" : nth(s.backgroundRepeat, n1);
    if (!(tw > 0 && th > 0) || at.length !== 2 || /round|space/.test(again)) return;
    const off = (p, free) => (p.endsWith("%") ? (free * parseFloat(p)) / 100 : parseFloat(p));
    // those of it that are under the text, of a length laid again or not
    const laid = (from, size, start, long, more) => {
      const first = more ? Math.floor((from - start) / size) : 0, last = more ? Math.ceil((from + long - start) / size) : 1;
      return { first, last, at: (i) => ((start + i * size - from) * n) / long, long: (size * n) / long + (more ? 1 : 0) }; // with no seam
    };
    const across = laid(x, tw, all[0] + off(at[0], all[2] - tw), w, /^repeat( |$)|repeat-x/.test(again)), down = laid(y, th, all[1] + off(at[1], all[3] - th), h, /(^| )repeat$|repeat-y/.test(again));
    try {
      const c = context.call(Object.assign(document.createElement("canvas"), { width: n, height: n }), "2d", { willReadFrequently: true });
      if (!img && colour(s.backgroundColor)[3] > 0.99) { c.fillStyle = s.backgroundColor; c.fillRect(0, 0, n, n); }
      if ((across.last - across.first) * (down.last - down.first) > 400) c.drawImage(from, 0, 0, n, n); // so small, it is all of it everywhere
      else for (let i = across.first; i < across.last; i++) for (let k = down.first; k < down.last; k++) c.drawImage(from, across.at(i), down.at(k), across.long, down.long);
      const { data } = c.getImageData(0, 0, n, n), dots = [];
      for (let i = 0; i < data.length; i += 4) dots.push([data[i], data[i + 1], data[i + 2], round(data[i + 3] / 255)]);
      if (dots.some((p) => p[3] < 0.99)) return;
      dots.sort((a, b) => a[0] * 0.3 + a[1] * 0.6 + a[2] * 0.1 - (b[0] * 0.3 + b[1] * 0.6 + b[2] * 0.1));
      return [dots[(n * n) / 4], dots[(n * n * 3) / 4]];
    } catch { /* of another site: not to be read */ }
  };

  // placeOf is the slot of a component where a text written in it is shown
  const placeOf = (n) => {
    let slot = slotOf(n);
    while (slot && nextOf(slot)) slot = nextOf(slot);
    return slot;
  };
  const seen = new WeakSet();
  const measure = ({ roots = [document], errors = [] } = {}) => {
    const was = [window.scrollX, window.scrollY], page = htmlOf(document), body = bodyOf(document);
    let until = now() + most.ms, drawings = 0; // once to look, once to ask what is where
    scroll({ left: 0, top: 0, behavior: "instant" });
    const known = [], ids = new Map(), rows = new Map(), els = [], texts = [], wrote = [], pictures = [], icons = [], drawn = [], range = new Range();
    dropped = 0;
    const said = { dark: /dark/.test(style(page).colorScheme), w: innerWidth, h: innerHeight, wide: round(fullOf(page)), left: 0, unseen: 0, all: 0, hidden: 0, veil: -1 };
    const id = (e) => { for (; e; e = up(e)) if (ids.has(e)) return ids.get(e); return -1; };

    // hides is the nearest that keeps e from being heard, in what holds it or
    // the component it is in
    const hides = (e) => { for (; e; e = hostOf(e)) { const x = closest(e, "[aria-hidden=true]"); if (x) return x; } };
    // named says whether all that is written in e is in pieces nobody hears, and
    // is its name: a text cut to be moved, there to be read. A word alone may be
    // an icon, drawn by the letters of its name
    const plain = (x) => x.replace(/\s+/g, ""), names = new Map(), quiets = new Map();
    let walked = 0;
    const named = (e) => {
      const label = attribute(e, "aria-label");
      if (label.length > 5000) return false;
      const name = plain(label), left = [e];
      let words = "", pieces = 0;
      for (let n; (n = left.pop()); ) {
        if (n.nodeType === 1 && !matches(n, "style,script")) {
          const on = nodesOf(n);
          if (matches(n, field) || shadowOf(n)) return false; // more than words
          if ((walked += on.length) > 20000) { said.unseen++; return false; } // of all the page
          for (let i = on.length - 1; i >= 0; i--) left.push(on[i]);
        } else if (n.nodeType === 3 && n.data.trim()) {
          words += plain(n.data);
          pieces++;
          if (words.length > name.length || !closest(parentOf(n), "[aria-hidden=true]")) return false;
        }
      }
      return name !== "" && words === name && (pieces > 1 || /\s/.test(label.trim()) || !(matches(e, `${control},[role=img]`) || /^([a-z0-9_-]+|\P{L}+)$/u.test(words)));
    };
    const aloud = (e) => {
      const holds = parentOf(e) && closest(parentOf(e), "[aria-label]");
      if (holds && !names.has(holds)) names.set(holds, named(holds));
      return !!holds && names.get(holds);
    };
    // quiet is for what nobody hears, and is not there to be read
    const quiet = (e) => {
      const all = [];
      let is = false;
      for (let x = hides(e); x; x = hides(up(x))) {
        if (quiets.has(x)) { is = quiets.get(x); break; }
        all.push(x);
      }
      for (const x of all.reverse()) quiets.set(x, is ||= !aloud(x));
      return is;
    };
    const book = styles(roots), motions = new Map();
    // answers are what the styles say of e when it is pointed at
    const answers = (e) => book.answers.get(e) ?? [];
    // turned says whether, when e or what it is in is pointed at, a style has
    // some names, or changes what others may be written by
    const turned = (e, is) => {
      if (answers(e).some(is)) return true;
      for (let i = 0; e && i < most.deep; e = up(e), i++) if (answers(e).some((x) => [...x.names].some((n) => /^--(?!tw-)|^all$/.test(n)))) return true;
      return false;
    };
    // changes says whether a transition on some names is one on a property
    const changes = (of, name) => of === "all" || of === name || name.startsWith(of + "-") || (/^border-(color|width)$/.test(of) && name.startsWith("border-") && name.endsWith(of.slice(6))) || (of === "inset" && /^(top|right|bottom|left)$/.test(name));
    // eased is how e changes when it is pointed at: what is said for then goes
    // over what is said for always, that is of when one leaves it
    const eased = (e, s) => {
      const by = { transitionProperty: s.transitionProperty, transitionDuration: s.transitionDuration, transitionDelay: s.transitionDelay, transitionTimingFunction: s.transitionTimingFunction };
      for (const { s: said, over } of answers(e)) if (over) for (const k of keys(by)) by[k] = said[k] || by[k];
      return by;
    };
    // untold is for a way to change that is written elsewhere, or is only that
    // of when one leaves
    const untold = (e) => answers(e).some(({ s, off }) => (off ? /transition/ : /transition[\w-]*:[^;]*var\(/).test(s.cssText));
    const eases = (e, s, used) => {
      if (s.transitionProperty === "all" && !/[1-9]/.test(s.transitionDuration) && !answers(e).length) return;
      const by = used ? eased(e, s) : s, curved = listed(by.transitionTimingFunction);
      const all = listed(by.transitionProperty).slice(0, 8).map((p, i) => ({ p: short(p, 40), d: round(lasts(nth(by.transitionDuration, i))), w: lasts(nth(by.transitionDelay, i)), e: curve(curved[i % curved.length]) })).filter((x) => x.p !== "none" && x.d > 0);
      if (!all.length) return;
      const names = !used || untold(e) ? [] : [...new Set(answers(e).flatMap((x) => [...x.names]))].filter((n) => !/^(transition|animation|--)/.test(n));
      return all.map(({ w, ...x }) => ({ ...x, d: round(Math.max(0, x.d + w)), a: names.filter((n) => changes(x.p, n)).slice(0, 12) }));
    };
    // far is how far some frames go, in a box so large
    const far = (at, { width, height }) => {
      const units = { px: 1, rem: 16, em: 16, vw: innerWidth / 100, vh: innerHeight / 100 };
      const px = (v, long) => [...v.matchAll(/([+-]?)\s*([\d.]+)(px|rem|em|vw|vh|%)/g)].reduce((all, [, sign, n, unit]) => all + (sign === "-" ? -1 : 1) * n * (units[unit] ?? long / 100), 0);
      const all = at.map((frame) => frame.reduce(([x, y], [a, b = "0"]) => [x + px(a, width), y + px(b, height)], [0, 0]));
      if (all.length < 2) all.push([0, 0]); // it goes from, or to, where it is
      return Math.max(...[0, 1].map((i) => Math.max(...all.map((x) => x[i])) - Math.min(...all.map((x) => x[i]))));
    };
    // waits says whether what e does stops when it is pointed at, or what it is in
    const waits = (e) => turned(e, ({ s, names }) => /paused|var\(/.test(s.animationPlayState) || s.animationName === "none" || (names.has("animation-play-state") && !s.animationPlayState)) || !!closest(e, "[onmouseenter],[onmouseover],[onpointerenter]");
    const plays = (e, s) => {
      if (tagOf(e) === "MARQUEE") return [{ p: [], d: 1000, n: 0, g: round(wideOf(e)), z: waits(e) || undefined }]; // the old tag of what goes by
      if (none(s.animationName)) return;
      const curved = listed(s.animationTimingFunction), all = listed(s.animationName).slice(0, 8).flatMap((name, i) => {
        const of = book.frames.get(name.replace(/^"|"$/g, "")), long = nth(s.animationDuration, i), times = nth(s.animationIterationCount, i);
        const by = s.animationTimeline && !/^(auto|none)$/.test(nth(s.animationTimeline, i)), d = by ? 0 : round(lasts(long));
        if (!of || !(by || d > 0) || times === "0" || nth(s.animationPlayState, i) === "paused") return [];
        return [{ p: of.names.slice(0, 12), d, n: times === "infinite" ? 0 : round(parseFloat(times)), e: curve(curved[i % curved.length]), g: round(far(of.at, boxOf(e))), c: of.comes, z: (times === "infinite" && waits(e)) || undefined }];
      });
      return all.length ? all : undefined;
    };
    // motion is the place of how e moves in the list of such ways, from 1
    const motion = (e, s, used) => {
      const row = { t: eases(e, s, used), a: plays(e, s) }, key = stringify(row);
      if (!row.t && !row.a) return;
      if (!motions.has(key)) motions.set(key, [motions.size + 1, row]);
      return motions.get(key)[0];
    };
    // reached says whether a key and a finger find a control that is not seen;
    // one seen as the page was scrolled was only waiting
    const reached = (e, s) => !shows(e) && s.visibility === "visible" && s.pointerEvents !== "none" && e.tabIndex >= 0 && !closest(e, "[inert]") && !seen.has(e);
    // square says whether a box was to be as wide as it is tall
    const square = (e, s) => {
      if (/^(auto )?1( \/ 1)?$/.test(s.aspectRatio)) return true;
      const [w, h] = typed ? ["width", "height"].map((n) => typed(e).get(n)?.toString()) : [];
      return /px$/.test(w) && w === h;
    };
    // telling is for what says how things are by its colour
    const telling = "[role=alert],[role=status],[role=progressbar],[role=meter],[role=img],progress,meter,output,[role=radio],[role=option],[aria-busy=true],[aria-live]:not([aria-live=off]),[aria-invalid=true],:has(> [aria-invalid=true]),[aria-selected=true],[aria-current]:not([aria-current=false])";
    // drawing is of what a large one is made: how many simple shapes, how many
    // in all, of how many colours, with how many words or things to use, and
    // how many of the kind there is most of. A straight line is of a chart
    const drawing = (e) => {
      const all = [...insideOf(e, "rect,circle,ellipse,line,polygon,polyline,path")].slice(0, 400).filter((x) => !closest(x, "defs,clipPath,mask,symbol,pattern"));
      const inks = new Set(all.flatMap((x) => { const s = style(x); return [s.fill, s.stroke].filter((c) => !none(c)); }));
      const kinds = new Map(), simple = all.map((x) => tagOf(x).toLowerCase()).filter((x) => !/^(path|line)$/.test(x));
      for (const x of simple) kinds.set(x, (kinds.get(x) ?? 0) + 1);
      return [simple.length, all.length, inks.size, insideOf(e, "text,a,[tabindex],* > title").length, Math.max(0, ...kinds.values())];
    };
    // outline is the points a box is cut along, when many, in hundredths of it;
    // of so many boxes, as they are long
    let cut = 0;
    const outline = ({ clipPath }, { width, height }) => {
      const all = /^polygon\((.*)\)$/s.test(clipPath) ? listed(clipPath.slice(8, -1)).filter((x) => /\d/.test(x)) : [];
      if (all.length < 8 || all.length > 60 || ++cut > 200) return;
      const of = (x, long) => round((x.match(/-?[\d.]+(%|px)/g) ?? []).reduce((sum, n) => sum + parseFloat(n) * (/%$/.test(n) ? 1 : 100 / (long || 1)), 0));
      return all.map((x) => { const [a, b] = x.replace(/- /g, "-").match(/calc\([^()]*\)|[^\s]+/g) ?? []; return [of(a ?? "", width), of(b ?? "", height)]; });
    };
    const spoken = new WeakMap(); // asked once: a parent may have thousands
    const speaks = (e) => { if (!spoken.has(e)) spoken.set(e, own(e).length > 0); return spoken.get(e); };
    const look = (e, s) => {
      const row = looks(s), key = stringify(row);
      if (!rows.has(key)) rows.set(key, [rows.size, row]);
      const used = matches(e, control) && !(/^(checkbox|radio|file)$/.test(e.type) && e.labels?.length), parent = up(e);
      const at = attribute(e, "data-wd-at"), b = boxOf(e), extra = extras(e);
      ids.set(e, els.length);
      known.push(e);
      els.push({
        t: tagOf(e).toLowerCase(), p: parent ? id(parent) : -1, r: /^\d{1,9}$/.test(at) ? +at : -1, b: placed(b), s: rows.get(key)[0],
        g: extra.length ? extra : undefined,
        o: (tagOf(e) === "IMG" && (!e.alt || s.pointerEvents === "none" || matches(e, "[aria-hidden=true]"))) || undefined, // an ornament
        k: used || undefined, // used by a click
        y: matches(e, "[popover]") ? undefined : matches(e, "[role=menu],[role=listbox],[role=tooltip]") ? 1 : matches(e, "[role=dialog],[role=alertdialog],dialog") && !matches(e, ":modal") ? 2 : undefined, // what opens over the page
        i: (used && s.display === "inline" && !!parent && speaks(parent)) || undefined, // in a sentence
        f: (matches(e, field) && attribute(e, "tabindex") !== "-1" && shows(e) && !quiet(e)) || undefined, // written in
        n: (used && matches(e, ":has(br)")) || undefined, // on more lines as written
        m: motion(e, s, used),
        h: (used && reached(e, s)) || undefined,
        v: (s.opacity < 0.05 && turned(e, ({ names }) => names.has("opacity") || names.has("animation-name"))) || undefined,
        c: (row.ov && square(e, s)) || undefined,
        l: matches(e, telling) || undefined,
        u: outline(s, b),
        d: tagOf(e) === "svg" && Math.min(b.width, b.height) >= 200 ? drawing(e) : undefined,
        z: moves(e).length && e instanceof HTMLElement ? [breadth(e), depth(e)] : undefined, // as large as it is laid, however it is drawn now
        x: matches(e, ":disabled,:disabled *,[aria-disabled=true]") || undefined,
        a: moves(e).length > 0 || tagOf(e) === "MARQUEE" || undefined,
        w: used || tagOf(e) === "IMG" ? short(attribute(e, "aria-label") || e.alt || (matches(e, "input[type=submit],input[type=button],input[type=reset]") && e.value) || (e instanceof HTMLElement ? says(e) : e.textContent) || attribute(e, "title") || nameOf(attribute(e, "src") ?? ""), 40) : undefined,
      });
    };
    // script is 1 for letters that are to be joined, 2 for those of words with
    // no space between
    const script = (words) => {
      const letters = words.replace(/\P{L}/gu, ""), most = (what) => 2 * many(letters, what) > letters.length;
      return most(unspaced) ? 2 : most(joined) ? 1 : undefined;
    };
    // stretched is whether the spaces of a text make its lines as wide as their
    // box, and how many of its lines end before: where a block comes, or as
    // they were written to. It is nothing when words may be cut
    const stretched = (e, words, s) => {
      const hyphens = s.hyphens ?? s.webkitHyphens;
      if (s.textAlign !== "justify" || hyphens === "auto" || (hyphens !== "none" && words.includes("\u00ad"))) return;
      if (s.wordBreak === "break-all" || (s.wordBreak !== "keep-all" && /\p{sc=Hangul}/u.test(words))) return;
      let holds = e;
      for (let i = 0; i < 6 && up(holds) && /^(inline|contents)/.test(style(holds).display); i++) holds = up(holds);
      return ends(holds);
    };
    const endings = new Map(); // asked once: many may be in the same
    const ends = (holds) => {
      if (endings.has(holds)) return endings.get(holds);
      let all = 0, open = false, left = 5000;
      const end = () => { if (open) all++; open = false; };
      const walk = (e, deep) => {
        const kept = /^(pre|break)/.test(style(e).whiteSpace);
        for (const n of nodesOf(e)) {
          if (left-- < 0) return;
          if (n.nodeType === 3) {
            if (!n.data.trim()) continue;
            if (kept) all += many(n.data.trim(), /\n/g);
            open = true;
          } else if (n.nodeType === 1) {
            const { display } = style(n);
            if (tagOf(n) === "BR") end();
            else if (/^(inline|contents)/.test(display) && deep < 40) walk(n, deep + 1);
            else if (display !== "none") end();
          }
        }
      };
      walk(holds, 0);
      end();
      const told = left < 0 || !all ? undefined : all; // of too many to look at, nothing
      endings.set(holds, told);
      return told;
    };
    // tall says whether most of a text is capitals and figures, that are as tall:
    // they are read one by one, and take some room
    const tall = (words) => 2 * many(words, /[\p{Lu}\p{Nd}]/gu) > many(words, /[\p{L}\p{Nd}]/gu) || undefined;
    const write = (e, words, boxes, more) => {
      if (texts.length >= most.texts) return void said.unseen++;
      wrote.push(words);
      texts.push({ e: ids.get(e), w: short(words, 40), n: count(words), c: script(words), l: /[\p{L}\p{N}]/u.test(words), b: boxes.slice(0, most.boxes), u: [], ...more });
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
    const unspaced = /[\p{sc=Han}\p{sc=Hiragana}\p{sc=Katakana}\p{sc=Thai}\p{sc=Lao}\p{sc=Khmer}\p{sc=Myanmar}\p{sc=Tibetan}]/gu;
    const joined = /[\p{sc=Arabic}\p{sc=Syriac}\p{sc=Mongolian}\p{sc=Nko}]/gu;
    const squares = /[\p{sc=Han}\p{sc=Hiragana}\p{sc=Katakana}\p{sc=Hangul}]/gu;
    // set is how a text of more lines is set: how many they are, how many
    // letters the longest holds, and whether they are as wide as tall; not of
    // one whose lines end where they were written to
    const set = (e, words, boxes, s) => {
      const all = [], letters = count(words);
      for (const [x, y, w, h] of boxes) {
        const last = all[all.length - 1];
        if (last && Math.abs(last.y - y - h / 2) < h / 2) { last.l = Math.min(last.l, x); last.r = Math.max(last.r, x + w); }
        else all.push({ y: y + h / 2, l: x, r: x + w });
      }
      if (all.length < 2 || /^(pre|nowrap)$/.test(s.whiteSpace) || closest(e, "pre,code,samp,kbd")) return {};
      const letter = boxes.reduce((sum, b) => sum + b[2], 0) / (letters - Math.min(all.length - 1, many(words, / /g))); // a space at an end takes no room
      // those are as wide as the font, whatever a computer without it draws
      const square = many(words, squares) * 2 > letters, font = parseFloat(s.fontSize) * (larger(e) ?? 1);
      const longest = Math.round(all.reduce((most, x) => Math.max(most, x.r - x.l), 0) / (square ? Math.max(letter, font) : letter));
      return { r: all.length, m: Math.min(longest, letters), s: square || undefined };
    };
    // capitals are how many a text has, when no letter of it is small
    const capitals = (words, s) => (s.textTransform === "uppercase" ? many(words, /[\p{Lu}\p{Ll}]/gu) : /\p{Ll}/u.test(words) ? 0 : many(words, /\p{Lu}/gu)) || undefined;
    // grown is how many times as large as written what is in e is seen, by
    // its shorter side: how it is turned is no matter
    const grown = new Map();
    const grow = (e, s) => {
      const still = s.display === "inline"; // it is not moved, nor made larger
      const { a, b, c, d } = new DOMMatrix(still || none(s.transform) ? "" : s.transform), [x, y = x] = still || none(s.scale) ? [1] : s.scale.split(" ").map(Number);
      const by = Math.min(Math.hypot(a, b) * Math.abs(x), Math.hypot(c, d) * Math.abs(y)) * (Number(s.zoom) || 1);
      grown.set(ids.get(e), by * (grown.get(id(up(e))) ?? 1));
    };
    const larger = (e) => { const by = round(grown.get(ids.get(e))); return by > 1.05 ? by : undefined; };
    // line is what holds a word and those next to it, and what it is in there,
    // when that is only there to hold it: not used, not set apart, with nothing
    // of its own seen
    const line = (e) => {
      for (const within = new Set(); within.size < 6; e = up(e)) {
        if (!e) return;
        const s = style(e), wide = ["marginLeft", "marginRight", "paddingLeft", "paddingRight"].some((x) => parseFloat(s[x]) > 0.4 * parseFloat(s.fontSize));
        if (!/^(inline|inline-block|contents)$/.test(s.display)) return within.size && !speaks(e) ? { holds: e, within } : undefined;
        if (wide || tagOf(e) === "LI" || matches(e, control) || colour(s.backgroundColor)[3] > 0.1 || !bare(s.backgroundImage) || !none(s.boxShadow) || edge(s, "Left") || edge(s, "Bottom")) return;
        within.add(ids.get(e));
      }
    };
    // runs are texts of which each is a part of one: a word, or some letters,
    // in an element of its own, right after the last, and as large
    const runs = [];
    // after is for what comes right after another, with nothing between
    const after = (last, el, within) => { for (let i = last + 1; i < el; i++) if (!within.has(i)) return false; return el > last; };
    // tie gives the last part a letter that has no room of its own: a font may
    // draw it with the one before, as f and i, though each is in an element.
    // Of what else has no room, nothing is seen
    const tied = /f[bfhijklt]$|\u0644[\u0622\u0623\u0625\u0627]$/u;
    const tie = (e, word, [x, y, w, h]) => {
      const run = runs[runs.length - 1], last = run?.parts[run.parts.length - 1], at = last && h > 1 && w <= 1 && word.length === 1 && tied.test(last.word + word) ? line(e) : undefined;
      if (!at || run.holds !== at.holds || !after(last.el, ids.get(e), at.within)) return;
      const [lx, ly, lw, lh] = last.boxes[last.boxes.length - 1];
      if (Math.abs(ly - y) < lh / 2 && Math.min(Math.abs(x - lx - lw), Math.abs(x - lx)) < 1) { last.word += word; last.el = ids.get(e); }
    };
    const part = (e, word, boxes, raw) => {
      const at = /\s/.test(word) || boxes.length > 3 ? undefined : line(e); // at a hyphen it goes on below
      if (!at) return;
      const now = { t: texts[texts.length - 1], word, boxes, el: ids.get(e), font: parseFloat(style(e).fontSize), ends: /\u00a0$/.test(raw) };
      const run = runs[runs.length - 1], last = run?.parts[run.parts.length - 1];
      let next = last && run.holds === at.holds && last.font === now.font && after(last.el, now.el, at.within);
      if (next) {
        const [x, y, w, h] = boxes[0], [lx, ly, lw] = last.boxes[last.boxes.length - 1], apart = Math.max(x - lx - lw, lx - x - w), same = Math.abs(ly - y) < h / 2;
        next = !same || apart < now.font;
        now.glued = same && apart < now.font / 10 && !last.ends && !/^\u00a0/.test(raw);
      }
      if (next) run.parts.push(now);
      else runs.push({ holds: at.holds, parts: [now] });
    };
    // filled is how many letters each line of some words has; one that goes on
    // below has as many in each line as it takes room
    const filled = (parts) => {
      const lines = [];
      let at = -Infinity;
      for (const { word, boxes, glued } of parts) {
        const wide = boxes.reduce((sum, b) => sum + b[2], 0);
        boxes.forEach(([, y, w, h], i) => {
          const next = Math.abs(y - at) >= h / 2, n = (count(word) * w) / wide;
          if (next) lines.push(n);
          else lines[lines.length - 1] += n + (glued || i ? 0 : 1);
          at = y;
        });
      }
      return lines.map(Math.round);
    };
    // join tells of the first of them how all are set, and of no other. A list
    // of words has one on a line, or few lines
    const join = ({ holds, parts }) => {
      if (parts.length < 6) return;
      const words = parts.map((x) => (x.glued ? "" : " ") + x.word).join("").trim(), all = set(holds, words, parts.flatMap((x) => x.boxes), style(holds));
      if (!(all.r > 2) || parts.length < 2 * all.r) return;
      const small = parts.some((x) => !x.t.k && /[\p{Lu}\p{Ll}]/u.test(x.word)), k = small ? undefined : parts.reduce((sum, x) => sum + (x.t.k ?? 0), 0);
      all.m = Math.max(...filled(parts));
      for (const { t } of parts) { delete t.r; delete t.k; }
      Object.assign(parts[0].t, all, { k, v: tall(words), c: script(words), g: id(holds), a: count(words) });
    };
    // plainly is whether a box is only there to hold a line: nothing of its own
    // is seen, and it is not an item, a cell, or code
    const plains = new Map();
    const plainly = (e) => {
      if (!plains.has(e)) {
        const s = style(e);
        plains.set(e, /^(DIV|SPAN)$/.test(tagOf(e)) && /^(block|flow-root)$/.test(s.display) && !attribute(e, "role") && !/^pre/.test(s.whiteSpace) && !/mono|courier|consolas|menlo/i.test(s.fontFamily) &&
          !(parseFloat(s.paddingTop) || parseFloat(s.paddingBottom) || edge(s, "Top") || edge(s, "Bottom") || edge(s, "Left")) && colour(s.backgroundColor)[3] < 0.1 && bare(s.backgroundImage) && none(s.boxShadow));
      }
      return plains.get(e);
    };
    // rowed is the box a text is in a line of, with all that only holds it, and
    // whether the text is used by a click
    const rowed = (e) => {
      let i = 0, used = false;
      for (; e && i < 6 && /^(inline|inline-block|contents)$/.test(style(e).display); i++) { used ||= matches(e, control); e = up(e); }
      if (!e || i === 6 || !plainly(e) || closest(e, "pre,code,samp,kbd")) return;
      for (let on = parentOf(e); on && i < 6 && childrenOf(on).length === 1 && !speaks(on) && plainly(on); on = parentOf(e), i++) e = on;
      return { box: e, used };
    };
    // lined are the texts by the box of their line, one after the other
    const lined = () => {
      const all = [];
      for (const [i, t] of texts.entries()) {
        if (now() > until) { said.unseen++; return []; }
        const at = t.f || t.r ? undefined : rowed(known[t.e]);
        if (!at) all.push({});
        else {
          let row = all[all.length - 1];
          if (row?.box !== at.box) all.push(row = { box: at.box, used: true, cut: true, parts: [], font: parseFloat(style(at.box).fontSize) });
          row.used &&= at.used;
          row.cut &&= !!hides(known[t.e]); // read all the same
          for (const b of t.b) row.parts.push({ t, b, words: wrote[i] });
        }
      }
      return all.map(row);
    };
    // row is a line of some texts, when it is one: on the same line, with no
    // more than a space between, and all of it in its box
    const row = ({ box, used, cut, parts, font }) => {
      if (!box || used) return {};
      const by = [...parts].sort((a, b) => a.b[0] - b.b[0]), [first] = parts, held = boxOf(box), all = [...new Set(parts.map((x) => x.t))];
      let end = by[0].b[0], gaps = 0;
      for (const { b: [x, y, w, h] } of by) {
        if (Math.abs(y + h / 2 - first.b[1] - first.b[3] / 2) > h / 2 || x - end > font) return {};
        if (x - end > font / 10) gaps++;
        end = Math.max(end, x + w);
      }
      const wide = end - by[0].b[0], words = [...new Set(parts.map((x) => x.words))].join(""), back = style(box).direction === "rtl";
      if (wide > held.width + 1) return {};
      return { box, cut, font, held, wide, t: first.t, n: all.reduce((sum, t) => sum + t.n, gaps), squares: many(words, squares), starts: by[back ? by.length - 1 : 0].words.trim(), ends: by[back ? 0 : by.length - 1].words.trim() };
    };
    const stops = (x) => /[.!?:;…。！？：；]["'»”’)]*$/u.test(x.ends);
    // goesOn is for a line that begins in the middle of a sentence, which only
    // letters that may be capitals tell; not for "fix: ", "a) " or an address
    const goesOn = (a, b) => !stops(a) && /^["'«“‘(]*\p{Ll}/u.test(b.starts) && !/^([\w-]+(\([^)]*\))?!?:|\w{1,3}[).])/.test(b.starts);
    // whole is for some lines that are one text: cut in pieces nobody hears, or
    // from a capital to a full stop, with most that go on from the last
    const whole = (lines) => lines.every((x) => x.cut) ||
      /^["'«“‘(]*\p{Lu}/u.test(lines[0].starts) && stops(lines[lines.length - 1]) && 2 * lines.filter((x, i) => i && goesOn(lines[i - 1], x)).length > lines.length - 1;
    const below = (a, b) => a.box && b.box && nextTo(a.box) === b.box && a.font === b.font && Math.abs(b.held.top - a.held.bottom) < 1;
    // stacked tells of the first of some lines, each in a box right under the
    // last, how many letters the longest has: they are a text cut where its
    // lines ended when they are whole, and all but the last are nearly as wide
    const stacked = () => {
      const all = lined();
      for (let i = 0, j; i < all.length; i = j) {
        for (j = i + 1; j < all.length && below(all[j - 1], all[j]); j++);
        const near = all.slice(i, j), wide = near.reduce((most, x) => Math.max(most, x.wide ?? 0), 0);
        for (let from = 0, to; from < near.length; from = to + 1) {
          for (to = from; to < near.length - 1 && near[to].wide > 0.75 * wide; to++); // a short one ends it
          const lines = near.slice(from, to + 1);
          if (lines.length < 3 || !whole(lines)) continue;
          const letters = lines.reduce((sum, x) => sum + x.n, 0), square = lines.reduce((sum, x) => sum + x.squares, 0) * 2 > letters;
          Object.assign(lines[0].t, { m: lines.reduce((most, x) => Math.max(most, x.n), 0), s: square || undefined, h: true });
        }
      }
    };
    const read = (e, s, words = own(e)) => {
      if (closest(e, "svg") || quiet(e)) return;
      if (matches(e, written)) {
        if (e.value.trim() && shows(e)) write(e, e.value, [placed(boxOf(e))], { f: true });
        return;
      }
      if (!words.length) return;
      const text = words.map((n) => n.data).join(" ").replace(/\s+/g, " ").trim(), n = count(text);
      said.all += n;
      if (!shows(e)) {
        const over = seen.has(e) ? null : veil(e);
        if (over) { said.hidden += n; if (said.veil < 0) said.veil = id(over); }
        return;
      }
      const all = words.flatMap((w) => { range.selectNodeContents(w); return [...range.getClientRects()]; }), boxes = all.filter((b) => b.width > 1 && b.height > 1).map(placed);
      if (!boxes.length && all.length) tie(e, text, placed(all[0]));
      if (!boxes.length || texts.length >= most.texts) return void (boxes.length && said.unseen++);
      write(e, text, boxes, { ...set(e, text, boxes, s), k: capitals(text, s), v: tall(text), j: stretched(e, words.map((n) => n.data).join(""), s), z: larger(e) });
      part(e, text, boxes, words.map((n) => n.data).join(""));
    };
    // pour reads the words written right in a component where they are shown:
    // what is around their slot gives them its colour, and is behind them
    const pour = (e) => {
      const places = new Map();
      for (const n of own(e)) {
        const holds = known[id(placeOf(n) ?? e)];
        if (!places.has(holds)) places.set(holds, []);
        places.get(holds).push(n);
      }
      for (const [holds, words] of places) read(holds, style(holds), words);
    };
    const components = [];
    // free says whether e is as tall as what is in it, as far as its styles
    // tell; when it is held taller, that is as good as a height
    const given = (e, name) => typed(e).get(name)?.toString();
    const free = (e) => given(e, "height") === "auto" && !/\d/.test(style(e).aspectRatio) && !/absolute|fixed/.test(style(e).position) && !(parseFloat(style(e).minHeight) >= boxOf(e).height - 1);
    // ruled is for a grid whose rows are as tall as they are written
    const ruled = (e) => {
      if (!/grid/.test(style(e).display)) return false;
      const rows = given(e, "grid-template-rows"), all = rows === "none" ? given(e, "grid-auto-rows") : rows;
      return /\dpx/.test(all) && !/auto|fr|content|%/.test(all);
    };
    // unsized is for a picture that takes no room until it is there: the place
    // of what holds its height, from 1, where what is under it is moved
    const unsized = (e, src) => {
      if (!typed || /^data:/.test(src) || (attribute(e, "width") > 0 && attribute(e, "height") > 0) || !free(e) || given(e, "max-height") !== "none") return;
      let last = e;
      for (let x = up(e); x; last = x, x = up(x)) {
        if (ruled(x)) return id(last) + 1;
        if (!free(x)) return id(x) + 1;
      }
      return id(last) + 1;
    };
    const picture = (e, s) => {
      if (!shows(e)) return;
      const inside = (a, b) => parseFloat(s["padding" + a]) + parseFloat(s["padding" + b]), src = e.currentSrc || e.src;
      const state = e.naturalWidth ? 0 : e.complete ? 1 : 2; // there, missing, on its way
      pictures.push({ e: ids.get(e), w: e.naturalWidth, h: e.naturalHeight, bw: round(wideOf(e) - inside("Left", "Right")), bh: round(tallOf(e) - inside("Top", "Bottom")), q: state, v: vector(src) || undefined, r: unsized(e, src) });
    };
    // one put behind by a style, when ready has met it
    // or of its ::before or ::after, whose room is known by its size
    const ground = (e, s, room) => {
      const { photo: src, at } = shades(s), img = behind.get(src), size = nth(s.backgroundSize, at), fit = size === "cover" ? "cover" : /^[\d.]+(px|%) [\d.]+(px|%)$/.test(size) ? "fill" : undefined;
      if (!img || !shows(e) || (room && !(s.opacity > 0.02 && s.visibility === "visible"))) return;
      const all = room ?? (s.display === "inline" ? [0, 0, 0, 0] : area(e, s, at)), [bw, bh] = (fit === "fill" ? sized(size, all, img.naturalWidth, img.naturalHeight) : all.slice(2)).map(round), still = fit === "cover" && /fixed/.test(s.backgroundAttachment); // on the window, and seen through e
      pictures.push({ e: ids.get(e), g: still ? "none" : fit ?? "none", n: short(nameOf(src), 40), w: img.naturalWidth, h: img.naturalHeight, bw, bh, q: img.naturalWidth ? 0 : img.complete ? 1 : 2, v: vector(src) || undefined });
    };

    // icon: a drawing alone in what holds it, a button or a painted box
    const icon = (e) => {
      if (!shows(e)) return;
      let host = e;
      for (let i = 0; i < 3; i++) {
        host = up(host);
        if (!host || own(host).length || childrenOf(host).length !== 1) return;
        const s = style(host);
        if (matches(host, control) || colour(s.backgroundColor)[3] > 0.1 || edge(s, "Left")) break;
        if (i === 2) return;
      }
      if (drawings++ >= most.icons || now() > until) return void said.unseen++;
      const at = weight(e, until);
      if (at) icons.push({ e: ids.get(e), h: id(host), ...at });
      else if (now() > until) said.unseen++;
    };

    // stack is what is at a point of the page, brought into the window, the
    // first in front. A component tells what is in it, and where it is among
    // what is not: each is opened, and laid between what it was between
    const stack = (x, y) => {
      let all = [...new Set(front(document, x, y))];
      const opened = new Set();
      for (let e; opened.size < most.deep && (e = all.find((i) => shadowOf(i) && !opened.has(i))); ) {
        opened.add(e);
        const root = shadowOf(e), rest = all.filter((i) => i !== e);
        let before = rest.length;
        for (const i of [...new Set(front(root, x, y))].reverse()) {
          const at = rest.indexOf(i);
          if (at >= 0) before = at;
          else if (i === e || rootOf(i) === root) rest.splice(before, 0, i);
        }
        all = rest;
      }
      return all;
    };
    let first = -1, last = -1;
    const at = (x, y) => {
      if (y < window.scrollY + 1 || y > window.scrollY + innerHeight - 1) scroll({ top: y - innerHeight / 2, behavior: "instant" });
      const all = [...new Set(stack(x - window.scrollX, y - window.scrollY).map(id))].filter((i) => i >= 0);
      // the ground of the body is that of the page, behind what is put behind
      return (last >= 0 && all.includes(last) ? [...all.filter((i) => i !== last && i !== first), last, ...all.filter((i) => i === first)] : all).slice(0, most.deep);
    };
    const beneath = (t) => {
      const [x, y, w, h] = t.b[0];
      t.u = (w < 40 ? [1 / 2] : [1 / 2, 1 / 8, 7 / 8]).map((p) => at(x + w * p, y + h / 2));
      // the first picture under it, and what it shows there
      const el = t.u[0].slice(Math.max(t.u[0].indexOf(t.e), 0)).find((i) => els[i].t === "img" || list[els[i].s].u);
      const found = el === undefined ? undefined : tones(known[el], t.b[0]);
      if (found) t.o = { e: el, q: found };
    };
    const under = () => {
      for (const t of [...texts].sort((a, b) => a.b[0][1] - b.b[0][1])) {
        if (now() > until) { said.unseen++; continue; }
        try { beneath(t); } catch { said.unseen++; }
      }
    };
    // pairs are the texts whose letters share a place: lines close together
    // touch, their letters do not
    const pairs = () => {
      const found = [], boxes = texts.flatMap((t, i) => t.b.map(([x, y, w, h]) => {
        const half = Math.min(h, els[t.e] ? rowOf(t.e).f * 0.7 : h) / 2;
        return { i, l: x, r: x + w, t: y + h / 2 - half, d: y + h / 2 + half };
      })).sort((a, b) => a.t - b.t);
      for (let i = 0; i < boxes.length; i++) {
        if (now() > until) { said.unseen++; break; }
        for (let j = i + 1; j < boxes.length && boxes[j].t < boxes[i].d; j++) {
          const a = boxes[i], b = boxes[j], w = Math.min(a.r, b.r) - Math.max(a.l, b.l), h = Math.min(a.d, b.d) - b.t;
          if (a.i === b.i || w < 4 || h < 4 || w * h < 0.2 * Math.min((a.r - a.l) * (a.d - a.t), (b.r - b.l) * (b.d - b.t))) continue;
          if (found.length >= most.pairs || now() > until) { said.unseen++; return found; }
          found.push({ a: a.i, b: b.i, u: at(Math.max(a.l, b.l) + w / 2, b.t + h / 2) });
        }
      }
      return found;
    };
    const list = [], rowOf = (e) => list[els[e].s];

    const reach = new CSSStyleSheet();
    const still = "*{transition-behavior:normal!important}"; // or what is asked for comes, and goes, after a while
    reach.replaceSync(`@layer{*{pointer-events:auto!important}${still}}`); // in a layer, over what the page finds important
    for (const root of roots) {
      for (const e of every(root)) {
        if (now() > until) { said.left++; continue; } // not even asked what it is
        if (nothing.test(tagOf(e)) || (closest(e, "svg") ?? e) !== e || !visible(e)) continue;
        if (els.length >= most.els) { said.left++; continue; }
        try {
          const s = style(e);
          look(e, s);
          grow(e, s);
          if (shadowOf(e)) components.push(e); // once what is in them is known
          else read(e, s);
          if (!bare(s.backgroundImage)) ground(e, s);
          if (behind.size && e instanceof HTMLElement) for (const x of ["::before", "::after"]) {
            const s = style(e, x);
            if (!none(s.content) && !bare(s.backgroundImage)) ground(e, s, [0, 0, parseFloat(s.width) || 0, parseFloat(s.height) || 0]);
          }
          if (tagOf(e) === "IMG") picture(e, s);
          if (tagOf(e) === "svg") drawn.push(e);
        } catch { said.left++; } // one the page made odd is not worth the others
      }
    }
    for (const e of components) try { if (now() < until) pour(e); else said.unseen++; } catch { said.unseen++; }
    for (const x of runs) join(x);
    // last, as they take the longest: on a slow computer they are what is left
    for (const e of drawn) try { icon(e); } catch { said.unseen++; }
    for (const [i, row] of rows.values()) list[i] = row;
    try { stacked(); } catch { said.unseen++; }
    const way = style(page).overflowX, rolls = way === "visible" && body ? style(body).overflowX : way;
    said.rtl = style(body ?? page).direction === "rtl";
    said.side = said.wide > innerWidth && !/hidden|clip/.test(rolls);
    first = id(page);
    last = body && style(page).backgroundImage === "none" && !colour(style(page).backgroundColor)[3] ? id(body) : -1;
    until = now() + most.ms;
    try {
      for (const root of roots) dress(root, [...sheets(root), reach]);
      under();
      said.pairs = pairs();
    } finally {
      reach.replaceSync(`@layer{${still}}`);
      boxOf(page); // all is as it was, before what holds it still goes
      for (const root of roots) dress(root, [...sheets(root)].filter((x) => x !== reach));
      scroll({ left: was[0], top: was[1], behavior: "instant" });
    }
    const [port] = [...inDocument(document, "meta[name=viewport i]")].slice(-1), where = port && attribute(port, "data-wd-at");
    said.port = port && { r: /^\d{1,9}$/.test(where) ? +where : -1, c: short(attribute(port, "content"), 200) };
    return stringify({ ...said, untold: dropped || undefined, calm: book.calm, sealed: book.sealed, vague: book.vague, motions: [...motions.values()].map((x) => x[1]), styles: list, tints: [...tints.values()].map((x) => x[1]), laid: [...gradients.values()].map((x) => x[1]), casts: [...shadows.values()].map((x) => x[1]), els, texts, pictures, icons, errors: errors.slice(0, 20).map((x) => short(x, 300)) });
  };
  // what shows only while it is passed by is not hidden
  measure.passing = (roots = [document]) => {
    const until = now() + most.ms;
    for (const root of roots) for (const e of every(root)) {
      if (now() > until) return;
      if (!seen.has(e) && matches(e, control) && shows(e)) seen.add(e);
      if (seen.has(e) || !own(e).length) continue;
      let at = shadowOf(e) ? placeOf(own(e)[0]) ?? e : e;
      while (at !== e && at && !visible(at)) at = up(at); // a slot has no box
      if (at && shows(at)) seen.add(at);
    }
  };
  // ready waits a moment for the pictures put behind by a style: a page tells
  // nothing of them, not even that they are missing
  measure.ready = async (roots = [document]) => {
    const all = [], until = now() + most.ms;
    const meet = (e, part) => {
      const s = style(e, part), src = (part && none(s.content)) || bare(s.backgroundImage) ? null : shades(s).photo;
      if (!src || behind.has(src) || behind.size >= 200) return;
      const img = new Image();
      img.src = src;
      behind.set(src, img);
      all.push(img.decode().catch(() => {}));
    };
    for (const root of roots)
      for (const e of every(root)) {
        if (now() > until) break;
        try {
          if (!visible(e)) continue; // one not seen was not asked for
          for (const part of e instanceof HTMLElement ? [undefined, "::before", "::after"] : [undefined]) meet(e, part);
        } catch { /* one the page made odd */ }
      }
    await Promise.race([Promise.all(all), new Promise((done) => setTimeout(done, most.ms))]);
  };
  return measure;
})()
