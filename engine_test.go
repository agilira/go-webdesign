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
	"strconv"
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
	goesBy    = `<style>@keyframes g{to{transform:translateX(-50%)}}.w{overflow:hidden;width:600px}.r{width:1200px;animation:g 20s linear infinite}</style>`
	blob      = `<script>addEventListener("DOMContentLoaded",()=>{const of=` + photoURL + `;document.querySelector("img").src=URL.createObjectURL(new Blob([Uint8Array.from(atob(of.split(",")[1]),(c)=>c.charCodeAt(0))],{type:"image/png"}))})</script>`
	photoURL  = `'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAFoAAAA8CAAAAADDbvKZAAAAL0lEQVR42u3MQREAAAwCIIPZP5cp9tlBANIzUavVarVarVar1Wq1Wq1Wq9Xqb/UA4Inx3dGgzpAAAAAASUVORK5CYII='` // 90 x 60
	long      = "One line alone that goes on for more than a hundred letters, so that whoever gets to its end cannot find where the next begins"
	goes      = "and the line goes on from half of the sentence, as a text does that was cut where the line ended, with no stop to close it"
	short     = "A line of a column that one reads well, without being lost"
	chinese   = "这是一个很长的段落用来测试每行的字数是否合适这是一个很长的段落用来测试每行的字数是否合适这是一个很长的段落用来测试每行的字数是否合适"
	paragraph = `A page that is read from the beginning to the end, with words that are long enough to fill some of its lines and to really count when one measures how much text stays hidden to those who look at it still. `
)

// coloured draws the picture of a page in one colour.
func coloured(c string) string {
	return `<script>addEventListener("DOMContentLoaded",()=>{const c=document.createElement("canvas");c.width=400;c.height=200;const x=c.getContext("2d");x.fillStyle="` + c + `";x.fillRect(0,0,400,200);document.querySelector("img").src=c.toDataURL()})</script>`
}

// drawnURL is a drawing of one colour, to be put behind.
func drawnURL(c string, w, h int) string {
	return fmt.Sprintf(`'data:image/svg+xml,%%3Csvg xmlns=%%22http://www.w3.org/2000/svg%%22 width=%%22%d%%22 height=%%22%d%%22%%3E%%3Crect width=%%22100%%25%%22 height=%%22100%%25%%22 fill=%%22%%23%s%%22/%%3E%%3C/svg%%3E'`, w, h, c)
}

// pages are drawn at 1280, or at 390 when narrow; want are the rules that
// speak, says what one of them has to say, and has one of the rules when the
// others do not matter.
type drawn struct {
	name, body string
	narrow     bool
	slow       int // ms each look at the clock takes
	want       []string
	says, has  string
	unread     int  // texts whose ground is not known
	sure       bool // and there is none
}

var pages = []drawn{
	{name: "plain", body: `<h1>Titles</h1><p>` + paragraph + `</p><a href="#">Go on</a>`},

	{name: "photo stretched", body: photo(400, 400) + `<img alt="The store" style="width:400px;height:200px">`, want: []string{"image-distorted"}, says: `"The store" is stretched`},
	{name: "photo in its shape", body: photo(400, 300) + `<img alt="a" style="width:200px;height:150px;padding:20px;border:5px solid">`},
	{name: "photo contained", body: photo(400, 400) + `<img alt="a" style="width:400px;height:200px;object-fit:contain">`},
	{name: "drawing keeps its shape by itself", body: `<img alt="a" style="width:300px;height:100px" src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='50' height='50'/%3E">`},
	{name: "photo cropped past half", body: photo(300, 900) + `<img alt="Display" style="width:600px;height:300px;object-fit:cover">`, want: []string{"image-cropped"}, says: "17%"},
	{name: "photo cropped a little", body: photo(600, 400) + `<img alt="a" style="width:300px;height:300px;object-fit:cover">`},
	{name: "photo missing", body: `<img src="nothing.png" alt="Ice cream" width=200 height=100>`, want: []string{"image-missing"}, says: `"Ice cream"`},
	{name: "photo missing in a closed menu", body: `<div hidden><img src="nothing.png" alt="x"></div>`},

	{name: "button without room", body: `<a href="#" style="display:inline-block;background:#135;color:#fff;padding:12px 1px">Set up a meeting</a>`, want: []string{"button-padding"}, says: `"Set up a meeting" has 1 px`},
	{name: "button with an outline without room", body: `<button style="border:1px solid #135;background:none;padding:10px 0">Book a slot</button>`, want: []string{"button-padding"}},
	{name: "button with room", body: `<a href="#" style="display:inline-block;background:#135;color:#fff;padding:12px 24px">Set up a meeting</a>`},
	{name: "link that has no box", body: `<nav><a href="#" style="display:inline-block;border-bottom:2px solid #135">About us</a></nav>`},
	{name: "button of the colour of the page", body: `<div style="background:#fff"><button style="border:0;background:#fff;padding:0">Undo it all</button></div>`},
	{name: "link marked in a sentence", body: `<p>Go on <a href="#" style="background:#ff8">the terms of</a> before.</p>`},
	{name: "card that is a link", body: `<a href="#" style="display:block;width:300px;background:#eee;color:#111"><span style="display:block;height:200px"></span>Text of the card</a>`},

	{name: "icon off centre", body: `<button aria-label="Add this" style="` + round + `;padding-left:8px">` + plus + `</button>`, want: []string{"icon-off-centre"}, says: "to the right"},
	{name: "icon too low", body: `<span style="` + round + `;padding-top:8px">` + plus + `</span>`, want: []string{"icon-off-centre"}, says: "too low"},
	{name: "icons centred", body: `<button aria-label=a style="` + round + `">` + plus + `</button><button aria-label=b style="` + round + `">` + arrow + `</button><button aria-label=c style="` + round + `">` + play + `</button>`},
	{name: "play set right by eye", body: `<button aria-label=a style="` + round + `;padding-left:4px">` + play + `</button>`},
	{name: "icon beside its words", body: `<button style="padding:12px 20px">` + plus + ` Add this</button>`},

	{name: "text cut", body: `<div style="width:60px;overflow:hidden;white-space:nowrap">Text that is cut</div>`, want: []string{"text-cut"}, says: `"Text that is cut" is cut`},
	{name: "text cut low", body: `<div style="font:16px/20px sans-serif;height:30px;overflow:hidden"><p style="margin:0">First line<br>Second line</p></div>`, want: []string{"text-cut"}, says: `is cut`},
	{name: "text out of its box", body: `<div style="width:60px;background:#eee;white-space:nowrap">Text that is long</div>`, want: []string{"text-cut"}, says: `"Text that is long" comes out of its box`},
	{name: "text ended by dots", body: `<p style="width:80px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">Dots at the end of a text</p>`},
	{name: "text for who listens", body: `<span style="position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0,0,0,0)">Only for listeners</span>`},
	{name: "text that scrolls", body: `<div style="width:100px;overflow-x:auto;white-space:nowrap">A line of code that is long</div>`},

	{name: "text over text", body: `<div style="position:relative;height:40px"><b style="position:absolute;left:0">First over</b><i style="position:absolute;left:5px;top:3px">Second under</i></div>`, want: []string{"text-overlap"}, says: `"First over" and "Second under" are one over the other`},
	{name: "lines close together", body: `<h1 style="font-size:60px;line-height:.9;width:300px"><span>Being lost in</span><br><span>its lines</span></h1>`},
	{name: "one text hides the other", body: `<div style="position:relative;height:40px"><b style="position:absolute;left:0">First slide</b><b style="position:absolute;left:0;background:#fff;width:300px">Second slide</b></div>`},
	{name: "text half covered", body: `<div style="position:relative;height:60px"><p style="margin:0;width:300px">A long title that ends up below</p><div style="position:absolute;left:130px;top:0;width:200px;height:60px;background:#357"></div></div>`, want: []string{"text-covered"}, says: `"A long title that ends up below"`},
	{name: "ornament of what holds the text", body: `<style>aside{position:relative;background:#fff;width:400px;height:80px}aside::after{content:"";position:absolute;left:150px;top:0;width:60px;height:60px;border:2px solid #eee}</style><aside><p style="margin:0">A text with an ornament that is drawn over it</p></aside>`},
	{name: "text under a bar that stays", body: `<p style="margin:0;width:300px">A long title that ends up below</p><div style="position:fixed;left:130px;top:0;width:200px;height:60px;background:#357"></div>`},

	{name: "page too wide", narrow: true, body: `<p>Texts</p><div id=largo style="width:600px;height:20px;background:#eee"></div>`, want: []string{"page-too-wide"}, says: "600"},
	{name: "page too wide for an ornament", narrow: true, body: `<style>aside{position:relative;height:80px}aside::after{content:"";position:absolute;right:-90px;top:0;width:100px;height:60px}</style><aside>Texts</aside>`, want: []string{"page-too-wide"}, says: "`<aside>`"},
	{name: "page too wide for an ornament its box does not hold", narrow: true, body: `<style>aside{overflow:hidden;height:80px}aside::after{content:"";position:absolute;right:-90px;top:0;width:100px;height:60px}</style><aside>Texts</aside>`, want: []string{"page-too-wide"}, says: "the ::before or ::after of this"},
	{name: "ornament its box cuts", narrow: true, body: `<style>aside{position:relative;overflow:hidden;height:80px}aside::after{content:"";position:absolute;right:-90px;top:0;width:100px;height:60px}</style><aside>Texts</aside>`},
	{name: "wide part that scrolls by itself", narrow: true, body: `<div style="overflow-x:auto"><div style="width:600px;height:20px"></div></div>`},

	{name: "text faint", body: `<p style="color:#bbb">A pale grey</p>`, want: []string{"low-contrast"}, says: `"A pale grey" is hard to read`},
	{name: "field faint", body: `<input value="pallid writing" style="color:#ddd;background:#fff">`, want: []string{"low-contrast"}, says: `"pallid writing" is hard to read`},
	{name: "text faint by its opacity", body: `<p style="color:#000;opacity:.3">Quasi via</p>`, want: []string{"low-contrast"}},
	{name: "text faint in a modern colour", body: `<p style="color:oklch(80% 0.1 200)">Pale light blue</p>`, want: []string{"low-contrast"}},
	{name: "large text needs less", body: `<p style="color:#888;font-size:30px">Larger</p>`},
	{name: "light on dark, on a shade, on a glass", body: `<div style="background:#123;color:#fff"><span>Paler</span></div><div style="background:linear-gradient(#000,#333);color:#fff">Shading</div><div style="backdrop-filter:blur(8px);color:#ccc">Glass</div>`},
	{name: "ornament and switched off", body: `<p style="color:#bbb">✳</p><button disabled style="padding:9px 20px">Submit</button>`},

	{name: "text never shown", body: `<h1>Titles</h1><section style="opacity:0">` + paragraph + paragraph + `</section>`, want: []string{"content-hidden"}, says: "9"},
	{name: "slides behind the first", body: `<h1>Titles</h1><p>` + paragraph + `</p><div style="position:relative"><div style="position:absolute;opacity:0">` + paragraph + paragraph + `</div></div>`},

	{name: "targets on top of each other", narrow: true, body: `<ul style="list-style:none;font:12px/14px sans-serif"><li><a href="#">Privacy</a></li><li><a href="#">Of use</a></li><li><a href="#">Cookie</a></li></ul>`, want: []string{"target-small"}},
	{name: "targets apart", body: `<ul style="list-style:none;font:14px/20px sans-serif"><li style="margin:8px"><a href="#">Privacy</a></li><li style="margin:8px"><a href="#">Of use</a></li></ul><label><input type=checkbox> I agree</label>`},
	{name: "links in a text", body: `<p style="font:14px/18px sans-serif;width:120px">See <a href="#">the rules</a> and then <a href="#">the note</a> and too <a href="#">the rest</a> here.</p>`},

	{name: "text into free space", body: `<div style="width:60px;white-space:nowrap">Text that goes where none sees</div>`},
	{name: "text out of a card", body: `<div style="width:100px;border:1px solid;padding:0 8px"><p style="white-space:nowrap">Text that comes out of its box</p></div>`, want: []string{"text-cut"}, says: "comes out"},
	{name: "link underlined by a shade", body: `<a href="#" style="text-decoration:none;color:#111;background:linear-gradient(#111,#111) 0 100%/100% 1px no-repeat">Read on now</a>`},
	{name: "button of a shade", body: `<a href="#" style="display:inline-block;color:#111;background:linear-gradient(#eee,#ddd)">Read on now</a>`, want: []string{"button-padding"}},
	{name: "picture of one colour", body: `<img alt="" style="width:300px;height:100px" src="data:image/gif;base64,R0lGODlhAQABAIAAAMzMzAAAACH5BAEAAAAALAAAAAABAAEAAAICRAEAOw==">`},
	{name: "pale text on a ground drawn after", body: `<style>div{position:relative;z-index:0;color:#fff;padding:20px}div::before{content:"";position:absolute;inset:0;background:#123;z-index:-1}</style><div>Pale on a dark ground</div>`},
	{name: "pale text by a dot drawn after", body: `<style>div{position:relative;color:#ccc;padding:20px}div::before{content:"";position:absolute;left:0;top:0;width:6px;height:6px;background:#123}</style><div>Pale and faint</div>`, want: []string{"low-contrast"}},
	{name: "pale text under a notice", body: `<p style="color:#ccc;margin:0">Pallid</p><div style="position:fixed;inset:0 0 auto 0;height:90px;background:#fff">Notice</div>`},

	{name: "cream on a colour", body: `<p style="background:#c2410c;color:#f5e6d3">Reserve</p>`, want: []string{"low-contrast"}, says: "text lighter"},
	{name: "white on a pale colour", body: `<p style="background:#f97316;color:#fff">Reserve</p>`, want: []string{"low-contrast"}, says: "what is behind the text darker"},
	{name: "pale by its opacity", body: `<p style="opacity:.3">Reserve</p>`, want: []string{"low-contrast"}, says: "raise the opacity"},
	{name: "fields named as what is asked", body: `<form name=querySelectorAll><input name=matches><input name=tagName><input name=checkVisibility><input name=childNodes><input name=getAttribute><input name=shadowRoot><input name=offsetParent><input name=getBoundingClientRect></form><img name=body alt="" src="data:image/gif;base64,R0lGODlhAQABAIAAAMzMzAAAACH5BAEAAAAALAAAAAABAAEAAAICRAEAOw=="><p style="color:#ccc">pallid</p>`, want: []string{"low-contrast"}},
	{name: "tags badly written", body: `<div"class="x">hello</div><p<b>hello</b></p><a style="position:absolute;left:-99999999px">via</a><p style="color:#ccc">pallid</p>`, want: []string{"low-contrast"}},
	{name: "words written in a component", body: component("color:#fff", "Book your table", `<div style="background:#123;padding:20px"><slot></slot></div>`)},
	{name: "dark words written in a dark component", body: component("color:#234", "Book your table", `<div style="background:#123;padding:20px"><slot></slot></div>`), want: []string{"low-contrast"}},
	{name: "words written in a component with a ground", body: component("color:#fff;background:#123", "Book your table", `<div style="padding:20px"><slot></slot></div>`)},
	{name: "words on two grounds of a component", body: component("color:#fff;background:#fff", "Book your table", `<div style="background:#123;padding:20px"><slot></slot></div>`)},
	{name: "words written in a component of another", body: component("color:#fff", "Book your table", `<x-b><slot></slot></x-b>`)},
	{name: "a component with something clear over its words", body: component("", "<span>Book your table with us</span>", `<div style="background:#fff;padding:20px;position:relative"><slot></slot><i style="position:absolute;left:0;top:0;bottom:0;width:60px"></i></div>`)},
	{name: "dark words under something clear in a component", body: component("color:#234", "<span>Book your table with us</span>", `<div style="background:#123;padding:20px;position:relative"><slot></slot><i style="position:absolute;inset:0"></i></div>`), want: []string{"low-contrast"}},
	{name: "words written in a component on a card", body: `<section style="background:#fff;padding:9px">` + component("color:#fff", "<span>Book your table</span>", `<div style="background:#123;padding:20px"><slot></slot></div>`) + `</section>`},
	{name: "a picture called host", body: `<img name=host alt="" src="data:,"><p style="color:#ccc">pallid</p>`, want: []string{"image-missing", "low-contrast"}},
	{name: "small fields in clips that leave them", narrow: true, body: `<style>input{font-size:13px;padding:12px}</style><div style="clip:rect(0 0 0 0)"><input aria-label=a></div>`, want: []string{"field-small"}},
	{name: "small field in a clip with no right side", narrow: true, body: `<div style="position:absolute;clip:rect(0 auto 60px 0);width:200px;height:60px"><input aria-label=a style="font-size:13px;padding:12px"></div>`, want: []string{"field-small"}},
	{name: "a sign that is a component nobody hears", body: strings.Replace(component("color:#ddd", "home", `<span><slot></slot></span>`), "<x-a>", "<x-a aria-hidden=true>", 1)},
	{name: "a component seen while passing", body: component("", strings.Repeat(paragraph, 3), `<div><slot></slot></div>`) + `<script>__passing();document.querySelector("x-a").shadowRoot.firstChild.style.opacity=0</script>`},
	{name: "a component whose words wait", body: component("", strings.Repeat(paragraph, 3), `<div style="opacity:0"><slot></slot></div>`) + `<script>__passing()</script>`, want: []string{"content-hidden"}},
	{name: "a component in another", body: `<x-a></x-a><script>{const a=document.querySelector("x-a").attachShadow({mode:"open"});a.innerHTML="<p>outer</p><x-b></x-b>";a.querySelector("x-b").attachShadow({mode:"open"}).innerHTML="<p style='color:#ccc'>inside</p>"}</script>`, want: []string{"low-contrast"}},
	{name: "components in one place", body: `<style>x-a{position:absolute;left:0;top:0;width:200px;height:60px}</style><x-a></x-a><x-a></x-a><p style="color:#ccc;margin-top:200px">pallid</p><script>for(const e of document.querySelectorAll("x-a"))e.attachShadow({mode:"open"}).innerHTML="<p style='background:#fff'>inside</p>"</script>`, want: []string{"low-contrast"}},
	{name: "lists written their own way", body: `<p style="color:#ccc">pallid</p><script>Array.prototype.toJSON=function(){return "["+this.join()+"]"};Object.prototype.toJSON=()=>1</script>`, want: []string{"low-contrast"}},
	{name: "lists nobody can change", body: `<p style="color:#ccc">pallid</p><script>Object.prototype.get=()=>1;Array.prototype.toJSON=()=>7;Object.freeze(Array.prototype)</script>`, want: []string{"low-contrast"}},
	{name: "a slow computer", slow: 400, body: strings.Repeat("<p>one</p>", 20), says: "elements were not looked at"},
	{name: "a list that breaks", body: `<p style="color:#ccc">pallid</p><script>Array.prototype.includes=()=>{throw 1}</script>`, says: "places were not looked at"},
	{name: "a browser with no toSorted", body: `<p style="color:#ccc">pallid</p><script>delete Array.prototype.toSorted</script>`, want: []string{"low-contrast"}},
	{name: "transitions of everything", body: `<style>*{transition:all 1s;transition-behavior:allow-discrete}</style><p style="color:#ccc;pointer-events:none">pallid</p>`, want: []string{"low-contrast", "moves-all"}},
	{name: "drawings without end", body: strings.Repeat(`<button aria-label=a style="width:40px;height:40px;padding:0"><svg width=20 height=20>`+strings.Repeat(`<path d="M0 0h1"/>`, 20)+`</svg></button>`, 200) + `<button aria-label=a><svg width=20 height=20><path d="` + strings.Repeat("M1 1L9 9", 50000) + `"/></svg></button>`},
	{name: "a drawing that takes all the time", body: `<script>let n=0;const f=SVGGeometryElement.prototype.isPointInStroke;SVGGeometryElement.prototype.isPointInStroke=function(p){if(n++<600){let x=1;for(let i=0;i<3e6;i++)x=Math.sqrt(x+i);window.kept=x}return f.call(this,p)}</script><button aria-label=a style="` + round + `">` + plus + `</button><p style="color:#ccc">pallid</p>`, want: []string{"low-contrast"}},
	{name: "a line of links without end", body: `<p>` + strings.Repeat(`words + <a href="#">at</a> `, 4000) + `</p>`, want: []string{"line-long"}},

	{name: "pale on a pale shade", body: `<div style="background:linear-gradient(#fff,#f1f5f9);padding:20px;color:#fff">Not visible</div>`, want: []string{"low-contrast"}, says: "at most"},
	{name: "white on a dark shade", body: `<div style="background:linear-gradient(90deg,#123,#345);padding:20px;color:#fff">Is seen</div>`, sure: true},
	{name: "on a shade it is in the middle of", body: `<div style="background:linear-gradient(90deg,#000,#fff);padding:20px;color:#777">Here, not there</div>`, unread: 1},
	{name: "pale under a pale veil", body: `<style>div{position:relative;background:#fff;padding:20px}div::before{content:"";position:absolute;inset:0;background:rgba(255,255,255,.5)}</style><div style="color:#ddd">Veiled</div>`, want: []string{"low-contrast"}},
	{name: "white on a pale photo", body: `<div style="position:relative;height:200px">` + coloured("#eee") + `<img alt="Room" style="position:absolute;inset:0;width:100%;height:100%;object-fit:cover"><h2 style="position:relative;color:#fff">Not legible</h2></div>`, want: []string{"low-contrast"}},
	{name: "white on a dark photo", body: `<div style="position:relative;height:200px">` + coloured("#123") + `<img alt="Room" style="position:absolute;inset:0;width:100%;height:100%;object-fit:cover"><h2 style="position:relative;color:#fff">Legible</h2></div>`, sure: true},
	{name: "white on a pale photo under a veil", body: `<style>div{position:relative;height:200px}div::after{content:"";position:absolute;inset:0;background:rgba(0,0,0,.7)}h2{position:relative;z-index:1;color:#fff}</style><div>` + coloured("#eee") + `<img alt="Room" style="position:absolute;inset:0;width:100%;height:100%;object-fit:cover"><h2>Legible</h2></div>`, unread: 1},
	{name: "white on a pale photo behind", body: `<div style="height:200px;background:url(` + drawnURL("eee", 400, 200) + `) center/cover"><h2 style="color:#fff">Not legible</h2></div>`, want: []string{"low-contrast"}},
	{name: "white on a pale photo behind a dark shade", body: `<div style="height:200px;background:linear-gradient(rgba(0,0,0,.8),rgba(0,0,0,.7)),url(` + drawnURL("eee", 400, 200) + `) center/cover"><h2 style="color:#fff">Legible</h2></div>`, sure: true},
	{name: "white on a dark photo behind, pale until it comes", body: `<div style="height:200px;background:#eee url(` + drawnURL("123", 400, 200) + `) center/cover"><h2 style="color:#fff">Legible</h2></div>`, sure: true},
	{name: "photo behind that is missing", body: `<div style="width:400px;height:200px;background:#eee url(nothing.jpg) center/cover"></div>`, want: []string{"image-missing"}, says: `"nothing.jpg"`},
	{name: "photo behind stretched", body: `<div style="width:500px;height:150px;background:url(` + photoURL + `) 0 0/100% 100%"></div>`, want: []string{"image-distorted"}, says: "background-size"},
	{name: "photo behind in a strip", body: `<div style="width:900px;height:120px;background:url(` + photoURL + `) center/cover"></div>`, want: []string{"image-cropped"}},
	{name: "photo behind in its shape", body: `<div style="width:300px;height:200px;background:url(` + photoURL + `) center/cover"></div>`},

	{name: "dark on a pale glass", body: `<header style="position:sticky;top:0;padding:20px;background:rgba(255,255,255,.92);backdrop-filter:blur(8px);color:#123">Legible</header>`, sure: true},
	{name: "white on a pale glass", body: `<header style="position:sticky;top:0;padding:20px;background:rgba(255,255,255,.92);backdrop-filter:blur(8px);color:#fff">Not legible</header>`, want: []string{"low-contrast"}, says: "at most"},
	{name: "on a glass nearly clear", body: `<header style="padding:20px;background:rgba(255,255,255,.1);backdrop-filter:blur(8px);color:#123">Who knows</header>`, unread: 1},
	{name: "dark on a faint pattern", body: `<div style="padding:20px;color:#123;background:linear-gradient(rgba(0,0,0,.04) 1px,transparent 1px) 0 0/100% 7px #fff">Legible</div>`, sure: true},
	{name: "dark on a pattern as dark", body: `<div style="padding:20px;color:#123;background:linear-gradient(#123,#123) 0 0/8px 8px no-repeat #fff">It depends on it</div>`, unread: 1},
	{name: "dark on a shade and a colour under it", body: `<div style="padding:20px;color:#123;background:radial-gradient(rgba(255,255,0,.2),transparent),#fff">Legible</div>`, sure: true},
	{name: "white on a pale photo and a colour under it", body: `<div style="height:200px;background:url(` + drawnURL("eee", 400, 200) + `) center/cover,#123"><h2 style="color:#fff">Not legible</h2></div>`, want: []string{"low-contrast"}},
	{name: "page too wide, not for what is out on the left", narrow: true, body: `<a href="#" style="position:absolute;left:-9999px">Go to the content</a><p style="width:200px;white-space:nowrap">A line of words that never goes on a new one and comes far out of the page</p>`, want: []string{"page-too-wide", "text-cut"}, says: "the words of this go past its side"},
	{name: "page too wide on the left, where one reads that way", narrow: true, body: `<script>document.documentElement.dir="rtl"</script><p>Texts</p><div style="width:600px;height:20px;background:#eee"></div>`, want: []string{"page-too-wide"}, says: "goes past its side"},

	{name: "drawing written in a style", body: `<style>.p{width:400px;height:200px;background-image:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" width="60" height="60"><path d="M0 0h30v30H0z" fill="%23ddd"/></svg>')}</style><div class=p></div>`},
	{name: "a word of its own in letters cut from a shade", body: `<h1 style="font-size:48px;background:linear-gradient(90deg,#0f172a,#334155);-webkit-background-clip:text;background-clip:text;color:transparent">Site <span style="color:#0f172a">faster</span></h1>`, want: []string{"letters-shaded"}},
	{name: "a title cut from a shade", body: `<h1 style="font-size:60px;background:linear-gradient(90deg,#4f46e5,#db2777);-webkit-background-clip:text;background-clip:text;color:transparent">Grow with us <em>every day</em></h1>`, want: []string{"letters-shaded", "title-dressed"}},
	{name: "a link cut from a shade", body: `<nav style="display:flex;gap:20px"><a href="#" style="font-weight:700;background:linear-gradient(90deg,#4f46e5,#db2777);-webkit-background-clip:text;background-clip:text;color:transparent">Discover it</a></nav>`, want: []string{"letters-shaded"}},
	{name: "photo darkened by what holds it", body: `<div style="position:relative;height:200px"><div style="position:absolute;inset:0;filter:brightness(.4)">` + coloured("#eee") + `<img alt="Room" style="width:100%;height:100%;object-fit:cover"></div><h2 style="position:relative;color:#fff">Legible</h2></div>`, unread: 1},
	{name: "photo behind a mask", body: `<div style="position:relative;height:200px;background:#123">` + coloured("#eee") + `<img alt="Room" style="position:absolute;inset:0;width:100%;height:100%;object-fit:cover;-webkit-mask-image:linear-gradient(90deg,transparent 60%,#000);mask-image:linear-gradient(90deg,transparent 60%,#000)"><h2 style="position:relative;color:#fff">Legible</h2></div>`, unread: 1},
	{name: "photo blended with a colour", body: `<div style="height:200px;background:#123 url(` + drawnURL("eee", 400, 200) + `) center/cover;background-blend-mode:multiply"><h2 style="color:#fff">Legible</h2></div>`, unread: 1},
	{name: "photo darkened by a shadow inside", body: `<div style="height:200px;background:url(` + drawnURL("eee", 400, 200) + `) center/cover;box-shadow:inset 0 0 0 2000px rgba(0,0,0,.6)"><h2 style="color:#fff">Legible</h2></div>`},
	{name: "pale on a card with a shadow", body: `<div style="filter:drop-shadow(0 4px 8px rgba(0,0,0,.2))"><p style="background:#fff;color:#ccc;box-shadow:inset 0 0 0 1px #000">Pallid</p></div>`, want: []string{"low-contrast"}},
	{name: "veil in the same place of a grid", body: `<style>.h{display:grid;height:200px;background:url(` + drawnURL("eee", 400, 200) + `) center/cover}.h>*,.h::before{grid-area:1/1}.h::before{content:"";background:rgba(0,0,0,.6)}h2{z-index:1;color:#fff}</style><div class=h><h2>Legible</h2></div>`},
	{name: "shade of many colours", body: `<div style="background:linear-gradient(90deg,#fff,#fefefe 5%,#fdfdfd 6%,#fcfcfc 7%,#fbfbfb 8%,#fafafa 9%,#f9f9f9 10%,#f8f8f8 11%,#f7f7f7 12%,#1e293b 20%,#0f172a);padding:40px 0 40px 500px;color:#fff">Legible</div>`, unread: 1},
	{name: "photo that stays as one scrolls", body: `<div style="height:200px;background:url(` + drawnURL("368", 1600, 900) + `) center/cover fixed"></div><div style="height:200px;background:url(` + drawnURL("368", 1280, 720) + `) 0 0/100% 100% fixed"></div>`},
	{name: "photo within the room of its box", body: `<div style="box-sizing:border-box;width:460px;height:360px;padding:100px 30px;background:url(` + drawnURL("368", 400, 160) + `) 0 0/100% 100% no-repeat content-box"></div>`},
	{name: "shade blended, shade moved away", body: `<div style="background:linear-gradient(#000,#000),#fff;background-blend-mode:screen;color:#123;padding:20px">Legible</div><div style="background:linear-gradient(#000,#000) 600px 0 no-repeat;color:#123;padding:20px;width:500px">Legible</div>`, unread: 2},
	{name: "colour put behind", body: `<style>body{background:#fff}</style><section style="position:relative;padding:40px;color:#fff"><div style="position:absolute;inset:0;background:#123;z-index:-1"></div><h2>Legible</h2></section>`, sure: true},
	{name: "pale colour put behind on a dark page", body: `<style>body{background:#123}</style><section style="position:relative;padding:40px;color:#fff"><div style="position:absolute;inset:0;background:#eee;z-index:-1"></div><h2>Not legible</h2></section>`, want: []string{"low-contrast"}},
	{name: "stretched among nothing", body: photo(400, 400) + `<img alt="The store" style="width:400px;height:200px;background-image:none,none;background-size:cover,cover">`, want: []string{"image-distorted"}},
	{name: "link with its sign before it", body: `<a href="#" style="display:inline-block;padding-left:24px;background:url(` + drawnURL("368", 16, 16) + `) 0 50% no-repeat;color:#123">Get the price list</a>`},
	{name: "icon turned out of its place", body: `<button aria-label=a style="` + round + `;padding-left:12px"><svg viewBox="0 0 24 24" width="20" height="20" style="transform:rotate(180deg)"><path d="M4 4h16v16H4z" fill="currentColor"/></svg></button>`, want: []string{"icon-off-centre"}, says: "to the right"},
	{name: "icon made larger", body: `<button aria-label=a style="` + round + `;transform:scale(1.1)"><svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" style="transform:scale(1.2)"><path d="M9 6l6 6-6 6"/></svg></button>`},
	{name: "icon of dashes out of its place", body: `<button aria-label=a style="` + round + `;padding-left:12px"><svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9" stroke-dasharray="4 2"/></svg></button>`, want: []string{"icon-off-centre"}},
	{name: "photo missing before a box", body: `<style>.h{position:relative;height:300px}.h::before{content:"";position:absolute;inset:0;background:url(img/hero.jpg) center/cover}</style><div class=h></div>`, want: []string{"image-missing"}, says: `"hero.jpg"`},
	{name: "photo missing before a box that is not shown", body: `<style>.h::before{content:"";position:absolute;inset:0;background:url(img/hero.jpg)}</style><div class=h hidden></div>`},
	{name: "photo stretched by its measures", body: `<div style="width:600px;height:200px;background:url(` + photoURL + `) 0 0/600px 200px no-repeat"></div>`, want: []string{"image-distorted"}},
	{name: "photo large in its shape", body: `<div style="width:200px;height:200px;background:url(` + photoURL + `) 0 0/300px 200px no-repeat"></div>`},
	{name: "white on a pale picture laid again", body: `<div style="padding:40px;background:url(` + drawnURL("eee", 40, 40) + `) 0 0/40px 40px;color:#fff">Not legible</div>`, want: []string{"low-contrast"}},
	{name: "dark on a pale picture laid again", body: `<div style="padding:40px;background:url(` + drawnURL("eee", 40, 40) + `) 7px 3px/40px 40px;color:#123">Legible</div>`, sure: true},
	{name: "dark beside a dark photo laid once", body: `<div style="padding:40px 40px 40px 300px;background:#fff url(` + drawnURL("123", 200, 100) + `) 0 0/200px 100px no-repeat;color:#123">Legible</div>`, sure: true},
	{name: "photo cut to a shape beside its title", body: `<div style="position:relative;height:300px;background:#0b1020">` + coloured("#eee") + `<img alt="Room" style="position:absolute;inset:0;width:100%;height:100%;object-fit:cover;clip-path:polygon(60% 0,100% 0,100% 100%,50% 100%)"><h1 style="position:relative;color:#fff">Legible</h1></div>`},
	{name: "icon turned in its place", body: `<button aria-label=a style="` + round + `"><svg viewBox="0 0 24 24" width="20" height="20" style="transform:rotate(45deg)"><path d="M2 2h8v8H2z" fill="currentColor"/><path d="M14 14h8v8h-8z" fill="currentColor"/></svg></button>`},
	{name: "icon of dashes without end", body: `<button aria-label=a style="` + round + `"><svg viewBox="0 0 24 24" width="20" height="20" stroke="currentColor"><path d="M0 12H200000" stroke-dasharray="1 1"/></svg></button><p style="color:#ccc">pallid</p>`, want: []string{"low-contrast"}},
	{name: "wide table after what is cut in a box with a shadow", narrow: true, body: `<div style="overflow:hidden;filter:drop-shadow(0 0 1px #000);height:90px"><div id=blob style="position:absolute;left:300px;width:300px;height:80px"></div></div><div id=pricing style="width:700px;height:20px"></div>`, want: []string{"page-too-wide"}, says: "id=pricing"},
	{name: "wide table after a panel out of the window", narrow: true, body: `<div style="position:fixed;left:100%;width:300px;height:90px"></div><div id=pricing style="width:700px;height:20px"></div>`, want: []string{"page-too-wide"}, says: "id=pricing"},
	{name: "wide table after a box that paints within", narrow: true, body: `<div style="contain:paint;height:40px"><div style="width:900px;height:20px"></div></div><div id=pricing style="width:700px;height:20px"></div>`, want: []string{"page-too-wide"}, says: "id=pricing"},
	{name: "small print", body: `<p style="font-size:10px">` + paragraph + `</p>`, want: []string{"text-small"}},
	{name: "small label", body: `<p style="font-size:11px">Latest</p><p>` + paragraph + `</p>`},
	{name: "lines across the page", body: `<p>` + paragraph + paragraph + paragraph + `</p>`, want: []string{"line-long"}},
	{name: "lines of a column", body: `<p style="max-width:65ch">` + paragraph + paragraph + `</p>`},
	{name: "lines of Chinese across the page", body: `<p lang=zh>` + strings.Repeat("这是一个很长的段落用来测试每行的字数是否合适", 14) + `</p>`, want: []string{"line-long"}},
	{name: "lines of Chinese in a column", body: `<p lang=zh style="max-width:36em">` + strings.Repeat("这是一个很长的段落用来测试每行的字数是否合适", 14) + `</p>`},
	{name: "lines close to each other", body: `<p style="max-width:60ch;line-height:1.1">` + paragraph + `</p>`, want: []string{"lines-tight"}},
	{name: "title of close lines", body: `<h1 style="max-width:9em;font-size:44px;line-height:1.05">A house by the sea for those who truly love silence and light</h1>`},
	{name: "paragraph in capitals", body: `<p style="max-width:60ch;text-transform:uppercase">` + paragraph + `</p>`, want: []string{"text-capitals"}},
	{name: "label in capitals", body: `<p style="text-transform:uppercase">Since 1987 in Elm St</p>`},
	{name: "field that makes a phone draw nearer", narrow: true, body: `<input aria-label="Email" style="font-size:14px;padding:12px">`, want: []string{"field-small"}, says: `"Email" is written at 14 px`},
	{name: "field of a phone", narrow: true, body: `<input aria-label="Email" style="font-size:16px;padding:12px">`},
	{name: "small field of a desk", body: `<input aria-label="Email" style="font-size:14px;padding:12px">`},
	{name: "Japanese with a word in capitals", body: `<p lang=ja style="max-width:30em">` + strings.Repeat("このページはHTMLとCSSで書かれています。", 9) + `</p>`},
	{name: "Arabic with a word in capitals", body: `<p dir=rtl lang=ar style="max-width:60ch">` + strings.Repeat("هذه الصفحة مكتوبة بلغة HTML منذ سنوات ", 6) + `</p>`},
	{name: "Japanese put in capitals", body: `<p lang=ja style="max-width:30em;text-transform:uppercase">` + strings.Repeat("このページは美しいです。", 14) + `</p>`},
	{name: "numbers and codes", body: `<p style="max-width:50ch">` + strings.Repeat("IT60 1234 5678 9012 3456 EUR ", 9) + `</p>`},
	{name: "small label on more lines of the file", body: `<p style="font-size:11px">Ore` + "\n" + strings.Repeat(" ", 60) + `9-18</p><p style="text-transform:uppercase">Open today` + "\n" + strings.Repeat(" ", 90) + `from nine</p>`},
	{name: "lines held apart by their paragraph", body: `<p style="line-height:1.6;max-width:40ch">See <a href="#" style="line-height:1">` + paragraph + `</a></p>`},
	{name: "lines no nearer than the letters are tall", body: `<p style="max-width:40ch">See <a href="#" style="line-height:1">` + paragraph + `</a></p>`},
	{name: "small title of close lines", body: `<h3 style="max-width:12em;font-size:22px;line-height:1.1">A house by the sea for those who truly love silence and light</h3>`},
	{name: "close lines of which two are seen", body: `<p style="width:300px;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden;line-height:1.1">` + paragraph + `</p>`},
	{name: "code", body: `<pre style="overflow:auto;line-height:1.1"><code>` + strings.Repeat(strings.Repeat("func main() ", 11)+"\n", 5) + `</code></pre>`},
	{name: "words around wide fields", body: `<p>` + strings.Repeat(`Da <input aria-label=a style="width:900px"> euro<br>`, 4) + `</p>`},
	{name: "letters a little apart, in percent", body: `<p style="letter-spacing:2%">` + paragraph + `</p>`},
	{name: "two justified parts in a box", body: `<div style="width:240px;text-align:justify">` + paragraph + `<br><br>` + paragraph + `</div>`, want: []string{"text-justified"}},
	{name: "loose lines in a justified box", body: `<div style="text-align:justify;width:300px">Dear friends,<div>the shop is closed on Monday.</div>We open again on Tuesday.<div>See you soon,</div>The bakers</div>`},
	{name: "titles over a text seen through", body: `<style>body{background:#121212;color:#fff}h1,h2{font-size:18px;font-weight:500}p{color:rgba(255,255,255,.6)}</style><h1>Bread of the day</h1><p>` + paragraph + `</p><h2>Flours</h2><p>` + paragraph + `</p>`},
	{name: "titles over a text seen through, on a shade", body: `<style>body{background:linear-gradient(#0b1020,#1a1035);color:#fff}h1,h2{font-size:18px;font-weight:500}p{color:rgba(255,255,255,.65)}</style><h1>Bread of the day</h1><p>` + paragraph + `</p><h2>Flours</h2><p>` + paragraph + `</p>`},
	{name: "a justified address", body: `<footer style="text-align:justify;width:300px">Rinaldi Bakery<br><span>Elm Road 12</span><br>Leeds<br>Britain</footer>`},
	{name: "a title with words that take turns", body: `<h1 style="font-size:64px;line-height:70px">Bread for <span style="display:inline-block;height:70px;overflow:hidden;vertical-align:top">` + strings.Repeat(`<span style="display:block">everyone</span>`, 7) + `</span></h1>`},
	{name: "Arabic with its vowels in a column", body: `<p dir=rtl lang=ar style="max-width:65ch">` + strings.Repeat("هَذِهِ الصَّفْحَةُ مَكْتُوبَةٌ بِلُغَةٍ جَمِيلَةٍ مُنْذُ سَنَوَاتٍ ", 9) + `</p>`},
	{name: "Korean across the page", body: `<p lang=ko>` + strings.Repeat("이것은 한 줄에 몇 글자가 있는지 알아보기 위한 긴 문단입니다 ", 12) + `</p>`, want: []string{"line-long"}},
	{name: "large lines of a column", body: `<p style="width:36ch;transform:scale(2);transform-origin:0 0">` + paragraph + paragraph + `</p>`},
	{name: "notes that are links", body: `<p>A text<sup style="font-size:.6em"><a href="#">1</a></sup> e<span style="vertical-align:super;font-size:9px">2</span></p>`},
	{name: "long lines, each word by itself", body: `<p>` + split(paragraph+paragraph+paragraph, `<span>`) + `</p>`, want: []string{"line-long"}},
	{name: "long lines, each word in a box", body: `<p>` + split(paragraph+paragraph+paragraph, `<span style="display:inline-block">`) + `</p>`, want: []string{"line-long"}},
	{name: "long lines, each word in a box, some with a hyphen", body: `<p style="width:1100px">` + split(strings.Repeat("semi-automatic well-done ", 30), `<span>`) + `</p>`, want: []string{"line-long"}},
	{name: "long lines, each word in a box with its space", body: `<p>` + strings.ReplaceAll(split(paragraph+paragraph+paragraph, `<span style="display:inline-block">`), "</span> ", "&nbsp;</span>") + `</p>`, want: []string{"line-long"}},
	{name: "long lines, each word by itself and one in bold", body: `<p>` + strings.Replace(split(strings.Repeat(paragraph, 4), `<span>`), "<span>look at</span>", "<b>look at</b>", 1) + `</p>`, want: []string{"line-long"}},
	{name: "small names set apart a little", body: `<div style="font-size:11px;width:300px;text-transform:uppercase">` + strings.Repeat(`<span style="display:inline-block;margin-right:8px">Loaf</span>`, 40) + `</div>`},
	{name: "small names in a list", body: `<ul style="font-size:11px;width:300px">` + strings.Repeat(`<li style="display:inline">#loaf</li> `, 40) + `</ul>`},
	{name: "capitals, each word by itself and one not", body: `<p style="max-width:50ch">` + split(strings.ToUpper(paragraph)+"and no more", `<span>`) + `</p>`},
	{name: "long lines, each a box", body: each(`<div>`, `</div>`, long, goes, goes, "and no more."), want: []string{"line-long"}},
	{name: "long lines, each a box of words", body: each(`<div>`, `</div>`, split(long, `<span style="display:inline-block">`), split(goes, `<span style="display:inline-block">`), split(goes+".", `<span style="display:inline-block">`)), want: []string{"line-long"}},
	{name: "long lines, each a box in a mask", body: each(`<div style="overflow:hidden"><div>`, `</div></div>`, cut...), want: []string{"line-long"}},
	{name: "long lines, each a span in a mask", body: `<p>` + each(`<span style="display:block;overflow:hidden"><span style="display:block">`, `</span></span>`, cut...) + `</p>`, want: []string{"line-long"}},
	{name: "long lines, each a box, one with a word in bold", body: each(`<div>`, `</div>`, long, "and a <b>line</b>"+goes[len("and a line"):], goes+"."), want: []string{"line-long"}},
	{name: "long lines, each a box, after a short one", body: each(`<div>`, `</div>`, long, "and no more.", long, goes, goes+"."), want: []string{"line-long"}},
	{name: "lines long and short, each a box", body: each(`<div>`, `</div>`, long, "and short one", goes, "short again too", goes, "and no more.")},
	{name: "lines of a column, each a box of letters", body: each(`<div>`, `</div>`, letters(short), letters("e "+short), letters("e "+short+"."))},
	{name: "lines of a column, each a box", body: each(`<div>`, `</div>`, short, "e "+short, "e "+short, "e "+short+".")},
	{name: "two long lines, each a box", body: each(`<div>`, `</div>`, long, goes+".")},
	{name: "long items of a list", body: `<ul>` + each(`<li>`, `</li>`, cut...) + `</ul>`},
	{name: "long paragraphs with no room between", body: each(`<p style="margin:0">`, `</p>`, cut...)},
	{name: "sentences, each a box", body: each(`<div>`, `</div>`, long+".", goes+".", goes+".", goes+".")},
	{name: "names, each a box", body: each(`<div>`, `</div>`, long, long, long, long+".")},
	{name: "messages with no capitals, each a box", body: each(`<div>`, `</div>`, goes, goes, goes, goes)},
	{name: "messages with no full stop, each a box", body: each(`<div>`, `</div>`, long, goes, goes, goes)},
	{name: "messages with no capital but a full stop, each a box", body: each(`<div>`, `</div>`, goes, goes, goes, goes+".")},
	{name: "changes, each a box", body: each(`<div>`, `</div>`, "Fix: "+goes, "feat: "+goes, "fix(ui): "+goes, "chore: "+goes+".")},
	{name: "addresses, each a box", body: each(`<div>`, `</div>`, long, "https://example.com/"+strings.Repeat("webpage-", 15), "https://example.com/"+strings.Repeat("webpage-", 15), "https://example.com/"+strings.Repeat("webpage-", 15)+".")},
	{name: "items in Arabic, each a box", body: `<div dir=rtl>` + each(`<div>`, `</div>`, strings.Repeat("هذه الصفحة مكتوبة بلغة جميلة ", 5), strings.Repeat("هذه الصفحة مكتوبة بلغة جميلة ", 5), strings.Repeat("هذه الصفحة مكتوبة بلغة جميلة ", 5)+".") + `</div>`},
	{name: "items in Chinese, each a box", body: each(`<div>`, `</div>`, chinese, chinese, chinese+"。")},
	{name: "boxes that begin with a dot", body: each(`<div>`, `</div>`, "• "+long, "• "+goes, "• "+goes, "• "+goes+".")},
	{name: "links, each a box", body: each(`<div><a href="#" style="line-height:30px">`, `</a></div>`, cut...)},
	{name: "questions, each a box", body: each(`<div><button style="all:unset;line-height:30px">`, `</button></div>`, cut...)},
	{name: "boxes with something between", body: each(`<div>`, `</div><hr style="margin:0;border:0">`, cut...)},
	{name: "boxes of cells", body: each(`<div><span style="display:inline-block;width:600px">`, `</span><span style="display:inline-block;width:560px">and the second cell goes on by itself as far as its end</span></div>`, "A cell that goes on by itself as far as its very end", "and a cell that goes on by itself as far as its end", "and a cell that goes on by itself as far as its end") + `<div>and no more</div>`},
	{name: "boxes of two sizes", body: `<div style="font-size:16px">` + long + `</div><div style="font-size:15px">` + goes + `</div><div style="font-size:16px">` + goes + `.</div>`},
	{name: "boxes cut at their side", body: `<div style="width:300px">` + each(`<div style="white-space:nowrap;overflow:hidden;text-overflow:ellipsis">`, `</div>`, cut...) + `</div>`},
	{name: "boxes in a column with room between", body: `<div style="display:flex;flex-direction:column;gap:12px">` + each(`<div>`, `</div>`, cut...) + `</div>`},
	{name: "boxes with a line under", body: each(`<div style="border-bottom:1px solid #ccc">`, `</div>`, cut...)},
	{name: "boxes with a ground", body: each(`<div style="background:#eee">`, `</div>`, cut...)},
	{name: "boxes with room", body: each(`<div style="padding:4px 0">`, `</div>`, cut...)},
	{name: "boxes set apart", body: each(`<div style="margin:3px 0">`, `</div>`, cut...)},
	{name: "boxes that are items", body: each(`<div role=listitem>`, `</div>`, cut...)},
	{name: "boxes of code", body: each(`<div style="font-family:monospace">`, `</div>`, cut...)},
	{name: "boxes that are cells", body: each(`<div style="display:table">`, `</div>`, cut...)},
	{name: "boxes with their spaces", body: each(`<div style="white-space:pre">`, `</div>`, cut...)},
	{name: "a text cut in words nobody hears", body: `<p style="color:#ddd" aria-label="` + short + `">` + split(short, `<span aria-hidden="true">`) + `</p>`, want: []string{"low-contrast"}},
	{name: "a text cut in letters nobody hears", body: `<p style="color:#ddd" aria-label="` + short + `">` + letters(short, "aria-hidden=true") + `</p>`, want: []string{"low-contrast"}},
	{name: "a text cut in letters in one nobody hears", body: `<p style="color:#ddd" aria-label="` + short + `"><span aria-hidden=true>` + letters(short) + `</span></p>`, want: []string{"low-contrast"}},
	{name: "a text cut in letters in words nobody hears", body: `<p style="color:#ddd" aria-label="Titles"><span aria-hidden=true>` + letters("Titles", "aria-hidden=true") + `</span></p>`, want: []string{"low-contrast"}},
	{name: "a text of one line nobody hears", body: `<p style="color:#ddd" aria-label="Short title"><span aria-hidden=true>Short title</span></p>`, want: []string{"low-contrast"}},
	{name: "a text cut in lines nobody hears", body: `<p aria-label="` + strings.Join(cut, " ") + `">` + each(`<span style="display:block" aria-hidden=true>`, `</span>`, cut...) + `</p>`, want: []string{"line-long"}},
	{name: "a text in Chinese cut in lines nobody hears", body: `<p aria-label="` + strings.Repeat(chinese, 3) + `">` + each(`<span style="display:block" aria-hidden=true>`, `</span>`, chinese, chinese, chinese) + `</p>`, want: []string{"line-long"}},
	{name: "words nobody hears in what has another name", body: `<p style="color:#ddd" aria-label="A house by the sea, with a name as long as the words that are written inside of it">` + split(short, `<span aria-hidden="true">`) + `</p>`},
	{name: "words nobody hears in more that nobody hears", body: `<div aria-hidden=true><p style="color:#ddd" aria-label="` + short + `">` + split(short, `<span aria-hidden="true">`) + `</p></div>`},
	{name: "points, each a box", body: each(`<div>`, `</div>`, long, "a) "+goes, "b) "+goes, "c) "+goes+".")},
	{name: "changes that break, each a box", body: each(`<div>`, `</div>`, long, "feat!: "+goes, "refactor(api)!: "+goes, "fix(ui): "+goes+".")},
	{name: "a log of all sorts, each a box", body: each(`<div>`, `</div>`, long, goes, long, goes, long+".")},
	{name: "a text of small letters cut in letters nobody hears", body: `<p style="color:#ddd" aria-label="home">` + letters("home", "aria-hidden=true") + `</p>`, want: []string{"low-contrast"}},
	{name: "words of a link nobody hears", body: `<a href="#" style="color:#ddd;line-height:30px" aria-label="Discover it"><span aria-hidden=true>Discover it</span></a>`, want: []string{"low-contrast"}},
	{name: "a small field nobody hears in what has no name", narrow: true, body: `<div aria-label=""><div aria-hidden=true><input style="font-size:13px;padding:12px"></div></div>`},
	{name: "a small field nobody hears by a text cut in words", narrow: true, body: `<div aria-label="one two"><span aria-hidden=true>one</span> <span aria-hidden=true>two <input style="font-size:13px;padding:12px"></span></div>`},
	{name: "an icon of two words nobody hears", body: `<div aria-label="arrow-right"><i aria-hidden=true style="color:#ddd">arrow-right</i></div>`},
	{name: "a button by its word nobody hears", body: `<button aria-label="Close" style="padding:12px 16px"><span aria-hidden=true style="color:#ddd">Close</span></button>`},
	{name: "a sign alone nobody hears", body: `<div aria-label="×"><span aria-hidden=true style="color:#ddd">×</span></div>`},
	{name: "a piece with a name of its own nobody hears", body: `<p><span aria-hidden=true aria-label="A house" style="color:#ddd">A house</span></p>`},
	{name: "an arrow nobody hears", body: `<a href="#" aria-label="Read it all →" style="line-height:30px">Read it all <span aria-hidden=true style="color:#ddd">→</span></a>`},
	{name: "a sign between names nobody hears", body: `<div aria-label="Reeds x Greens">Reeds <span aria-hidden=true style="color:#ddd">x</span> Greens</div>`},
	{name: "an icon by its name nobody hears", body: `<button aria-label="home Home" style="padding:12px 16px"><span aria-hidden=true style="color:#ddd">home</span> Home</button>`},
	{name: "an icon alone nobody hears", body: `<button aria-label="close" style="padding:12px 16px"><span aria-hidden=true style="color:#ddd">close</span></button>`},
	{name: "a cross alone nobody hears", body: `<button aria-label="×" style="padding:12px 16px"><span aria-hidden=true style="color:#ddd">×</span></button>`},
	{name: "an icon that is no button nobody hears", body: `<div aria-label="home_app"><span aria-hidden=true style="color:#ddd">home_app</span></div>`},
	{name: "long lines, each letter by itself", body: `<p>` + letters(paragraph+paragraph+paragraph) + `</p>`, want: []string{"line-long"}},
	{name: "long lines, each letter by itself and some drawn as one", body: `<p style="font-family:'DejaVu Sans',sans-serif">` + letters(paragraph+paragraph+paragraph) + `</p>`, want: []string{"line-long"}},
	{name: "a column, a space of no width after each word", body: `<p style="font-family:'DejaVu Sans',sans-serif;max-width:72ch">` + strings.ReplaceAll(split(paragraph+paragraph, `<span>`), "</span>", "</span><span>&#8203;</span>") + `</p>`},
	{name: "long lines read from the right, each letter by itself", body: `<p dir=rtl>` + letters(strings.Repeat("السلام لاعب الأولاد هذه الصفحة مكتوبة بلغة جميلة ", 14)) + `</p>`, want: []string{"line-long"}},
	{name: "close lines, each word in a box", body: `<p style="max-width:40ch;line-height:1.05">` + split(paragraph, `<span style="display:inline-block">`) + `</p>`, want: []string{"lines-tight"}},
	{name: "small text, each word by itself", body: `<p style="max-width:50ch;font-size:11px">` + split(paragraph, `<span>`) + `</p>`, want: []string{"text-small"}},
	{name: "capitals, each word by itself", body: `<p style="max-width:50ch;text-transform:uppercase">` + split(paragraph, `<span>`) + `</p>`, want: []string{"text-capitals"}},
	{name: "a column, each word in a box", body: `<p style="max-width:60ch;line-height:1.5">` + split(paragraph, `<span style="display:inline-block;line-height:1">`) + `</p>`},
	{name: "a column, each letter by itself", body: `<p style="max-width:60ch;line-height:1.5">` + letters(paragraph) + `</p>`},
	{name: "a small title, each word in a box", body: `<h3 style="max-width:12em;font-size:22px;line-height:1.1">` + split("A house by the sea for those who truly love silence and light", `<span style="display:inline-block">`) + `</h3>`},
	{name: "a menu in capitals", body: `<nav style="font-size:11px;text-transform:uppercase;line-height:2.6">` + strings.Repeat(`<a href="#" style="display:inline-block">Documentation</a> `, 30) + `</nav>`},
	{name: "labels in capitals", body: `<div style="font-size:11px;text-transform:uppercase;line-height:1.1">` + strings.Repeat(`<span style="display:inline-block;padding:4px 8px;background:#eee">Handicrafts</span> `, 40) + `</div>`},
	{name: "columns of words", body: strings.Repeat(`<li style="display:inline-block;width:32%">Breakfast too</li>`, 12)},
	{name: "columns of capitals", body: `<div style="text-transform:uppercase;text-align:center;width:900px">` + strings.Repeat(`<b style="display:inline-block;width:24%">Breakfast</b>`, 20) + `</div>`},
	{name: "small labels of fields", body: `<div style="font-size:11px;width:300px">` + strings.Repeat(`<label>Surname</label> <input aria-label=a style="width:120px;padding:8px"><br>`, 6) + `</div>`},
	{name: "capitals of fields", body: `<div style="text-transform:uppercase;width:300px">` + strings.Repeat(`<label style="display:inline-block">Company names</label> <input aria-label=a style="width:20px;padding:8px"> `, 12) + `</div>`},
	{name: "small labels on a shade", body: `<div style="font-size:11px;width:300px">` + strings.Repeat(`<span style="display:inline-block;background:linear-gradient(#eee,#ddd)">Handicrafts</span> `, 20) + `</div>`},
	{name: "small labels with a shadow", body: `<div style="font-size:11px;width:300px">` + strings.Repeat(`<span style="display:inline-block;box-shadow:0 0 2px #000">Handicrafts</span> `, 20) + `</div>`},
	{name: "small names of two words", body: `<div style="font-size:11px;width:300px">` + strings.Repeat(`<span style="display:inline-block">Warm bread</span> `, 30) + `</div>`},
	{name: "small names with a dot between", body: `<div style="font-size:11px;width:300px">` + strings.Repeat(`<span>Loaf</span><svg width=6 height=6></svg>`, 50) + `</div>`},
	{name: "small names one under the other", body: `<div style="font-size:11px">` + strings.Repeat(`<span>Loaf</span><br>`, 12) + `</div>`},
	{name: "small names on two lines", body: `<div style="font-size:11px;width:260px">` + strings.Repeat(`<span>Loaf</span> `, 11) + `</div>`},
	{name: "where one is", body: `<div style="font-size:11px;width:300px">` + strings.Repeat(`<li style="display:inline">Collection</li> / `, 30) + `</div>`},
	{name: "a small menu of links", body: `<nav style="font-size:11px;width:300px;line-height:3">` + strings.Repeat(`<a href="#">Documentation</a> `, 20) + `</nav>`},
	{name: "long lines read from the right, each word by itself", body: `<p dir=rtl>` + split(strings.Repeat("هذه الصفحة مكتوبة بلغة جميلة منذ سنوات ", 12), `<span>`) + `</p>`, want: []string{"line-long"}},
	{name: "names set apart", body: `<div style="font-size:11px;text-transform:uppercase;line-height:1.1">` + strings.Repeat(`<span style="display:inline-block;margin-right:24px">Handicrafts</span> `, 40) + `</div>`},
	{name: "small letters in what is written in", narrow: true, body: `<div contenteditable aria-label="Note" style="font-size:13px;padding:12px">Write</div><div contenteditable=false style="font-size:13px">Bed 1</div>`, want: []string{"field-small"}},
	{name: "a card's title of close lines", body: `<h3 style="font-size:20px;line-height:1.15;width:200px"><a href="#" style="display:block">A house by the sea for those who truly love silence and light</a></h3>`},
	{name: "a paragraph of which two lines are seen", body: `<div style="width:300px;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden;line-height:1.1"><p style="margin:0">` + paragraph + `</p></div>`},
	{name: "code that wraps", body: `<pre style="white-space:pre-wrap;line-height:1.1">` + strings.Repeat(strings.Repeat("func main() ", 11)+"\n", 5) + `</pre>`},
	{name: "an address", body: `<address style="line-height:1.1">Elm Road 1<br>LS1 Leeds<br>Britain</address>`},
	{name: "small fields clipped away", narrow: true, body: `<style>input{font-size:13px;padding:12px}</style><div style="clip-path:inset(50%);width:200px;height:50px"><input></div><div style="position:absolute;clip:rect(0 0 0 0);width:200px;height:50px"><input></div><div style="position:absolute;left:-380px"><input tabindex=-1></div><div aria-hidden=true><input></div>`},
	{name: "a field in a box cut aslant", narrow: true, body: `<section style="clip-path:polygon(0 0,100% 0,100% 95%,0 100%);padding:30px"><input aria-label=Email style="font-size:13px;padding:12px"></section>`, want: []string{"field-small"}},
	{name: "a field of a menu beside the page", narrow: true, body: `<div style="position:fixed;left:-300px;width:280px"><input aria-label=Seek style="font-size:13px;padding:12px"></div>`, want: []string{"field-small"}},
	{name: "small words that cannot be made large", body: `<p>A plain text <span style="font-size:8px;transform:scale(2)">Small writing that is still small</span></p>`, want: []string{"text-small"}},
	{name: "a number on a dot", body: `<span style="display:inline-block;font-size:9px;background:#c00;color:#fff;padding:3px 6px">3</span>`},
	{name: "small letters of a stamp", body: `<div style="width:90px;height:90px;transform:rotate(-12deg)"><span style="font-size:9px">in Leeds</span></div>`, want: []string{"text-small"}},
	{name: "small letters made large", body: `<p style="width:30em;font-size:9px;transform:scale(2);transform-origin:0 0">Some words that are seen large</p>`},
	{name: "small password", narrow: true, body: `<input type=password aria-label="Token" style="font-size:13px;padding:12px">`, want: []string{"field-small"}},
	{name: "small fields nobody writes in", narrow: true, body: `<style>input{font-size:13px;padding:12px}</style><input style="visibility:hidden"><input style="position:absolute;left:-9999px"><div style="height:0;overflow:hidden"><input></div><input readonly value="Coding">`},
	{name: "small field of a menu that slides in", narrow: true, body: `<div style="position:absolute;left:0;width:300px;transform:translateX(-100%)"><input aria-label="Seek" style="font-size:13px;padding:12px"></div>`, want: []string{"field-small"}},
	{name: "text to be looked at", body: `<div style="background:linear-gradient(90deg,#000,#fff);padding:20px;color:#777">Here, not there</div>`, unread: 1, says: `"Here, not there" at x 36, y 28`},

	{name: "a card whose words touch its sides", body: `<div style="width:300px;background:#eee;padding:20px 2px">` + paragraph + `</div>`, want: []string{"box-padding"}, says: "has 2 px on its"},
	{name: "a card with an outline, whose words touch it above", body: `<div style="width:300px;border:1px solid #999;padding:0 20px">` + paragraph + `</div>`, want: []string{"box-padding"}, says: "px above between"},
	{name: "a card with room", body: `<div style="width:300px;background:#eee;padding:16px"><p style="margin:0">` + paragraph + `</p></div>`},
	{name: "a table", body: `<table style="border-collapse:collapse">` + strings.Repeat(`<tr><td style="border:1px solid #999;padding:8px 12px">An item of the list, written out in full</td><td style="border:1px solid #999;padding:8px 12px">12 euro</td></tr>`, 3) + `</table>`},
	{name: "a page without sides", body: `<div style="margin:0 -16px"><p>` + paragraph + `</p></div>`, want: []string{"text-at-edge"}, says: "begins 0 px"},
	{name: "a page without sides on a phone", narrow: true, body: `<div style="margin:0 -16px"><p>` + paragraph + `</p></div>`, want: []string{"text-at-edge"}},
	{name: "a row of cards from the side", narrow: true, body: `<div style="margin:0 -16px;display:flex;gap:12px;overflow-x:auto">` + strings.Repeat(`<div style="flex:none;width:240px;height:120px;background:#eee">One</div>`, 3) + `</div>`, want: []string{"cards-at-edge"}},
	{name: "a row of cards with room", narrow: true, body: `<div style="margin:0 -16px;padding:0 16px;display:flex;gap:12px;overflow-x:auto">` + strings.Repeat(`<div style="flex:none;width:240px;height:120px;background:#eee">One</div>`, 3) + `</div>`},
	{name: "titles near what is before them", body: strings.Repeat(`<h2 style="margin:8px 0 48px">A title</h2><p style="margin:0">`+paragraph+`</p>`, 3), want: []string{"title-adrift"}, says: "and 1 more like it"},
	{name: "names that end their card", body: strings.Repeat(`<div style="border:1px solid #999;padding:28px"><p style="margin:0 0 12px">`+paragraph+`</p><h4 style="margin:0">Maria Reeds</h4></div>`, 3)},
	{name: "titles over a drawing", body: strings.Repeat(`<h2 style="margin:32px 0 12px">A title</h2><svg width=300 height=80><rect width=300 height=80 fill="#357"/></svg><p style="margin:12px 0 0">`+paragraph+`</p>`, 3)},
	{name: "titles with a rule under", body: strings.Repeat(`<h2 style="margin:40px 0 12px">A title</h2><hr style="margin:0 0 40px"><p style="margin:0">`+paragraph+`</p>`, 3)},
	{name: "a group of fields", body: `<fieldset style="border:1px solid #999;padding:16px"><legend>Address for the delivery it</legend><p>` + paragraph + `</p></fieldset>`},
	{name: "cells in a part that scrolls", narrow: true, body: `<div style="margin:0 -16px;overflow-x:auto;display:grid;gap:1px;grid-template-columns:repeat(6,140px)">` + strings.Repeat(`<div style="height:70px;background:#eee"></div>`, 12) + `</div>`},
	{name: "a row of photos from the side", narrow: true, body: `<div style="margin:0 -16px;display:flex;gap:12px;overflow-x:auto">` + strings.Repeat(`<video style="flex:none;width:240px;height:120px"></video>`, 3) + `</div>`, want: []string{"cards-at-edge"}},
	{name: "titles near what they are of", body: strings.Repeat(`<h2 style="margin:48px 0 12px">A title</h2><p style="margin:0">`+paragraph+`</p>`, 3)},

	{name: "a title that skips one", body: `<h1>Loaf</h1><h2>Flours</h2><h4>Hard wheat</h4><p>` + paragraph + `</p>`, want: []string{"title-skipped"}, says: "make it an h3"},
	{name: "a title that skips one only heard", body: `<h1>Loaf</h1><h2>Flours</h2><h3 style="position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0,0,0,0)">Type</h3><h4>Hard wheat</h4><p>` + paragraph + `</p>`},
	{name: "a title that skips one not there", body: `<h1>Loaf</h1><h2>Flours</h2><h3 hidden>Type</h3><h4>Hard wheat</h4><p>` + paragraph + `</p>`, want: []string{"title-skipped"}},
	{name: "a card in a card", body: `<div style="width:600px;padding:24px;border:1px solid #888"><p>Your plans</p><div style="border:1px solid #888;padding:20px"><p>Base</p><p>12 euros a month</p></div></div>`, want: []string{"cards-nested"}},
	{name: "a word said three times", body: `<div style="width:400px;padding:24px;background:#eee"><h2>On hold</h2><p><em>On hold</em></p><p>The course is now set <strong>On hold</strong> for you all.</p></div>`, want: []string{"text-repeated"}},
	{name: "a list of like words", body: `<ul style="width:400px;padding:24px;background:#eee">` + strings.Repeat(`<li>Available</li>`, 6) + `</ul>`},
	{name: "a button on two lines", body: `<button style="width:110px;padding:8px 16px">Book a new visit</button>`, want: []string{"button-wraps"}, says: "goes on"},
	{name: "a button with words only heard", body: `<style>.sr{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}</style><a href="#a" style="display:inline-block;padding:12px 20px;border:2px solid #222">Keep a seat<span class="sr"> for The first tram, 14 January</span></a>`},
	{name: "a card with words only heard", body: `<style>.sr{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}</style><div style="width:400px;padding:24px;background:#eee"><h2>On hold</h2><p><em>On hold</em></p><p class="sr">On hold</p></div>`},
	{name: "a button in a page that is all placed", body: `<style>body{overflow:hidden}</style><div style="position:absolute;inset:0"><button style="width:110px;padding:8px 16px">Book a new visit</button></div>`, want: []string{"button-wraps"}},
	{name: "a button that gets out of a box with no room", body: `<div style="height:0;overflow:hidden"><div style="position:absolute;top:40px;left:20px"><button style="width:110px;padding:8px 16px">Book a new visit</button></div></div>`, want: []string{"button-wraps"}},
	{name: "a button fixed in a box with no room", body: `<div style="height:0;overflow:hidden"><div style="position:fixed;top:40px;left:20px"><button style="width:110px;padding:8px 16px">Book a new visit</button></div></div>`, want: []string{"button-wraps"}},
	{name: "a button in a box cut at its sides alone", body: `<div style="height:0;overflow-x:clip"><button style="width:110px;padding:8px 16px">Book a new visit</button></div>`, want: []string{"button-wraps"}},
	{name: "a button in a box that is closed", body: `<div style="height:0;overflow:hidden"><button style="width:110px;padding:8px 16px">Book a new visit</button></div>`},
	{name: "a button whose words are cut to a shape", body: `<button style="width:110px;padding:8px 16px"><span style="display:block;clip-path:inset(0)">Book a new visit</span></button>`, want: []string{"button-wraps"}},
	{name: "a card with a label cut to a shape", body: `<div style="width:400px;padding:24px;background:#eee"><h2>On hold</h2><p><em>On hold</em></p><p style="clip-path:polygon(0 0,100% 0,95% 100%,0 100%)">On hold</p></div>`, want: []string{"text-repeated"}},
	{name: "a card with words far above the page", body: `<div style="width:400px;padding:24px;background:#eee"><h2>On hold</h2><p><em>On hold</em></p><p style="position:absolute;top:-9999px;width:60px">On hold</p></div>`},
	{name: "small field in a page that is all placed", narrow: true, body: `<style>body{overflow:hidden}</style><div style="position:absolute;inset:0"><input aria-label=Email style="font-size:13px;padding:12px"></div>`, want: []string{"field-small"}},
	{name: "buttons cut to nothing", body: `<button style="width:110px;padding:8px 16px;clip-path:inset(0 100% 0 0)">Book a new visit</button><button style="width:110px;padding:8px 16px;clip-path:inset(49.99%)">Book a new visit</button><button style="width:110px;padding:8px 16px;clip-path:ellipse(0 0)">Book a new visit</button><button style="width:110px;padding:8px 16px;clip-path:circle(0)">Book a new visit</button><button style="width:110px;padding:8px 16px;clip-path:polygon(0 0,0 0,0 0,0 0)">Book a new visit</button><button style="width:110px;padding:8px 16px;clip-path:polygon(0 0,100% 0,100% 0,0 0)">Book a new visit</button><button style="width:110px;padding:8px 16px;clip-path:rect(0 0 0 0)">Book a new visit</button><button style="width:110px;padding:8px 16px;clip-path:inset(50% round 4px)">Book a new visit</button>`},
	{name: "a button cut to inset 0", body: `<button style="width:110px;padding:8px 16px;clip-path:inset(60% 0 0 0)">Book a new visit</button>`, want: []string{"button-wraps"}},
	{name: "a button cut to inset 1", body: `<button style="width:110px;padding:8px 16px;clip-path:inset(0 40px 0 0)">Book a new visit</button>`, want: []string{"button-wraps"}},
	{name: "a button cut to circle 2", body: `<button style="width:110px;padding:8px 16px;clip-path:circle(at 0 0)">Book a new visit</button>`, want: []string{"button-wraps"}},
	{name: "a button cut to polygon 3", body: `<button style="width:110px;padding:8px 16px;clip-path:polygon(0 0,100% 0,95% 100%,0 100%)">Book a new visit</button>`, want: []string{"button-wraps"}},
	{name: "a button cut to inset 4", body: `<button style="width:110px;padding:8px 16px;clip-path:inset(0 round 8px)">Book a new visit</button>`, want: []string{"button-wraps"}},
	{name: "a button far up in what is scrolled", body: `<div id=s style="overflow:auto;height:400px;width:600px"><button style="width:110px;padding:8px 16px">Book a new visit</button><div style="height:1900px"></div></div><script>s.scrollTop=1500</script>`, want: []string{"button-wraps"}},
	{name: "a page that begins with a hole, and a link above it", body: `<a href="#m" style="position:absolute;top:-60px;left:0">Skip</a><div style="height:1500px"></div><p>` + paragraph + `</p>`, want: []string{"page-gap"}},
	{name: "a button on one line", body: `<button style="padding:8px 16px">Book a new visit</button>`},
	{name: "a button written on two lines", body: `<button style="padding:8px 16px">Book now<br>your visit</button>`},
	{name: "a title that is a picture", body: `<h1>Loaf</h1><h2><svg role="img" aria-label="Flours" width="90" height="20"><rect width="90" height="20"/></svg></h2><h3>Hard wheat</h3><p>` + paragraph + `</p>`},
	{name: "a closed menu over a bar", body: `<div style="position:fixed;inset:0 0 auto;height:50px;background:#def">Notice</div><div style="position:fixed;inset:0 0 auto;height:180px;background:#fed;visibility:hidden">Menu</div>`},
	{name: "a field and a taller button of the old kind", body: `<form style="display:flex;gap:8px;align-items:center"><input aria-label="Email" style="box-sizing:border-box;height:40px;border:1px solid #777"><input type="submit" value="Subscribe" style="height:56px;padding:0 20px"></form>`, want: []string{"field-uneven"}},
	{name: "a page with a hole in what holds it", body: `<main><p>` + paragraph + `</p><div style="height:1600px"></div><p>` + paragraph + `</p></main>`, want: []string{"page-gap"}},
	{name: "a scene that stays", body: `<p>` + paragraph + `</p><section style="height:2400px"><canvas style="position:sticky;top:0;height:600px;display:block"></canvas></section><p>` + paragraph + `</p>`},
	{name: "bars one over the other", body: `<div style="position:fixed;inset:0 0 auto;height:50px;background:#def">Notice</div><div style="position:fixed;inset:20px 0 auto;height:60px;background:#fed"></div>`, has: "bars-overlap"},
	{name: "a field and a taller button", body: `<form style="display:flex;gap:8px;align-items:center"><input aria-label="Email" style="box-sizing:border-box;height:40px;border:1px solid #777"><button style="height:56px;padding:0 20px">Subscribe</button></form>`, want: []string{"field-uneven"}},
	{name: "a field and a button alike", body: `<form style="display:flex;gap:8px"><input aria-label="Email" style="box-sizing:border-box;height:44px;border:1px solid #777"><button style="box-sizing:border-box;height:44px;padding:0 20px">Subscribe</button></form>`},
	{name: "a grey box where a photo was to be", body: `<div style="width:300px;height:200px;background:#ddd"></div>`, want: []string{"box-empty"}},
	{name: "a paragraph with its letters apart", body: `<p style="letter-spacing:.12em">` + paragraph + `</p>`, want: []string{"letters-apart"}},
	{name: "capitals with their letters apart", body: `<p style="letter-spacing:.18em">AUTUMN COLLECTION AND NEW ARRIVALS</p><p style="letter-spacing:.18em;text-transform:uppercase">Autumn collection and new arrivals</p><p style="letter-spacing:.1em">台風が近づいているときに気をつけることは何ですか？台風が近づいているときに</p>`},
	{name: "Arabic with its letters apart", body: `<p dir="rtl" style="letter-spacing:.03em">مرحبا بكم في المنصة الجديدة</p>`, want: []string{"letters-apart"}},
	{name: "letters one on the other", body: `<p style="letter-spacing:-.09em">Letters that are drawn so near that they touch.</p>`, want: []string{"letters-close"}},
	{name: "a large title drawn nearer", body: `<h1 style="font-size:64px;letter-spacing:-.05em">Letters drawn nearer</h1>`},
	{name: "a justified text in a thin column", body: `<p style="width:260px;text-align:justify">` + paragraph + `</p>`, want: []string{"text-justified"}},
	{name: "a justified text in a wide column", body: `<p style="width:560px;text-align:justify">` + paragraph + `</p>`},
	{name: "a justified text with hyphens", body: `<p lang="en" style="width:260px;text-align:justify;-webkit-hyphens:auto;hyphens:auto">` + paragraph + `</p>`},
	{name: "a title that takes the window", body: `<h1 style="font-size:128px;line-height:1.05;margin:0">Everything your whole team needs to launch quickly and rest at night</h1>`, want: []string{"title-too-large"}},
	{name: "titles as small as the text", body: `<style>h1,h2{font-weight:400}</style><h1 style="font-size:18px">Bread of the day</h1><p>` + paragraph + `</p><h2 style="font-size:17px">Flours</h2><p>` + paragraph + `</p>`, want: []string{"sizes-flat"}},
	{name: "titles as small as the text, under a menu", body: `<style>h1,h2{font-weight:400}</style><nav><a href="#" style="padding:8px">Home</a></nav><h1 style="font-size:18px">Bread of the day</h1><p>` + paragraph + `</p><h2 style="font-size:17px">Flours</h2><p>` + paragraph + `</p>`, want: []string{"sizes-flat"}},
	{name: "titles as small as the text, in bold", body: `<h1 style="font-size:18px">Bread of the day</h1><p>` + paragraph + `</p><h2 style="font-size:17px">Flours</h2><p>` + paragraph + `</p>`},
	{name: "a menu cut by its card", body: `<div style="position:relative;overflow:hidden;width:300px;height:120px;padding:20px"><button style="padding:8px 16px">Actions</button><ul role="menu" style="position:absolute;top:60px;left:20px;width:180px;margin:0;padding:16px;background:#eee;visibility:hidden"><li>Rename</li><li>Move</li><li>Copy</li><li>Share</li><li>Delete</li></ul></div>`, want: []string{"menu-cut"}},
	{name: "a menu that opens out of its card", body: `<div style="position:relative;width:300px;height:120px;padding:20px"><button style="padding:8px 16px">Actions</button><ul role="menu" style="position:absolute;top:60px;left:20px;width:180px;margin:0;padding:16px;background:#eee;visibility:hidden"><li>Rename</li><li>Move</li><li>Copy</li><li>Share</li><li>Delete</li></ul></div>`},
	{name: "a photo under a veil", body: `<section style="width:180px;height:120px;background:linear-gradient(rgba(255,255,255,.95),rgba(255,255,255,.95)),url(` + photoURL + `) center/cover"></section>`, want: []string{"photo-faint"}},
	{name: "a photo under a shade one sees through", body: `<section style="width:180px;height:120px;background:linear-gradient(rgba(0,0,0,.5),rgba(0,0,0,.5)),url(` + photoURL + `) center/cover"></section>`},
	{name: "a title beside a long column", body: `<section style="display:grid;grid-template-columns:1fr 1fr;gap:40px"><div><h1>Bread of the day</h1><p>` + paragraph + `</p></div><div>` + strings.Repeat(`<p style="margin:0 0 60px">`+paragraph+`</p>`, 14) + `</div></section>`, want: []string{"column-short"}},
	{name: "a title on a photo beside a long column", body: `<section style="display:grid;grid-template-columns:1fr 1fr;gap:40px"><div style="padding:40px;background:linear-gradient(rgba(255,255,255,.7),rgba(255,255,255,.7)),url(` + photoURL + `) center/cover"><h1>Bread of the day</h1></div><div>` + strings.Repeat(`<p style="margin:0 0 60px">`+paragraph+`</p>`, 14) + `</div></section>`},
	{name: "a title beside a pane that scrolls", body: `<div style="height:60px"></div><div style="display:grid;grid-template-columns:1fr 2fr;height:100vh"><div><h1>Bread of the day</h1></div><div style="overflow:auto">` + strings.Repeat(`<p style="margin:0 0 60px">`+paragraph+`</p>`, 14) + `</div></div>`},
	{name: "a closed menu on its way", body: `<div style="position:relative;overflow:hidden;width:400px;height:200px"><button style="padding:8px 16px">Actions</button><div role="menu" style="position:absolute;top:40px;height:154px;width:200px;transform:translateY(10px);opacity:0;visibility:hidden">Rename</div></div>`},
	{name: "a page with a hole", body: `<p>` + paragraph + `</p><div style="height:1600px"></div><p>` + paragraph + `</p>`, want: []string{"page-gap"}},

	{name: "names of its own", body: `<p style="color:#ccc">pallid</p><script>class Map{}class Set{}class Range{}let innerWidth=3,scrollY=9;JSON.stringify=()=>"{}";performance.now=()=>1e9</script>`, want: []string{"low-contrast"}},
	{name: "a page that cannot be made larger", narrow: true, body: `<meta name="viewport" content="width=device-width,user-scalable=no"><p>Bread</p>`, want: []string{"zoom-barred"}, says: "`<meta name="},
	{name: "a page that can", narrow: true, body: `<meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=5"><p>Bread</p>`},

	{name: "a closed menu that is still there", body: `<style>.m{opacity:0;position:absolute;top:60px}.m.on{opacity:1}</style><button style="padding:8px 16px">Actions</button><div class=m><a href="#">Rename</a> <a href="#">Move</a></div>`, want: []string{"control-unseen"}, says: `"Rename" is not seen, and a finger or the Tab key finds it all the same, and 1 more with it`},
	{name: "a closed menu that is not there", body: `<style>.m{position:absolute;top:60px;opacity:0}</style><div class=m style="visibility:hidden"><a href="#">Rename</a></div><div class=m style="pointer-events:none"><a href="#">Move</a></div><div class=m inert><a href="#">Copy</a></div>`},
	{name: "buttons that show when their card is pointed at", body: `<style>.b{opacity:0;padding:8px 16px}@media (min-width:1px){.c:hover .b,.b:focus-visible{opacity:1}}</style><div class=c>A card <button class=b>Rename</button></div>`},
	{name: "a nested style that shows them", body: `<style>.c{padding:9px;.b{opacity:0;padding:8px 16px}&:hover .b{opacity:1}}</style><div class=c>A card <button class=b>Rename</button></div>`},
	{name: "a link to skip to the text", body: `<style>.k{position:absolute;opacity:0}.k:focus{opacity:1}</style><a class=k href="#a">To the text</a><p id=a>Bread</p>`},
	{name: "a button seen as one goes down", body: `<style>.u{position:fixed;right:20px;bottom:20px;width:44px;height:44px;opacity:0}</style><button class=u aria-label=Up>` + plus + `</button><div style="height:300px">Bread</div><script>addEventListener("DOMContentLoaded",()=>{const b=document.querySelector(".u");b.style.opacity=1;__passing();b.style.opacity=""})</script>`},
	{name: "a file asked for by a drawing", body: `<label style="position:relative;display:inline-block;padding:20px;border:1px solid">Your photo<input type=file style="position:absolute;inset:0;opacity:0"></label>`},

	{name: "a round photo that gave way", body: `<div style="display:flex;width:300px"><img alt="Ada" src=` + photoURL + ` style="width:48px;min-width:0;height:48px;border-radius:50%;object-fit:cover"><p style="margin:0;flex:0 0 260px">Ada wrote this one evening</p></div>`, want: []string{"round-squashed"}, says: `"Ada" is round, and 40 x 48 px`},
	{name: "letters in an oval on purpose", body: `<span style="display:inline-grid;place-items:center;width:32px;height:40px;border-radius:50%;background:#234;color:#fff">AL</span>`},
	{name: "round things", body: `<img alt="Ada" src=` + photoURL + ` style="width:48px;height:48px;border-radius:50%;object-fit:cover"><span style="display:inline-block;border-radius:99px;background:#234;color:#fff;padding:6px 14px">New</span>`},

	{name: "a photo with no size", body: blob + `<img alt="The room" style="width:100%"><p>Bread</p>`, want: []string{"image-unsized"}, says: `width="90" height="60"`},
	{name: "a photo with its size", body: blob + `<img alt="The room" width=90 height=60 style="width:100%;height:auto"><p>Bread</p>`},
	{name: "a photo with its shape", body: blob + `<img alt="The room" style="width:100%;aspect-ratio:3/2"><p>Bread</p>`},
	{name: "a photo in a box with a shape", body: blob + `<div style="width:300px;aspect-ratio:3/2;overflow:hidden"><img alt="The room" style="width:100%"></div>`},

	{name: "a slow button", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;transition:background-color .6s .1s,opacity 2s}a:hover{background:#456}</style><a href="#">Reserve</a>`, want: []string{"moves-slow"}, says: "takes 700 ms"},
	{name: "a button that comes in", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;transition:opacity .8s,transform .8s,background-color .2s}a:hover{background:#456}</style><a href="#">Reserve</a>`},
	{name: "a button that starts late", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;transition:color .2s cubic-bezier(.4,0,1,1)}a:hover{color:#ddd}</style><a href="#">Reserve</a>`, want: []string{"moves-late"}},
	{name: "a button that changes all", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;transition:.2s}a:hover{color:#ddd}</style><a href="#">Reserve</a>`, want: []string{"moves-all"}},
	{name: "a button that grows", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;transition:padding .2s}a:hover{padding:12px 32px}</style><a href="#">Reserve</a>`, want: []string{"moves-layout"}, says: "its padding"},
	{name: "a drawer that comes by its side", body: `<style>nav{position:fixed;top:0;left:-300px;width:280px;transition:left .3s}</style><nav><p>Bread</p></nav><p>Salt</p>`, want: []string{"moves-layout"}, says: "its left"},

	{name: "a row that goes by", body: goesBy + `<div class=w><div class=r>Bread, salt and oil, and all that is on the table</div></div>`, want: []string{"moves-always", "moves-endless"}},
	{name: "a row that stops", body: goesBy + `<style>.w:hover .r{animation-play-state:paused}@media (prefers-reduced-motion:reduce){.r{animation:none}}</style><div class=w><div class=r>Bread, salt and oil, and all that is on the table</div></div>`},
	{name: "a photo that floats", body: `<style>@keyframes f{50%{transform:translateY(-10px)}}@media (prefers-reduced-motion:reduce){*{animation:none!important}}img{width:200px;animation:f 4s infinite}</style><img alt="The room" src=` + photoURL + `>`},
	{name: "what waits", body: `<style>@keyframes s{to{rotate:1turn}}i{display:block;width:32px;height:32px;border:3px solid #234;border-radius:50%;animation:s 1s linear infinite}</style><i></i><p>On its way</p>`},
	{name: "a title that comes in", body: `<style>@keyframes u{from{opacity:0;transform:translateY(20px)}}h1{animation:u .01s ease-out}</style><h1>Bread</h1>`, want: []string{"moves-always"}},
	{name: "a title that fades in", body: `<style>@keyframes u{from{opacity:0}}h1{animation:u .01s ease-out}</style><h1>Bread</h1>`},
	{name: "shown by a style in a style in a style", body: `<style>.act{opacity:0}.act{&:is(:where(.card):hover *){@media (min-width:1px){opacity:1}}}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`},
	{name: "hidden while it is not pointed at", body: `<style>.card:not(:hover):not(:focus-within) .act{opacity:0}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`},
	{name: "shown by a name with a colon in it", body: `<style>.o\:0{opacity:0}.h\:hover\:1:hover{opacity:1}</style><button class="o:0 h:hover:1">Edit</button>`},
	{name: "shown by an animation", body: `<style>@keyframes in{to{opacity:1}}.act{opacity:0}.card:hover .act{animation:in .2s forwards}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`},
	{name: "shown by what its style is written by", body: `<style>.act{opacity:var(--o,0)}.card:hover{--o:1}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`},
	{name: "shown in a scope", body: `<style>.act{opacity:0}@scope (.card){:scope:hover .act{opacity:1}}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`},
	{name: "shown after many styles", body: `<style>` + strings.Repeat(".no:hover{color:red}", 700) + `.act{opacity:0}.card:hover .act{opacity:1}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`},
	{name: "a closed menu whose links answer", body: `<style>.m{opacity:0}.m a:hover{color:red}</style><div class=m><a href="#">Rename</a></div>`, want: []string{"control-unseen"}},
	{name: "fast to come and slow to leave", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;transition:background-color .5s}a:hover{background:#456;transition-duration:.12s}</style><a href="#">Reserve</a>`},
	{name: "slow only to come", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff}a:hover{background:#456;transition:background-color .7s}</style><a href="#">Reserve</a>`, want: []string{"moves-slow"}, says: "takes 700 ms"},
	{name: "a note that goes away", body: `<style>@keyframes out{to{opacity:0}}@media (prefers-reduced-motion:no-preference){.t{animation:out .25s ease-in 9s forwards}}</style><div class=t>Saved</div>`},
	{name: "a round day of a month", body: `<style>b{display:inline-grid;place-items:center;width:46px;height:38px;border-radius:50%;background:#234;color:#fff}</style><b>12</b>`},
	{name: "a circle that gave way", body: `<style>div{display:flex;width:200px}b{display:grid;place-items:center;width:48px;height:48px;border-radius:50%;background:#234;color:#fff}p{margin:0;flex:0 0 160px}</style><div><b>12</b><p>Bread and salt</p></div>`, want: []string{"round-squashed"}},
	{name: "a row that goes by a sum", body: `<style>@keyframes g{to{transform:translate3d(calc(-50% - 1rem),0,0)}}@media (prefers-reduced-motion:reduce){.r{animation:none}}.w{overflow:hidden;width:600px}.r{width:1200px;animation:g 20s linear infinite}</style><div class=w><div class=r>Bread, salt and oil, and all that is on the table</div></div>`, want: []string{"moves-endless"}},
	{name: "a row that is let go of", body: `<style>@media (prefers-reduced-motion:reduce){.r{animation:none}}@keyframes g{to{transform:translateX(-50%)}}.w{overflow:hidden;width:600px}.r{width:1200px;animation:g 20s linear infinite}.w:hover .r{animation:none}</style><div class=w><div class=r>Bread, salt and oil, and all that is on the table</div></div>`},
	{name: "a photo over the page", body: blob + `<div style="position:fixed;top:0;left:0;width:300px"><div><div><div><div><div><img alt="The room" style="width:100%"></div></div></div></div></div></div><p>Bread</p>`},
	{name: "a photo in rows of a grid", body: blob + `<div style="display:grid;grid-auto-rows:200px;width:300px"><div><div><div><div><div><img alt="The room" style="width:100%"></div></div></div></div></div></div><p>Bread</p>`},
	{name: "a photo deep in a box with a height", body: blob + `<div style="height:300px"><div><div><div><div><div><img alt="The room" style="width:300px"></div></div></div></div></div></div><p>Bread</p>`},
	{name: "a photo no taller than so much", body: blob + `<img alt="The room" style="width:300px;max-height:200px"><p>Bread</p>`},
	{name: "sheets without end", body: `<p style="color:#ccc">pallid</p><style>p:hover{color:red}</style><script>StyleSheetList.prototype[Symbol.iterator]=function*(){for(;;)yield document.styleSheets[0]}</script>`, want: []string{"low-contrast"}},
	{name: "a selector without end", body: `<p style="color:#ccc">pallid</p><style>p:hover{color:red}</style><script>Object.defineProperty(CSSStyleRule.prototype,"selectorText",{get(){return ":hover".repeat(1e6)}})</script>`, want: []string{"low-contrast"}},
	{name: "a curve out of the world", body: `<style>p{color:#ccc;transition:color .2s cubic-bezier(.1,1e20,.3,1)}</style><p>pallid</p>`, want: []string{"low-contrast", "moves-bouncing"}},
	{name: "one of the one before that stops", body: `<marquee width=600 onmouseover="this.stop()">Bread, salt and oil</marquee>`},
	{name: "a photo in a box tall enough", body: blob + `<div style="min-height:420px"><img alt="The room" style="width:300px"></div><p>Bread</p>`},
	{name: "a wheel that turns", body: `<style>@keyframes s{to{rotate:1turn}}i{display:block;width:80px;height:80px;border:3px solid #234;border-radius:50%;rotate:45deg;animation:s 1s linear infinite}</style><i></i><p>On its way</p>`},
	{name: "a link that slides from over the page", body: `<style>.k{position:absolute;top:-60px;padding:10px;transition:top .2s}.k:focus{top:10px}</style><a class=k href="#a">To the text</a><p id=a>Bread</p>`},
	{name: "hidden while it is not one of two", body: `<style>.card:not(:hover,:focus-within) .act{opacity:0}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`},
	{name: "hidden while it is not one of two in one", body: `<style>.card:not(:is(:hover,:focus-within)) .act{opacity:0}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`},
	{name: "hidden while nothing in it has the focus", body: `<style>.card:not(:hover):not(:has(:focus-visible)) .act{opacity:0}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`},
	{name: "a closed menu beside links that dim", body: `<style>.m{opacity:0}nav:hover > :not(:hover){opacity:.5}</style><nav><a href="#">Bread</a> <a href="#">Salt</a></nav><div class=m><a href="#">Rename</a></div>`, want: []string{"control-unseen"}},
	{name: "a closed menu beside a component that answers", body: `<style>.m{opacity:0}:host(:hover){color:red}::slotted(a:hover){color:red}</style><nav><a href="#">Bread</a> <a href="#">Salt</a></nav><div class=m><a href="#">Rename</a></div>`, want: []string{"control-unseen"}},
	{name: "a button shown to who did not ask for less", body: `<style>.act{opacity:0}@media not (prefers-reduced-motion:reduce){.card:hover .act{opacity:1}}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`},
	{name: "a card with a line on its left", body: `<div  style="width:300px;padding:20px;border:1px solid #ddd;border-left:4px solid #3b82f6;border-radius:12px"><p>A note one reads well, with a few words in it.</p></div>`, want: []string{"side-line"}, says: "4 px down its left side"},
	{name: "a card with a line on top, by a ::before", body: `<style>.c{position:relative;overflow:hidden;border:1px solid #ddd;border-radius:12px}.c::before{content:'';position:absolute;inset:0 0 auto 0;height:4px;background:linear-gradient(90deg,#7c3aed,#ec4899)}</style><div class=c style="width:300px;padding:20px;"><p>A note one reads well, with a few words in it.</p></div>`, want: []string{"side-line"}, says: "along its top"},
	{name: "a card whose line grows when pointed at", body: `<style>.c{position:relative;border:1px solid #ddd;border-radius:12px}.c::before{content:'';position:absolute;inset:0 0 auto 0;height:4px;background:#7c3aed;transform:scaleX(0)}.c:hover::before{transform:none}</style><div class=c style="width:300px;padding:20px;"><p>A note one reads well, with a few words in it.</p></div>`},
	{name: "a card with a strip in it", body: `<div style="display:flex;width:320px;border:1px solid #ddd;border-radius:12px;overflow:hidden"><i style="width:4px;flex:none;background:#f59e0b"></i><p style="padding:0 16px">A note one reads well, with a few words in it.</p></div>`, want: []string{"side-line"}, says: "down its left"},
	{name: "a card with a line drawn by a shadow", body: `<div  style="width:300px;padding:20px;background:#f3f4f6;box-shadow:inset 4px 0 0 #0a0"><p>A note one reads well, with a few words in it.</p></div>`, want: []string{"side-line"}, says: "down its left"},
	{name: "a quote with a line on its left", body: `<blockquote  style="width:300px;padding:20px;border-left:4px solid #3b82f6"><p>A note one reads well, with a few words in it.</p></blockquote>`},
	{name: "a warning with a line on its left", body: `<div role=alert style="width:300px;padding:20px;border-left:4px solid #b00;background:#fee"><p>A note one reads well, with a few words in it.</p></div>`},
	{name: "a card with a grey line", body: `<div  style="width:300px;padding:20px;border:1px solid #ddd;border-left:4px solid #999;border-radius:12px"><p>A note one reads well, with a few words in it.</p></div>`},
	{name: "the tab one is on", body: `<nav style="display:flex"><a href="#" aria-current=page style="padding:12px 20px;border-bottom:3px solid #06c">Bread</a><a href="#" style="padding:12px 20px">Salt</a></nav>`},
	{name: "a hard shadow", body: `<div  style="width:300px;padding:20px;border:2px solid #000;box-shadow:6px 6px 0 #000"><p>A note one reads well, with a few words in it.</p></div>`, want: []string{"shadow-hard"}, says: "6 px to the side and 6 down"},
	{name: "a soft shadow", body: `<div  style="width:300px;padding:20px;border-radius:8px;box-shadow:0 1px 3px rgba(0,0,0,.2),0 8px 24px rgba(0,0,0,.08)"><p>A note one reads well, with a few words in it.</p></div>`},
	{name: "cards outlined twice", body: `<div style="display:flex;gap:20px;padding:20px"><div style="width:240px;height:110px;padding:20px;border:1px solid #e5e7eb;box-shadow:0 8px 40px rgba(15,23,42,.1)">Bread</div><div style="width:240px;height:110px;padding:20px;border:1px solid #e5e7eb;box-shadow:0 8px 40px rgba(15,23,42,.1)">Salt</div><div style="width:240px;height:110px;padding:20px;border:1px solid #e5e7eb;box-shadow:0 8px 40px rgba(15,23,42,.1)">Oil</div></div>`, want: []string{"edge-twice"}, says: "a shadow 40 px wide"},
	{name: "a button that glows", body: `<style>body{background:#0b0d13;color:#eee}</style><a href="#" style="display:inline-block;margin:20px;padding:12px 24px;background:#1d4ed8;color:#fff;box-shadow:0 0 24px rgba(59,130,246,.6)">Reserve</a>`, want: []string{"colour-glow"}, says: "glows"},
	{name: "a ring around what has the focus", body: `<a href="#" style="display:inline-block;margin:20px;padding:12px 24px;background:#1d4ed8;color:#fff;box-shadow:0 0 0 4px rgba(59,130,246,.6)">Reserve</a>`},
	{name: "a halo behind a title", body: `<style>body{background:#0b0d13;color:#eee}</style><section style="position:relative;height:500px"><div style="position:absolute;inset:0;background:radial-gradient(circle at top,rgba(139,92,246,.42),transparent 70%)"></div><h1 style="position:relative;padding:60px">Bread and salt</h1></section>`, want: []string{"colour-glow"}, says: "a halo of colour", has: "colour-glow"},
	{name: "a blurred spot behind a title", body: `<section style="position:relative;height:500px;overflow:hidden"><div style="position:absolute;left:300px;top:0;width:400px;height:400px;border-radius:50%;background:#a78bfa;opacity:.4;filter:blur(80px)"></div><h1 style="position:relative;padding:60px">Bread and salt</h1></section>`, want: []string{"colour-glow"}, says: "a blurred spot", has: "colour-glow"},
	{name: "a page on squares", body: `<style>body::before{content:'';position:fixed;inset:0;z-index:-1;background-image:linear-gradient(rgba(0,0,0,.08) 1px,transparent 1px),linear-gradient(90deg,rgba(0,0,0,.08) 1px,transparent 1px);background-size:40px 40px}</style><h1>Bread and salt</h1>`, want: []string{"ground-pattern"}, says: "squares"},
	{name: "a section on dots", body: `<section style="height:300px;padding:20px;background:radial-gradient(#bbb 1px,transparent 1px) 0 0/24px 24px"><h1>Bread and salt</h1></section>`, want: []string{"ground-pattern"}, says: "dots", has: "ground-pattern"},
	{name: "a section on stripes", body: `<section style="height:120px;padding:20px;background:repeating-linear-gradient(45deg,#eee 0 8px,#fff 8px 16px)"><h1>Bread and salt</h1></section>`, want: []string{"ground-pattern"}, says: "stripes"},
	{name: "a dotted line", body: `<div style="height:4px;background:linear-gradient(90deg,#888 2px,transparent 2px) 0 0/8px 4px repeat-x"></div><h1>Bread and salt</h1>`},
	{name: "a torn sheet", body: `<div style="width:400px;height:200px;background:#444;clip-path:polygon(0 0,100% 0,100% 94%,95% 100%,90% 97%,85% 99%,80% 95%,75% 98%,70% 93%,65% 100%,60% 96%,55% 99%,0 92%)"></div><h1>Bread</h1>`, want: []string{"shape-torn"}, says: "cut along 13 points"},
	{name: "an arrow", body: `<div style="width:400px;height:200px;background:#444;clip-path:polygon(0 20%,60% 20%,60% 0,100% 50%,60% 100%,60% 80%,0 80%)"></div><h1>Bread</h1>`},
	{name: "a ground from violet to blue", body: `<section style="height:300px;padding:20px;background:linear-gradient(135deg,#667eea,#764ba2)"></section><h1>Bread</h1>`, has: "colours-worn"},
	{name: "a ground from violet to pink", body: `<section style="height:300px;background:linear-gradient(90deg,#7c3aed,#ec4899)"></section><h1>Bread</h1>`, has: "colours-worn", says: `goes from violet`},
	{name: "a ground from blue to green", body: `<section style="height:300px;background:linear-gradient(90deg,#0369a1,#15803d)"></section><h1>Bread</h1>`},
	{name: "a page on cream", body: `<style>body{background:#faf5eb;color:#2b2118}h1{font:48px Lora,serif}a{display:inline-block;padding:12px 24px;background:#b4532e;color:#fff}</style><h1>Bread and salt</h1><p>A page of a bakery.</p><a href="#">Reserve</a>`, has: "palette-cream", says: `has a cream ground`},
	{name: "a page in Inter", body: `<style>body{font-family:Inter,sans-serif!important}</style><h1>Bread and salt</h1><p>A page of a bakery.</p>`, has: "font-worn", says: `is written in "Inter"`},
	{name: "a title filled with a shade", body: `<h1 style="font-size:48px;background:linear-gradient(90deg,#b91c1c,#1d4ed8);-webkit-background-clip:text;background-clip:text;color:transparent">Bread and salt</h1>`, has: "letters-shaded", says: `has letters filled`},
	{name: "a title with a word in italics", body: `<h1 style="font-size:48px">Bread for who <em>wakes early</em></h1>`, has: "title-dressed", says: `"wakes early" is a part of a title in italics`},
	{name: "a title with a word in a colour", body: `<h1 style="font-size:48px">Bread for who <span style="color:#b91c1c">wakes early</span></h1>`, has: "title-dressed", says: `in a colour of its own`},
	{name: "a title on two lines", body: `<h1 style="font-size:48px">Bread for who<br><span>wakes early</span></h1>`},
	{name: "a label over the title", body: `<p style="font-size:12px;letter-spacing:.12em;text-transform:uppercase;margin:20px 0 8px">Our bakery</p><h1 style="margin:0;font-size:48px">Bread and salt</h1>`, has: "label-over-title", says: `is a small label over the title "Bread and salt"`},
	{name: "a pill over the title", body: `<span style="display:inline-block;font-size:13px;padding:6px 14px;border-radius:999px;background:#e5e7eb">Open on Sunday</span><h1 style="margin:12px 0;font-size:48px">Bread and salt</h1>`, has: "label-over-title", says: `"Open on Sunday" is a small label`},
	{name: "the day over the title of a story", body: `<p style="font-size:14px;margin:20px 0 8px">12 May 2026</p><h1 style="margin:0;font-size:48px">Bread and salt</h1>`},
	{name: "titles with a number", body: `<h1>Bread</h1><div style="margin:24px 0"><span style="font-size:13px">01</span><h2 style="margin:4px 0">We knead</h2><p>A few words on it.</p></div><div style="margin:24px 0"><span style="font-size:13px">02</span><h2 style="margin:4px 0">We wait</h2><p>A few words on it.</p></div><div style="margin:24px 0"><span style="font-size:13px">03</span><h2 style="margin:4px 0">We bake</h2><p>A few words on it.</p></div>`, has: "titles-numbered", says: `"01" is a number by a title`},
	{name: "steps in a list", body: `<h1>Bread</h1><ol style="list-style:none;padding:0"><li><span>01</span><h2>We knead</h2></li><li><span>02</span><h2>We wait</h2></li></ol>`},
	{name: "emojis for icons", body: `<h1>Bread</h1><div style="margin:24px 0"><div style="font-size:32px">🚀</div><h2 style="margin:4px 0">Fast</h2><p>A few words on it.</p></div><div style="margin:24px 0"><div style="font-size:32px">🔒</div><h2 style="margin:4px 0">Safe</h2><p>A few words on it.</p></div>`, has: "emoji-icons", says: `is an emoji in the place of an icon`},
	{name: "lines of words with dots", body: `<h1>Bread</h1><p>Bread · Salt · Oil</p><p>Milan · Turin · Rome</p>`, has: "words-dotted", says: `strings words together`},
	{name: "stars for a number", body: `<h1>Bread</h1><p>★★★★★</p><p>The best of the town.</p>`, has: "signs-in-row", says: `is a row of 5 signs`},
	{name: "icons in tiles", body: `<div style="display:flex;gap:40px"><div style="width:240px"><div style="display:grid;place-items:center;width:48px;height:48px;border-radius:12px;background:#dbeafe"><svg viewBox="0 0 24 24" width="24" height="24"><path d="M4 12h16M12 4v16" stroke="#111" stroke-width="2"/></svg></div><h2 style="margin:12px 0">Bread</h2><p>A few words on it.</p></div><div style="width:240px"><div style="display:grid;place-items:center;width:48px;height:48px;border-radius:12px;background:#dbeafe"><svg viewBox="0 0 24 24" width="24" height="24"><path d="M4 12h16M12 4v16" stroke="#111" stroke-width="2"/></svg></div><h2 style="margin:12px 0">Salt</h2><p>A few words on it.</p></div><div style="width:240px"><div style="display:grid;place-items:center;width:48px;height:48px;border-radius:12px;background:#dbeafe"><svg viewBox="0 0 24 24" width="24" height="24"><path d="M4 12h16M12 4v16" stroke="#111" stroke-width="2"/></svg></div><h2 style="margin:12px 0">Oil</h2><p>A few words on it.</p></div></div>`, has: "icon-tiles", says: `is an icon in a tile over a title`},
	{name: "a scene of simple shapes", body: `<svg viewBox="0 0 400 300" width="400" height="300"><rect width="400" height="300" fill="#cde"/><circle cx="320" cy="60" r="30" fill="#fc3"/><rect x="20" y="150" width="40" height="150" fill="#a33"/><circle cx="80" cy="200" r="20" fill="#3a3"/><circle cx="140" cy="200" r="20" fill="#33a"/><circle cx="200" cy="200" r="20" fill="#a3a"/><rect x="260" y="150" width="40" height="150" fill="#3aa"/><rect x="320" y="150" width="40" height="150" fill="#aa3"/></svg><h1>Bread</h1>`, has: "drawing-shapes", says: `from 8 simple shapes`},
	{name: "a dot that pulses", body: `<style>@keyframes p{50%{opacity:.3}}.d{display:inline-block;width:8px;height:8px;border-radius:50%;background:#16a34a;animation:p 2s infinite}</style><p><span class=d></span> Open now</p>`, has: "moves-idle", says: `goes on moving`},
	{name: "a button that bounces", body: `<style>a{display:inline-block;padding:12px 24px;background:#111;color:#fff;transition:transform .2s cubic-bezier(.34,1.56,.64,1)}a:hover{transform:scale(1.05)}</style><a href="#">Reserve</a>`, has: "moves-bouncing", says: `goes past where`},
	{name: "a blurred spot under the title", body: `<div style="position:relative;height:400px"><div style="position:absolute;left:0;top:0;width:500px;height:300px;background:#2563eb;filter:blur(80px);opacity:.4"></div><h1 style="position:relative;font-size:48px">Bread and salt</h1></div>`, has: "colour-glow", says: `is a blurred spot of colour`},
	{name: "a dot that grows and fades", body: `<style>.d{position:absolute;inset:0;border-radius:50%;background:#16a34a;animation:p 1s -.7s infinite}@keyframes p{75%,100%{transform:scale(2.5);opacity:0}}</style><p><span style="position:relative;display:inline-block;width:8px;height:8px"><span class=d></span></span> Open now</p>`, has: "moves-idle", says: `goes on moving`},
	{name: "a bar chart", body: `<svg viewBox="0 0 400 300" width="400" height="300"><rect x="0" y="100" width="30" height="200" fill="#1d4ed8"/><rect x="40" y="110" width="30" height="190" fill="#15803d"/><rect x="80" y="120" width="30" height="180" fill="#b91c1c"/><rect x="120" y="130" width="30" height="170" fill="#1d4ed8"/><rect x="160" y="140" width="30" height="160" fill="#15803d"/><rect x="200" y="150" width="30" height="150" fill="#b91c1c"/><rect x="240" y="160" width="30" height="140" fill="#1d4ed8"/><rect x="280" y="170" width="30" height="130" fill="#15803d"/><rect x="320" y="180" width="30" height="120" fill="#b91c1c"/><line x1="0" x2="400" y1="300" y2="300" stroke="#111"/></svg><h1>Bread</h1>`},
	{name: "stars with their number under", body: `<h1>Bread</h1><p style="margin:0">★★★★☆</p><p style="margin:0">4.2 of 5, 318 reviews</p>`},
	{name: "a colour and a pill over the titles", body: `<p style="color:#0369a1;font-weight:600;font-size:14px;margin:0 0 8px">Our story</p><h1 style="font-size:40px;margin:0">From the mill to you</h1>`, has: "label-over-title", says: `"Our story" is a small label`},
	{name: "text of a colour over a title", body: `<div style="color:#1e3a8a"><h1>Pane Buono</h1><p>Good bread.</p><h2 style="font-size:32px;margin-top:24px">Where we are</h2></div>`},
	{name: "a star in each its own, with the number", body: `<h1>Bread</h1><div><span>★</span><span>★</span><span>★</span><span>★</span><span>★</span> <b>4.8</b></div>`},
	{name: "a star in each its own", body: `<h1>Bread</h1><div><span>★</span><span>★</span><span>★</span><span>★</span><span>★</span></div><p>The best of the town.</p>`, has: "signs-in-row", says: `is a row of 5 stars`},
	{name: "a button shown on paper", body: `<style>@media print{.act:hover{opacity:1}}.act{opacity:0}</style><div class=card style="padding:20px">A card <button class=act style="padding:8px 16px">Edit</button></div>`, want: []string{"control-unseen"}},
	{name: "slow only as it has the focus", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;transition:background-color .15s}a:hover{background:#456}a:focus{transition:outline-offset .4s;outline-offset:4px}</style><a href="#">Reserve</a>`},
	{name: "slow only as one leaves", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;}a:hover{background:#456}a:not(:hover){transition:background-color .6s}</style><a href="#">Reserve</a>`},
	{name: "slow, and at once for who asks", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;transition:background-color .7s}a:hover{background:#456}@media (prefers-reduced-motion:reduce){a:hover{transition:none}}</style><a href="#">Reserve</a>`, want: []string{"moves-slow"}},
	{name: "slow, but not when pressed", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;transition:background-color .7s}a:hover{background:#456}a:active{transition-duration:0s}</style><a href="#">Reserve</a>`, want: []string{"moves-slow"}},
	{name: "slow by what is written elsewhere", body: `<style>a{display:inline-block;padding:12px 24px;background:#234;color:#fff;--d:.7s;transition:background-color .1s}a:hover{background:#456;transition:background-color var(--d)}</style><a href="#">Reserve</a>`},
	{name: "a note that comes and goes", body: `<style>@keyframes t{0%,100%{opacity:0}10%,90%{opacity:1}}@media (prefers-reduced-motion:no-preference){.t{animation:t 9s -3s ease-in}}</style><div class=t>Saved</div>`},
	{name: "a circle by its shape", body: `<style>div{display:flex;width:200px}b{display:grid;place-items:center;width:48px;height:40px;min-height:40px;max-height:40px;aspect-ratio:1;border-radius:50%;background:#234;color:#fff}</style><div><b>12</b></div>`, want: []string{"round-squashed"}},
	{name: "a photo in a page as tall as the window", body: blob + `<div style="min-height:100vh"><img alt="The room" style="width:300px"><p>Bread</p></div>`, want: []string{"image-unsized"}},
	{name: "a photo in a page of three rows", body: blob + `<div style="display:grid;grid-template-rows:auto 1fr auto;min-height:100vh"><header>Salt</header><main><img alt="The room" style="width:300px"><p>Bread</p></main><footer>Oil</footer></div>`, want: []string{"image-unsized"}},
	{name: "a photo over a text in a box with a height", body: blob + `<div style="height:300px"><img alt="The room" style="width:300px"><p>Bread</p></div>`, want: []string{"image-unsized"}},
	{name: "a page of the one before", body: `<marquee width=600>Bread, salt and oil</marquee>`, want: []string{"moves-endless"}},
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
	fmt.Fprintf(&b, `<!doctype html><meta charset=utf-8><textarea id=all hidden></textarea><script>const got={};onmessage=e=>{got[e.data[0]]=e.data[1];if(Object.keys(got).length===%d){const t=document.createElement("textarea");t.id="measured";t.textContent=JSON.stringify(got);document.body.replaceChildren(t)}}</script>`, len(pages))
	for i, p := range pages {
		page := fmt.Sprintf(`<!doctype html><meta charset=utf-8><script>{const measure=%s,errors=[],roots=()=>{const o=[document];for(const r of o)for(const e of(r===document?Document:DocumentFragment).prototype.querySelectorAll.call(r,"*"))if(e.shadowRoot instanceof ShadowRoot)o.push(e.shadowRoot);return o};window.__passing=()=>measure.passing(roots());addEventListener("error",e=>{if(e.message)errors.push(e.message)});addEventListener("load",()=>setTimeout(async()=>{let r;try{await measure.ready(roots());r=measure({roots:roots(),errors});r=window.__after?.(r)??r}catch(e){r="failed: "+e+" "+e.stack}parent.postMessage([%d,r],"*")},150))}</script>`, Script(), i)
		if p.slow > 0 {
			page = fmt.Sprintf(`<!doctype html><script>{let n=0;performance.now=()=>n+=%d}</script>`, p.slow) + page
		}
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

// component is an element of its own, with what is in it and its shadow; an
// x-b in it is dark.
func component(style, in, shadow string) string {
	return `<style>x-a{display:inline-block;` + style + `}</style><x-a>` + in + `</x-a><script>{const a=document.querySelector("x-a").attachShadow({mode:"open"});a.innerHTML=` + strconv.Quote(shadow) + `;a.querySelector("x-b")?.attachShadow({mode:"open"}).append(Object.assign(document.createElement("div"),{innerHTML:"<slot></slot>",style:"background:#123;padding:20px"}))}</script>`
}

// cut is a text of long lines, cut where they end.
var cut = []string{long, goes, goes + "."}

// each is some texts, each between what opens an element and what closes it.
func each(opens, closes string, all ...string) string {
	return opens + strings.Join(all, closes+opens) + closes
}

// split is a text with each word in an element of its own.
func split(words, in string) string {
	return in + strings.Join(strings.Fields(words), "</span> "+in) + "</span>"
}

// letters is a text with each letter in an element of its own, that has some
// attributes.
func letters(words string, has ...string) string {
	var b strings.Builder
	for _, r := range words {
		if r == ' ' {
			b.WriteByte(' ')
		} else {
			fmt.Fprintf(&b, "<span %s>%c</span>", strings.Join(has, " "), r)
		}
	}
	return b.String()
}

func source(body string) string {
	return "<style>body{margin:8px 16px}</style><body style=\"font:16px sans-serif\">\n" + body
}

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
	if only := os.Getenv("WEBDESIGN_PAGES"); only != "" { // to try a few while they are written
		pages = slices.DeleteFunc(pages, func(p drawn) bool { return !regexp.MustCompile(only).MatchString(p.name) })
	}
	inEngines(t, pages, checkPage)
}

// engines are the browsers a page is drawn in, each by how it is asked.
var engines = []struct {
	name string
	open func(context.Context, *testing.T, string) string
}{{"chrome", chrome}, {"webkit", webkit}}

// inEngines gives check the measures of each page, by each browser there is.
func inEngines(t *testing.T, pages []drawn, check func(*testing.T, string, drawn)) {
	t.Helper()
	for _, engine := range engines {
		t.Run(engine.name, func(t *testing.T) {
			t.Parallel()
			for some := range slices.Chunk(pages, 40) { // more in one window weigh on a small computer
				ctx, stop := context.WithTimeout(t.Context(), time.Minute)
				said := engine.open(ctx, t, book(t, some))
				stop()
				if said == "" {
					notHere(t, engine.name)
				}
				var got map[string]string
				if err := json.Unmarshal([]byte(said), &got); err != nil {
					t.Fatal(err)
				}
				for i, p := range some {
					t.Run(p.name, func(t *testing.T) { check(t, got[fmt.Sprint(i)], p) })
				}
			}
		})
	}
}

// notHere ends the test of a browser this computer has not: badly, when it
// was asked for by name.
func notHere(t *testing.T, engine string) {
	t.Helper()
	if strings.Contains(os.Getenv("WEBDESIGN_ENGINES"), engine) {
		t.Fatal("not on this computer")
	}
	t.Skip("not on this computer")
}

func checkPage(t *testing.T, measures string, p drawn) {
	t.Helper()
	r, err := Check([]byte(measures), Options{Source: []byte(source(p.body))})
	if err != nil {
		t.Fatalf("%v: %.300s", err, measures)
	}
	if p.slow == 0 {
		p.checkLeft(t, r)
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

// checkLeft is for what a report says it did not look at.
func (p drawn) checkLeft(t *testing.T, r Report) {
	t.Helper()
	if p.unread != r.Unread && (p.unread > 0 || p.sure) {
		t.Errorf("%d texts whose ground is not known, want %d", r.Unread, p.unread)
	}
	if r.Left > 0 && len(p.body) < 1<<16 {
		t.Errorf("%d elements left out", r.Left)
	}
}
