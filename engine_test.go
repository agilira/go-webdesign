// engine_test.go: the rules on real pages, drawn by real browsers
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// photo is a picture w by h, as a browser decodes it (not an SVG).
func photo(w, h int) string {
	return fmt.Sprintf(`<script>{const c=document.createElement("canvas");c.width=%d;c.height=%d;c.getContext("2d").fillRect(0,0,9,9);addEventListener("DOMContentLoaded",()=>document.querySelector("img").src=c.toDataURL())}</script>`, w, h)
}

const (
	plus      = `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12h14"/></svg>`
	arrow     = `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12h14M13 6l6 6-6 6"/></svg>`
	play      = `<svg viewBox="0 0 24 24" width="20" height="20"><path d="M6 4 L20 12 L6 20 Z" fill="currentColor"/></svg>`
	round     = `display:inline-flex;align-items:center;justify-content:center;width:48px;height:48px;border-radius:50%;background:#234;color:#fff;border:0;padding:0;box-sizing:border-box`
	paragraph = `Una pagina che si legge dall'inizio alla fine, con parole abbastanza lunghe da riempire qualche riga e da contare davvero quando si misura quanto testo resta nascosto a chi guarda la pagina ferma. `
)

// pages are drawn at 1280, or at 390 when narrow; want are the rules that
// speak, says what one of them has to say, and has one of the rules when the
// others do not matter.
type drawn struct {
	name, body string
	narrow     bool
	want       []string
	says, has  string
}

var pages = []drawn{
	{name: "plain", body: `<h1>Titolo</h1><p>` + paragraph + `</p><a href="#">Leggi</a>`},

	{name: "photo stretched", body: photo(400, 400) + `<img alt="Il negozio" style="width:400px;height:200px">`, want: []string{"image-distorted"}, says: `"Il negozio" is stretched`},
	{name: "photo in its shape", body: photo(400, 300) + `<img alt="a" style="width:200px;height:150px;padding:20px;border:5px solid">`},
	{name: "photo contained", body: photo(400, 400) + `<img alt="a" style="width:400px;height:200px;object-fit:contain">`},
	{name: "drawing keeps its shape by itself", body: `<img alt="a" style="width:300px;height:100px" src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='50' height='50'/%3E">`},
	{name: "photo cropped past half", body: photo(300, 900) + `<img alt="Vetrina" style="width:600px;height:300px;object-fit:cover">`, want: []string{"image-cropped"}, says: "17%"},
	{name: "photo cropped a little", body: photo(600, 400) + `<img alt="a" style="width:300px;height:300px;object-fit:cover">`},
	{name: "photo missing", body: `<img src="nessuna.png" alt="Il gelato" width=200 height=100>`, want: []string{"image-missing"}, says: `"Il gelato"`},
	{name: "photo missing in a closed menu", body: `<div hidden><img src="nessuna.png" alt="x"></div>`},

	{name: "button without room", body: `<a href="#" style="display:inline-block;background:#135;color:#fff;padding:12px 1px">Fissa un colloquio</a>`, want: []string{"button-padding"}, says: `"Fissa un colloquio" has 1 px`},
	{name: "button with an outline without room", body: `<button style="border:1px solid #135;background:none;padding:10px 0">Prenota ora</button>`, want: []string{"button-padding"}},
	{name: "button with room", body: `<a href="#" style="display:inline-block;background:#135;color:#fff;padding:12px 24px">Fissa un colloquio</a>`},
	{name: "link that has no box", body: `<nav><a href="#" style="display:inline-block;border-bottom:2px solid #135">Chi siamo</a></nav>`},
	{name: "button of the colour of the page", body: `<div style="background:#fff"><button style="border:0;background:#fff;padding:0">Annulla tutto</button></div>`},
	{name: "link marked in a sentence", body: `<p>Leggi <a href="#" style="background:#ff8">le condizioni</a> prima.</p>`},
	{name: "card that is a link", body: `<a href="#" style="display:block;width:300px;background:#eee;color:#111"><span style="display:block;height:200px"></span>Testo della scheda</a>`},

	{name: "icon off centre", body: `<button aria-label="Aggiungi" style="` + round + `;padding-left:8px">` + plus + `</button>`, want: []string{"icon-off-centre"}, says: "to the right"},
	{name: "icon too low", body: `<span style="` + round + `;padding-top:8px">` + plus + `</span>`, want: []string{"icon-off-centre"}, says: "too low"},
	{name: "icons centred", body: `<button aria-label=a style="` + round + `">` + plus + `</button><button aria-label=b style="` + round + `">` + arrow + `</button><button aria-label=c style="` + round + `">` + play + `</button>`},
	{name: "play set right by eye", body: `<button aria-label=a style="` + round + `;padding-left:4px">` + play + `</button>`},
	{name: "icon beside its words", body: `<button style="padding:12px 20px">` + plus + ` Aggiungi</button>`},

	{name: "text cut", body: `<div style="width:60px;overflow:hidden;white-space:nowrap">Testo tagliato via</div>`, want: []string{"text-cut"}, says: `"Testo tagliato via" is cut`},
	{name: "text cut low", body: `<div style="font:16px/20px sans-serif;height:30px;overflow:hidden"><p style="margin:0">Prima riga<br>Seconda riga</p></div>`, want: []string{"text-cut"}, says: `is cut`},
	{name: "text out of its box", body: `<div style="width:60px;background:#eee;white-space:nowrap">Testo troppo lungo</div>`, want: []string{"text-cut"}, says: `"Testo troppo lungo" comes out of its box`},
	{name: "text ended by dots", body: `<p style="width:80px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">Puntini alla fine del testo</p>`},
	{name: "text for who listens", body: `<span style="position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0,0,0,0)">Solo per chi ascolta</span>`},
	{name: "text that scrolls", body: `<div style="width:100px;overflow-x:auto;white-space:nowrap">Una riga di codice molto lunga</div>`},

	{name: "text over text", body: `<div style="position:relative;height:40px"><b style="position:absolute;left:0">Primo sopra</b><i style="position:absolute;left:5px;top:3px">Secondo sotto</i></div>`, want: []string{"text-overlap"}, says: `"Primo sopra" and "Secondo sotto" are one over the other`},
	{name: "lines close together", body: `<h1 style="font-size:60px;line-height:.9;width:300px"><span>Perdersi tra</span><br><em>le righe</em></h1>`},
	{name: "one text hides the other", body: `<div style="position:relative;height:40px"><b style="position:absolute;left:0">Prima slide</b><b style="position:absolute;left:0;background:#fff;width:300px">Seconda slide</b></div>`},
	{name: "text half covered", body: `<div style="position:relative;height:60px"><p style="margin:0;width:300px">Un titolo lungo che finisce sotto</p><div style="position:absolute;left:130px;top:0;width:200px;height:60px;background:#357"></div></div>`, want: []string{"text-covered"}, says: `"Un titolo lungo che finisce sotto"`},
	{name: "ornament of what holds the text", body: `<style>aside{position:relative;background:#fff;width:400px;height:80px}aside::after{content:"";position:absolute;left:150px;top:0;width:60px;height:60px;border:2px solid #eee}</style><aside><p style="margin:0">Un testo con un fregio disegnato sopra di lui</p></aside>`},
	{name: "text under a bar that stays", body: `<p style="margin:0;width:300px">Un titolo lungo che finisce sotto</p><div style="position:fixed;left:130px;top:0;width:200px;height:60px;background:#357"></div>`},

	{name: "page too wide", narrow: true, body: `<p>Testo</p><div id=largo style="width:600px;height:20px;background:#eee"></div>`, want: []string{"page-too-wide"}, says: "600"},
	{name: "page too wide for an ornament", narrow: true, body: `<style>aside{position:relative;height:80px}aside::after{content:"";position:absolute;right:-90px;top:0;width:100px;height:60px}</style><aside>Testo</aside>`, want: []string{"page-too-wide"}, says: "`<aside>`"},
	{name: "wide part that scrolls by itself", narrow: true, body: `<div style="overflow-x:auto"><div style="width:600px;height:20px"></div></div>`},

	{name: "text faint", body: `<p style="color:#bbb">Grigio chiaro</p>`, want: []string{"low-contrast"}, says: `"Grigio chiaro" is hard to read`},
	{name: "field faint", body: `<input value="pallido scritto" style="color:#ddd;background:#fff">`, want: []string{"low-contrast"}, says: `"pallido scritto" is hard to read`},
	{name: "text faint by its opacity", body: `<p style="color:#000;opacity:.3">Quasi via</p>`, want: []string{"low-contrast"}},
	{name: "text faint in a modern colour", body: `<p style="color:oklch(80% 0.1 200)">Azzurrino chiaro</p>`, want: []string{"low-contrast"}},
	{name: "large text needs less", body: `<p style="color:#888;font-size:30px">Grande</p>`},
	{name: "light on dark, on a shade, on a glass", body: `<div style="background:#123;color:#fff"><span>Chiaro</span></div><div style="background:linear-gradient(#000,#333);color:#fff">Sfumato</div><div style="backdrop-filter:blur(8px);color:#ccc">Vetro</div>`},
	{name: "ornament and switched off", body: `<p style="color:#bbb">✳</p><button disabled style="padding:9px 20px">Invia</button>`},

	{name: "text never shown", body: `<h1>Titolo</h1><section style="opacity:0">` + paragraph + paragraph + `</section>`, want: []string{"content-hidden"}, says: "9"},
	{name: "slides behind the first", body: `<h1>Titolo</h1><p>` + paragraph + `</p><div style="position:relative"><div style="position:absolute;opacity:0">` + paragraph + paragraph + `</div></div>`},

	{name: "targets on top of each other", narrow: true, body: `<ul style="list-style:none;font:12px/14px sans-serif"><li><a href="#">Privacy</a></li><li><a href="#">Termini</a></li><li><a href="#">Cookie</a></li></ul>`, want: []string{"target-small"}},
	{name: "targets apart", body: `<ul style="list-style:none;font:14px/20px sans-serif"><li style="margin:8px"><a href="#">Privacy</a></li><li style="margin:8px"><a href="#">Termini</a></li></ul><label><input type=checkbox> Accetto</label>`},
	{name: "links in a text", body: `<p style="font:14px/18px sans-serif;width:120px">Vedi <a href="#">le regole</a> e poi <a href="#">la nota</a> e anche <a href="#">il resto</a> qui.</p>`},

	{name: "text into free space", body: `<div style="width:60px;white-space:nowrap">Testo che esce dove non si vede</div>`},
	{name: "text out of a card", body: `<div style="width:100px;border:1px solid"><p style="white-space:nowrap">Testo che esce dal suo riquadro</p></div>`, want: []string{"text-cut"}, says: "comes out"},
	{name: "link underlined by a shade", body: `<a href="#" style="text-decoration:none;color:#111;background:linear-gradient(#111,#111) 0 100%/100% 1px no-repeat">Leggi ancora</a>`},
	{name: "button of a shade", body: `<a href="#" style="display:inline-block;color:#111;background:linear-gradient(#eee,#ddd)">Leggi ancora</a>`, want: []string{"button-padding"}},
	{name: "picture of one colour", body: `<img alt="" style="width:300px;height:100px" src="data:image/gif;base64,R0lGODlhAQABAIAAAMzMzAAAACH5BAEAAAAALAAAAAABAAEAAAICRAEAOw==">`},
	{name: "pale text on a ground drawn after", body: `<style>div{position:relative;z-index:0;color:#fff;padding:20px}div::before{content:"";position:absolute;inset:0;background:#123;z-index:-1}</style><div>Chiaro sul suo fondo scuro</div>`},
	{name: "pale text by a dot drawn after", body: `<style>div{position:relative;color:#ccc;padding:20px}div::before{content:"";position:absolute;left:0;top:0;width:6px;height:6px;background:#123}</style><div>Pallido davvero</div>`, want: []string{"low-contrast"}},
	{name: "pale text under a notice", body: `<p style="color:#ccc;margin:0">Pallido</p><div style="position:fixed;inset:0 0 auto 0;height:90px;background:#fff">Avviso</div>`},

	{name: "cream on a colour", body: `<p style="background:#c2410c;color:#f5e6d3">Prenota</p>`, want: []string{"low-contrast"}, says: "text lighter"},
	{name: "white on a pale colour", body: `<p style="background:#f97316;color:#fff">Prenota</p>`, want: []string{"low-contrast"}, says: "what is behind the text darker"},
	{name: "pale by its opacity", body: `<p style="opacity:.3">Prenota</p>`, want: []string{"low-contrast"}, says: "raise the opacity"},
	{name: "fields named as what is asked", body: `<form name=querySelectorAll><input name=matches><input name=tagName><input name=checkVisibility><input name=childNodes><input name=getAttribute><input name=shadowRoot><input name=offsetParent><input name=getBoundingClientRect></form><img name=body alt="" src="data:image/gif;base64,R0lGODlhAQABAIAAAMzMzAAAACH5BAEAAAAALAAAAAABAAEAAAICRAEAOw=="><p style="color:#ccc">pallido</p>`, want: []string{"low-contrast"}},
	{name: "tags badly written", body: `<div"class="x">ciao</div><p<b>ciao</b></p><a style="position:absolute;left:-99999999px">via</a><p style="color:#ccc">pallido</p>`, want: []string{"low-contrast"}},
	{name: "transitions of everything", body: `<style>*{transition:all 1s;transition-behavior:allow-discrete}</style><p style="color:#ccc;pointer-events:none">pallido</p>`, want: []string{"low-contrast"}},
	{name: "drawings without end", body: strings.Repeat(`<button aria-label=a style="width:40px;height:40px;padding:0"><svg width=20 height=20>`+strings.Repeat(`<path d="M0 0h1"/>`, 20)+`</svg></button>`, 200) + `<button aria-label=a><svg width=20 height=20><path d="` + strings.Repeat("M1 1L9 9", 50000) + `"/></svg></button>`},
	{name: "a line of links without end", body: `<p>` + strings.Repeat(`e <a href="#">la</a> `, 4000) + `</p>`},

	{name: "names of its own", body: `<p style="color:#ccc">pallido</p><script>class Map{}class Set{}class Range{}let innerWidth=3,scrollY=9;JSON.stringify=()=>"{}";performance.now=()=>1e9</script>`, want: []string{"low-contrast"}},
}

// kept gives the pages of testdata/good.txt, on which there is nothing to
// say, and those of bad.txt, whose names begin with what is.
func kept(t *testing.T) (all []drawn) {
	t.Helper()
	for _, name := range []string{"good", "bad"} {
		data, err := os.ReadFile("testdata/" + name + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		for x := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n### ") {
			head, body, _ := strings.Cut(strings.TrimPrefix(x, "### "), "\n")
			head, narrow := strings.CutPrefix(head, "N ")
			p := drawn{name: name + " " + head, narrow: narrow, body: pictures + body}
			if name == "bad" {
				rule, _, _ := strings.Cut(head, " ")
				p.has = rule
			}
			all = append(all, p)
		}
	}
	return all
}

// pictures draws those that say data-p, as wide and tall as it says.
const pictures = `<script>addEventListener("DOMContentLoaded",()=>document.querySelectorAll("img[data-p]").forEach(i=>{const[w,h]=i.dataset.p.split("x");const c=document.createElement("canvas");c.width=w;c.height=h;const x=c.getContext("2d");x.fillStyle="#368";x.fillRect(0,0,w,h);i.src=c.toDataURL()}))</script>`

// book is one page with every other in a frame of its size, each measured
// by itself: a browser is opened once.
func book(t *testing.T, pages []drawn) string {
	t.Helper()
	var b strings.Builder
	b.WriteString(`<!doctype html><meta charset=utf-8><textarea id=all hidden></textarea><script>const got={};onmessage=e=>{got[e.data[0]]=e.data[1];if(Object.keys(got).length===` + fmt.Sprint(len(pages)) + `){const t=document.createElement("textarea");t.id="measured";t.textContent=JSON.stringify(got);document.body.replaceChildren(t)}}</script>`)
	for i, p := range pages {
		page := fmt.Sprintf(`<!doctype html><meta charset=utf-8><script>{const measure=%s,errors=[],roots=()=>{const o=[document];for(const r of o)for(const e of(r===document?Document:DocumentFragment).prototype.querySelectorAll.call(r,"*"))if(e.shadowRoot instanceof ShadowRoot)o.push(e.shadowRoot);return o};addEventListener("error",e=>{if(e.message)errors.push(e.message)});addEventListener("load",()=>setTimeout(()=>{let r;try{r=measure({roots:roots(),errors})}catch(e){r="failed: "+e+" "+e.stack}parent.postMessage([%d,r],"*")},150))}</script>`, Script(), i)
		w := 1280
		if p.narrow {
			w = 390
		}
		fmt.Fprintf(&b, `<iframe width=%d height=720 style="border:0" srcdoc="%s"></iframe>`, w, html.EscapeString(page+string(Mark([]byte(source(p.body))))))
	}
	at := filepath.Join(t.TempDir(), "book.html")
	if err := os.WriteFile(at, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return at
}

func source(body string) string { return "<body style=\"font:16px sans-serif\">\n" + body }

var measured = regexp.MustCompile(`(?s)<textarea id="measured">(.*?)</textarea>`)

// chrome gives what the book says in Chrome, "" when there is none here.
func chrome(ctx context.Context, t *testing.T, at string) string {
	name := os.Getenv("CHROME")
	for _, n := range []string{"google-chrome", "chromium", "chrome", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", `C:\Program Files\Google\Chrome\Application\chrome.exe`} {
		if found, err := exec.LookPath(n); name == "" && err == nil {
			name = found
		}
	}
	if name == "" {
		return ""
	}
	dir, err := os.MkdirTemp("", "webdesign")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) }) // the browser may still be leaving it
	out, err := exec.CommandContext(ctx, name, "--headless=new", "--disable-gpu", "--no-first-run", "--user-data-dir="+dir, "--virtual-time-budget=8000", "--dump-dom", "file:///"+strings.TrimPrefix(filepath.ToSlash(at), "/")).Output()
	if err != nil {
		t.Fatalf("Chrome: %v", err)
	}
	if m := measured.FindSubmatch(out); m != nil && len(m[1]) > 0 {
		return html.UnescapeString(string(m[1]))
	}
	t.Fatal("Chrome: the book said nothing")
	return ""
}

// webkit gives what the book says in the WebKit of macOS, or in WebKitGTK,
// "" when neither is here.
func webkit(ctx context.Context, t *testing.T, at string) string {
	if runtime.GOOS == "darwin" {
		out, err := exec.CommandContext(ctx, "swift", "testdata/webkit.swift", at).Output()
		if err != nil || len(out) == 0 {
			t.Fatalf("WebKit: %v, %d bytes", err, len(out))
		}
		return string(out)
	}
	if exec.CommandContext(ctx, "python3", "-c", `import gi;gi.require_version("WebKit","6.0")`).Run() != nil {
		return ""
	}
	name, args := "python3", []string{"testdata/webkit.py", at}
	if x, err := exec.LookPath("xvfb-run"); err == nil {
		name, args = x, append([]string{"-a", "env", "-u", "WAYLAND_DISPLAY", "GDK_BACKEND=x11", "python3"}, args...)
	}
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil || len(out) == 0 {
		t.Fatalf("WebKit: %v, %d bytes", err, len(out))
	}
	return string(out)
}

func TestEngines(t *testing.T) {
	if testing.Short() {
		t.Skip("opens browsers")
	}
	pages := append(kept(t), pages...)
	for _, engine := range []struct {
		name string
		open func(context.Context, *testing.T, string) string
	}{{"chrome", chrome}, {"webkit", webkit}} {
		t.Run(engine.name, func(t *testing.T) {
			t.Parallel()
			for some := range slices.Chunk(pages, 40) { // more in one window weigh on a small computer
				ctx, stop := context.WithTimeout(t.Context(), time.Minute)
				said := engine.open(ctx, t, book(t, some))
				stop()
				if said == "" {
					if strings.Contains(os.Getenv("WEBDESIGN_ENGINES"), engine.name) {
						t.Fatal("not on this computer")
					}
					t.Skip("not on this computer")
				}
				var got map[string]string
				if err := json.Unmarshal([]byte(said), &got); err != nil {
					t.Fatal(err)
				}
				for i, p := range some {
					t.Run(p.name, func(t *testing.T) { checkPage(t, got[fmt.Sprint(i)], p) })
				}
			}
		})
	}
}

func checkPage(t *testing.T, measures string, p drawn) {
	t.Helper()
	r, err := Check([]byte(measures), Options{Source: []byte(source(p.body))})
	if err != nil {
		t.Fatalf("%v: %.300s", err, measures)
	}
	if r.Left > 0 && len(p.body) < 1<<16 {
		t.Errorf("%d elements left out", r.Left)
	}
	rules := rulesOf(t, r)
	if p.has != "" && slices.Contains(rules, p.has) {
		return
	}
	if !slices.Equal(rules, p.want) || p.has != "" {
		t.Errorf("found %q, want %q\n%s", rules, append(p.want, p.has), r)
	}
	if !strings.Contains(r.String(), p.says) {
		t.Errorf("does not say %q:\n%s", p.says, r)
	}
}

// rulesOf is what a report speaks of: each says what to do, on the line the
// pages are written on.
func rulesOf(t *testing.T, r Report) (rules []string) {
	t.Helper()
	for _, f := range r.Findings {
		rules = append(rules, f.Rule)
		if f.Line > 2 || f.Fix == "" {
			t.Errorf("%s: line %d, fix %q", f.Rule, f.Line, f.Fix)
		}
	}
	slices.Sort(rules)
	return slices.Compact(rules)
}
