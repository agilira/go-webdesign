// measure_test.go: the numbers measure.js gives, against those worked out by
// hand, in each browser
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// facts are pages, and what is measured on them: "els.2.b" is the box of the
// third element (html and body are the first two), "look.2.n" the lines of
// its style. What is not told is null, and numbers may be 0.02 off.
type facts struct {
	name, body string
	want       map[string]string
}

// placed is an element at x 100, y 100, 200 by 100.
func placed(style, inside string) string {
	return `<div style="position:absolute;left:100px;top:100px;width:200px;height:100px;` + style + `">` + inside + `</div>`
}

// before is placed with a ::before.
func before(style, of string) string {
	return `<style>.b::before{content:"";background:#000;` + of + `}</style>` + strings.Replace(placed(style, ""), "<div", "<div class=b", 1)
}

// overlaid20 are two words in a font of 20, the second so far to the right of
// the end of the first, or on it, and so much lower.
func overlaid20(across, down float64) string {
	left := "left:100px"
	if across < 0 {
		left = fmt.Sprintf("left:%gpx", 300+across)
	}
	word := `<div style="position:absolute;font:20px sans-serif;white-space:nowrap;%s;top:%gpx">hello</div>`
	first := "left:100px"
	if across < 0 {
		first = "right:980px" // it ends at 300
	}
	return fmt.Sprintf(word, first, 100.0) + fmt.Sprintf(word, left, 100+down)
}

// overImg is a word on the left end of a photo of the stripes, 80 by 40 in a
// box of 200 by 200.
func overImg(fit, more string) string {
	return `<img alt="Room" style="position:absolute;left:100px;top:100px;width:200px;height:200px;object-fit:` + fit + `;` + more + `" src=` + stripes + `><div style="position:absolute;left:100px;top:100px">hello</div>`
}

// drawing is an svg of 20 by 20 at x 110, y 110, alone in its button.
func drawing(style, shapes string) string {
	return `<button aria-label=a style="position:absolute;left:100px;top:100px;width:40px;height:40px;border:0;padding:0"><svg viewBox="0 0 20 20" style="position:absolute;left:10px;top:10px;width:20px;height:20px;` + style + `">` + shapes + `</svg></button>`
}

const tallBar = `<rect x="4" y="4" width="8" height="12"/>`

// stripes are four, as wide as each other: white, green, blue and red. Each is
// laid over the last, so that no seam is seen through.
const stripes = `'data:image/svg+xml,%3Csvg xmlns=%22http://www.w3.org/2000/svg%22 width=%2280%22 height=%2240%22 preserveAspectRatio=%22none%22 viewBox=%220 0 80 40%22%3E%3Cpath fill=%22%23fff%22 d=%22M0 0h80v40H0z%22/%3E%3Cpath fill=%22%230f0%22 d=%22M20 0h60v40H20z%22/%3E%3Cpath fill=%22%2300f%22 d=%22M40 0h40v40H40z%22/%3E%3Cpath fill=%22%23f00%22 d=%22M60 0h20v40H60z%22/%3E%3C/svg%3E'`

var measuredPages = []facts{
	{"a box", placed("", ""), map[string]string{"els.2.b": `[100,100,200,100]`, "els.2.p": `1`, "els.2.t": `"div"`, "els.0.p": `-1`, "w": `1280`, "h": `720`}},
	{"a box far down", placed("top:3000.5px", ""), map[string]string{"els.2.b": `[100,3000.5,200,100]`}},
	{"a text far down", placed("top:3000px", "hello"), map[string]string{"texts.0.u.0": `[2,0]`, "unseen": `0`}},
	{"lines", placed("border:3px solid #000;border-right-style:none;border-bottom:5px solid transparent;border-left:7px dashed red", ""), map[string]string{"look.2.n": `[3,0,0,7]`}},
	{"colours", placed("color:rgba(255,0,0,.5);background:color(srgb 0 1 0)", ""), map[string]string{"look.2.c": `[255,0,0,0.5]`, "look.2.b": `[0,255,0,1]`, "look.2.i": `false`, "look.2.q": `null`}},
	{"shadows", placed("box-shadow:0 0 0 0 transparent,inset 4px 0 0 red,-6px 6px 8px -2px rgba(0,0,0,.5);text-shadow:0 0 9px blue", ""), map[string]string{"look.2.sh": `1`, "look.2.ts": `2`, "casts": `[[{"d":[4,0,0,0],"i":true,"c":[255,0,0,1]},{"d":[-6,6,8,-2],"c":[0,0,0,0.5]}],[{"d":[0,0,9,0],"c":[0,0,255,1]}]]`}},
	{"no shadow", placed("", ""), map[string]string{"look.2.sh": `null`, "look.2.ts": `null`, "look.2.bl": `null`, "look.2.gr": `null`, "look.2.es": `null`, "els.2.u": `null`, "els.2.l": `null`}},
	{"a thicker side", placed("border:1px solid #000;border-left:4px solid red", ""), map[string]string{"look.2.es": `[255,0,0,1]`, "look.2.bc": `[0,0,0,1]`}},
	{"one side alone", placed("border-left:4px solid red", ""), map[string]string{"look.2.es": `null`, "look.2.bc": `[255,0,0,1]`}},
	{"sides all as thick", placed("border:1px solid red", ""), map[string]string{"look.2.es": `null`}},
	{"squares", placed("background-image:linear-gradient(red 1px,transparent 1px),linear-gradient(90deg,transparent calc(100% - 2px),blue 0);background-size:40px 30px", ""), map[string]string{"look.2.gr": `1`, "laid.0.0": `{"k":1,"q":[[255,0,0,1],[0,0,0,0]],"e":1,"h":1,"t":[40,30]}`, "laid.0.1.h": `2`}},
	{"stripes", placed("background:repeating-linear-gradient(45deg,red 0 8px,blue 8px 16px)", ""), map[string]string{"laid.0.0.a": `true`, "laid.0.0.e": `16`, "laid.0.0.t": `null`}},
	{"a halo of a size", placed("background:radial-gradient(circle 300px at 50px 60px,red,transparent 70%) no-repeat", ""), map[string]string{"laid.0.0.k": `2`, "laid.0.0.e": `null`, "laid.0.0.t": `null`}},
	{"tiles one way", placed("background:linear-gradient(red 1px,transparent 1px) 0 0/8px 8px repeat-x", ""), map[string]string{"laid.0.0.t": `null`}},
	{"a shade in letters", placed("background:linear-gradient(red,blue);-webkit-background-clip:text;background-clip:text", "a"), map[string]string{"look.2.gr": `null`}},
	{"a blur", placed("filter:brightness(2) blur(40px)", ""), map[string]string{"look.2.bl": `40`}},
	{"a blurred ::before", before("position:absolute", "position:absolute;inset:0;background:red;opacity:.4;filter:blur(30px)"), map[string]string{"els.2.g.0.f": `30`, "els.2.g.0.o": `0.4`, "els.2.g.0.c": `[255,0,0,1]`}},
	{"a ::before with squares", before("position:absolute", "position:absolute;inset:0;background:linear-gradient(red 1px,blue 1px) 0 0/9px 9px"), map[string]string{"els.2.g.0.l": `1`, "laid.0.0.t": `[9,9]`}},
	{"a ::before drawn to nothing", before("position:absolute", "position:absolute;inset:0;transform:scaleX(0)"), map[string]string{"els.2.g": `null`}},
	{"cut along many points", placed("clip-path:polygon(0 0,50% 0,100% 0,100% 50%,calc(100% - 20px) 100%,50px 100%,0 100%,0 10px)", ""), map[string]string{"els.2.u": `[[0,0],[50,0],[100,0],[100,50],[90,100],[25,100],[0,100],[0,10]]`}},
	{"cut along a few", placed("clip-path:polygon(0 0,100% 0,100% 100%)", ""), map[string]string{"els.2.u": `null`}},
	{"letters with serifs", placed("font:italic 20px Lora,serif", ""), map[string]string{"look.2.rf": `true`, "look.2.it": `true`}},
	{"letters with none", placed("font:20px Lora,sans-serif", ""), map[string]string{"look.2.rf": `null`, "look.2.it": `null`}},
	{"letters filled with a shade", placed("background:linear-gradient(red,blue);-webkit-background-clip:text;background-clip:text;-webkit-text-fill-color:transparent", "a"), map[string]string{"look.2.gt": `1`, "look.2.gr": `null`}},
	{"a shade behind its letters alone", placed("background:linear-gradient(red,blue);-webkit-background-clip:text;background-clip:text;color:#000", "a"), map[string]string{"look.2.gt": `null`}},
	{"what a large drawing is made of", `<svg width=300 height=200><defs><rect fill=lime /></defs><rect fill=red /><circle fill=blue stroke=red /><path fill=none /><text>a</text></svg>`, map[string]string{"els.2.d": `[2,3,2,1,1]`}},
	{"more shades than are told", manyShades, map[string]string{"untold": `1`, "left": `0`}},
	{"a small drawing", `<svg width=300 height=199><rect fill=red /></svg>`, map[string]string{"els.2.d": `null`}},
	{"how large what moves is laid", `<style>@keyframes g{from,to{transform:scale(3)}}</style>` + placed("width:8px;height:9px;animation:g 1s infinite", ""), map[string]string{"els.2.z": `[8,9]`}},
	{"what a chart is made of", `<svg width=300 height=200><line x2=9 stroke=red /><rect><title>a</title></rect><rect tabindex=0 /></svg>`, map[string]string{"els.2.d": `[2,3,2,2,2]`}},
	{"a warning", `<div role=alert>Bread</div>`, map[string]string{"els.2.l": `true`}},
	{"a font", placed("font:700 20.5px serif;opacity:.4", ""), map[string]string{"look.2.f": `20.5`, "look.2.w": `700`, "look.2.o": `0.4`}},

	{"a shade", placed("background:linear-gradient(red,blue)", ""), map[string]string{"look.2.q": `[[[255,0,0,1],[0,0,255,1]]]`, "look.2.i": `true`, "look.2.z": `false`, "look.2.u": `null`}},
	{"a shade laid again", placed("background:linear-gradient(red,blue) 0 0/50px 50px", ""), map[string]string{"look.2.q": `[[[255,0,0,1],[0,0,255,1],[0,0,0,0]]]`, "look.2.z": `true`}},
	{"a shade moved and laid once", placed("background:linear-gradient(red,blue) 30px 0 no-repeat", ""), map[string]string{"look.2.q": `[[[255,0,0,1],[0,0,255,1],[0,0,0,0]]]`}},
	{"a shade moved and laid again", placed("background:linear-gradient(red,blue) 30px 0", ""), map[string]string{"look.2.q": `[[[255,0,0,1],[0,0,255,1]]]`}},
	{"a shade as wide as all", placed("background:linear-gradient(red,blue) 0 0/100% auto", ""), map[string]string{"look.2.q": `[[[255,0,0,1],[0,0,255,1]]]`, "look.2.z": `false`}},
	{"a shade to nothing", placed("background:linear-gradient(red,transparent)", ""), map[string]string{"look.2.q": `[[[255,0,0,1],[0,0,0,0]]]`, "look.2.z": `true`}},
	{"a shade round the wheel", placed("background:linear-gradient(in hsl,red,blue)", ""), map[string]string{"look.2.q": `null`, "look.2.i": `true`}},
	{"a shade round the wheel by white", placed("background:linear-gradient(in hwb,red,blue)", ""), map[string]string{"look.2.q": `null`}},
	{"a shade round the lch wheel", placed("background:linear-gradient(in lch,red,blue)", ""), map[string]string{"look.2.q": `null`}},
	{"a shade round the oklch wheel", placed("background:linear-gradient(in oklch,red,blue)", ""), map[string]string{"look.2.q": `null`}},
	{"a shade large enough", placed("background:linear-gradient(red,blue) 0 0/cover", ""), map[string]string{"look.2.z": `false`}},
	{"a photo laid once", placed("background:url("+photoURL+") no-repeat", ""), map[string]string{"look.2.z": `true`}},
	{"a photo laid again", placed("background:url("+photoURL+")", ""), map[string]string{"look.2.z": `false`}},
	{"a shade in a modern colour", placed("background:linear-gradient(oklab(1 0 0),color(srgb 0 0 0))", ""), map[string]string{"look.2.q": `[[[255,255,255,1],[0,0,0,1]]]`}},
	{"a shade of nine", placed("background:linear-gradient(red"+strings.Repeat(",red", 8)+")", ""), map[string]string{"look.2.q.0.8": `[255,0,0,1]`}},
	{"a shade of ten", placed("background:linear-gradient(red"+strings.Repeat(",red", 9)+")", ""), map[string]string{"look.2.q": `null`}},
	{"five shades", placed("background:linear-gradient(red,red)"+strings.Repeat(",linear-gradient(blue,blue)", 4), ""), map[string]string{"look.2.q.4": `[[0,0,255,1],[0,0,255,1]]`}},
	{"six shades", placed("background:linear-gradient(red,red)"+strings.Repeat(",linear-gradient(blue,blue)", 5), ""), map[string]string{"look.2.q": `null`}},
	{"shades and none", placed("background-image:none,linear-gradient(red,blue),none", ""), map[string]string{"look.2.q": `[[[255,0,0,1],[0,0,255,1]]]`}},
	{"none twice", placed("background-image:none,none", ""), map[string]string{"look.2.q": `null`, "look.2.i": `false`}},
	{"shades mixed with each other", placed("background:linear-gradient(red,blue);background-blend-mode:multiply", ""), map[string]string{"look.2.q": `null`, "look.2.i": `true`}},
	{"a shade in the letters", placed("background:linear-gradient(red,blue);-webkit-background-clip:text", ""), map[string]string{"look.2.i": `false`, "look.2.b": `[0,0,0,0]`, "look.2.h": `true`}},
	{"a shadow inside, large", placed("box-shadow:inset 0 0 40px 1px rgba(0,0,0,.5)", ""), map[string]string{"look.2.q": `[[[0,0,0,0.5],[0,0,0,0]]]`, "look.2.i": `false`}},
	{"a shadow inside, small", placed("box-shadow:inset 0 0 40px rgba(0,0,0,.5)", ""), map[string]string{"look.2.q": `null`}},
	{"a shadow outside, large", placed("box-shadow:0 0 90px #000,inset 0 0 4px red", ""), map[string]string{"look.2.q": `null`}},
	{"a shadow inside on a shade", placed("box-shadow:inset 0 0 90px red;background:linear-gradient(#000,#fff)", ""), map[string]string{"look.2.q": `[[[255,0,0,1],[0,0,0,0]],[[0,0,0,1],[255,255,255,1]]]`}},

	{"what frames nothing", placed("contain:size", ""), map[string]string{"look.2.r": `null`, "look.2.t": `false`, "look.2.m": `null`, "look.2.v": `null`, "look.2.h": `false`, "look.2.e": `false`, "look.2.k": `false`}},
	{"framed by a turn", placed("rotate:5deg", ""), map[string]string{"look.2.r": `1`, "look.2.t": `false`}},
	{"framed by a scale", placed("scale:1.1", ""), map[string]string{"look.2.r": `1`}},
	{"framed by a move", placed("translate:5px", ""), map[string]string{"look.2.r": `1`, "look.2.t": `true`}},
	{"framed by a transform", placed("transform:scale(1)", ""), map[string]string{"look.2.r": `1`, "look.2.t": `true`}},
	{"framed by what will move", placed("will-change:transform", ""), map[string]string{"look.2.r": `1`}},
	{"framed by its depth", placed("perspective:90px", ""), map[string]string{"look.2.r": `1`}},
	{"framed by its layout", placed("contain:layout", ""), map[string]string{"look.2.r": `1`}},
	{"cut by its paint", placed("contain:paint", ""), map[string]string{"look.2.r": `2`}},
	{"cut by its content", placed("contain:content", ""), map[string]string{"look.2.r": `2`}},
	{"cut by all it may be", placed("contain:strict", ""), map[string]string{"look.2.r": `2`}},
	{"cut until it is seen", placed("content-visibility:auto", ""), map[string]string{"look.2.r": `2`}},
	{"framed by its glass", placed("backdrop-filter:blur(1px)", ""), map[string]string{"look.2.r": `1`, "look.2.v": `true`}},
	{"framed by what will turn", placed("will-change:rotate", ""), map[string]string{"look.2.r": `1`}},
	{"framed by what will slide", placed("will-change:translate", ""), map[string]string{"look.2.r": `1`}},
	{"framed by what will grow", placed("will-change:scale", ""), map[string]string{"look.2.r": `1`}},
	{"framed by a depth to come", placed("will-change:perspective", ""), map[string]string{"look.2.r": `1`}},
	{"framed by a film to come", placed("will-change:filter", ""), map[string]string{"look.2.r": `1`}},
	{"not framed by a colour to come", placed("will-change:opacity", ""), map[string]string{"look.2.r": `null`}},
	{"a film", placed("filter:blur(1px)", ""), map[string]string{"look.2.r": `1`, "look.2.m": `true`}},
	{"a shadow of its shape", placed("filter:drop-shadow(0 0 1px rgba(0,0,0,.5))", ""), map[string]string{"look.2.m": `null`}},
	{"mixed with what is behind", placed("mix-blend-mode:multiply", ""), map[string]string{"look.2.m": `true`}},
	{"a mask", placed("-webkit-mask-image:linear-gradient(#000,transparent)", ""), map[string]string{"look.2.m": `true`}},
	{"cut to a shape", placed("clip-path:inset(1px)", ""), map[string]string{"look.2.k": `true`}},
	{"clipped", placed("clip:rect(0,0,0,0)", ""), map[string]string{"look.2.k": `true`}},
	{"letters with a line", placed("-webkit-text-stroke:1px red", ""), map[string]string{"look.2.h": `true`}},
	{"letters with a shadow", placed("text-shadow:0 0 1px red", ""), map[string]string{"look.2.h": `true`}},
	{"letters filled", placed("-webkit-text-fill-color:red", ""), map[string]string{"look.2.h": `true`}},
	{"cut with dots", placed("text-overflow:ellipsis", ""), map[string]string{"look.2.e": `true`}},
	{"cut at some lines", placed("display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2", ""), map[string]string{"look.2.e": `true`}},

	{"how a thing changes", `<style>a{transition:color .2s ease-in 50ms,padding 1s steps(4),opacity 0s}a:hover{color:red;padding:9px;opacity:0}</style><a href="#">x</a>`, map[string]string{"els.2.m": `1`, "motions": `[{"t":[{"p":"color","d":250,"e":[0.42,0,1,1],"a":["color"]},{"p":"padding","d":1000,"a":["padding-top","padding-right","padding-bottom","padding-left"]}]}]`}},
	{"a change nothing asks for", `<style>a{transition:color .2s cubic-bezier(.1,-.2,.3,1.5)}.hover{color:red}a:hover::after{color:red}</style><a href="#" class=x>x</a>`, map[string]string{"motions.0.t.0.a": `[]`, "motions.0.t.0.e": `[0.1,-0.2,0.3,1.5]`}},
	{"no change", placed("transition:color 0s", ""), map[string]string{"els.2.m": `null`, "motions": `[]`}},
	{"how a thing moves", `<style>@keyframes g{from{transform:translate(10px,5%)}to{transform:translateX(-50%);opacity:1}}div{animation:g 2s linear 3}</style>` + placed("", ""), map[string]string{"motions": `[{"a":[{"p":["transform","opacity"],"d":2000,"n":3,"e":[0,0,1,1],"g":110}]}]`}},
	{"from where it is", `<style>@keyframes g{to{top:70px}}div{animation:g 2s infinite}div:hover{animation-play-state:paused}</style>` + placed("", ""), map[string]string{"motions.0.a.0.n": `0`, "motions.0.a.0.g": `70`, "motions.0.a.0.z": `true`}},
	{"one that waits", `<style>@keyframes g{to{top:70px}}div{animation:g 2s infinite paused}</style>` + placed("", ""), map[string]string{"motions": `[]`}},
	{"calm for who asks", `<style>@media (prefers-reduced-motion:reduce){p{color:red}}</style>`, map[string]string{"calm": `true`, "sealed": `false`}},
	{"calm by a script", `<script>matchMedia("(prefers-reduced-motion:reduce)")</script>`, map[string]string{"calm": `true`}},
	{"not calm", `<p>Bread</p>`, map[string]string{"calm": `false`, "sealed": `false`}},
	{"a style of another site", `<style>p{color:red}</style><script>Object.defineProperty(CSSStyleSheet.prototype,"cssRules",{get(){throw 1}})</script>`, map[string]string{"sealed": `true`}},
	{"what it says of its window", `<meta name=viewport content="width=300"><meta name=Viewport content=" maximum-scale=1 ">`, map[string]string{"port.c": `"maximum-scale=1"`}},
	{"an oval", placed("border-radius:50%", ""), map[string]string{"look.2.ov": `true`}},
	{"no oval", placed("border-radius:50% 50% 50% 20%", ""), map[string]string{"look.2.ov": `null`}},

	// 100 + its line 2 + left 10 + margin 7; 30 + padding 4 + 2 + lines 5 + 5
	{"a ::before laid by itself", before("border:2px solid", "position:absolute;left:10px;top:20px;width:30px;height:40px;padding:1px 2px 3px 4px;border:5px solid;margin:6px 0 0 7px"), map[string]string{"els.2.g": `[{"b":[119,128,46,54],"p":1,"q":0}]`, "tints": `[[[[0,0,0,1]]]]`}},
	{"a ::before of nothing", before("", "content:none;position:absolute;inset:0"), map[string]string{"els.2.g": `null`}},
	{"an ::after", strings.Replace(before("", "position:absolute;left:10px;top:20px;width:30px;height:40px"), "::before", "::after", 1), map[string]string{"els.2.g": `[{"b":[110,120,30,40],"p":1,"q":0}]`}},
	{"a ::before skewed", before("", "position:absolute;left:10px;top:20px;width:30px;height:40px;transform:skewX(9deg)"), map[string]string{"els.2.g.0.b": `[100,100,200,100]`}},
	{"a ::before with no place told", before("", "position:absolute;left:10px;top:20px;width:30px;height:40px;translate:5px"), map[string]string{"els.2.g.0.b": `[100,100,200,100]`}},
	{"a ::before measured by its lines", before("", "position:absolute;left:10px;top:20px;width:30px;height:40px;padding:1px;border:5px solid;box-sizing:border-box"), map[string]string{"els.2.g.0.b": `[110,120,30,40]`}},
	{"a ::before moved", before("", "position:absolute;left:10px;top:20px;width:30px;height:40px;transform:translate(3px,4px)"), map[string]string{"els.2.g.0.b": `[113,124,30,40]`}},
	{"a ::before turned", before("", "position:absolute;left:10px;top:20px;width:30px;height:40px;transform:rotate(9deg)"), map[string]string{"els.2.g.0.b": `[100,100,200,100]`}},
	{"a ::before that stays", before("", "position:fixed;left:0;top:0;width:30px;height:40px"), map[string]string{"els.2.g.0.b": `[0,0,1280,720]`}},
	{"a ::before of a box laid in another", `<style>i::before{content:"";background:#000;position:absolute;left:5px;top:6px;width:7px;height:8px}</style>` + placed("", `<p style="margin:30px"><i></i></p>`), map[string]string{"els.4.g.0.b": `[105,106,7,8]`}},
	{"a ::before in the flow, on all", before("", "display:block;width:100%;height:81px"), map[string]string{"els.2.g": `[{"b":[100,100,200,100],"p":1,"q":0}]`}},
	{"a ::before in the flow, on a part", before("", "display:block;width:100%;height:79px"), map[string]string{"els.2.g": `null`}},
	{"a ::before in the flow, narrow", before("", "display:block;width:79%;height:100%"), map[string]string{"els.2.g": `null`}},
	{"a ::before of no colour", before("", "position:absolute;inset:0;background:none"), map[string]string{"els.2.g.0.p": `0`, "els.2.g.0.q": `-1`, "tints": `[]`}},
	{"a ::before hardly there", before("", "position:absolute;inset:0;opacity:.5;background:linear-gradient(red,blue),#0f0"), map[string]string{"els.2.g.0.q": `0`, "tints": `[[[[255,0,0,0.5],[0,0,255,0.5]],[[0,255,0,0.5]]]]`}},
	{"a ::before with a film", before("", "position:absolute;inset:0;filter:blur(1px)"), map[string]string{"els.2.g.0.q": `-1`, "els.2.g.0.p": `1`}},
	{"a ::before of glass", before("", "position:absolute;inset:0;backdrop-filter:blur(1px)"), map[string]string{"els.2.g.0.q": `-1`}},
	{"a ::before of a photo", before("", "position:absolute;inset:0;background:url("+photoURL+")"), map[string]string{"els.2.g.0.q": `-1`, "els.2.g.0.p": `1`}},

	// 32 dots a side, 0.625 apart, the first at 0.3125
	{"an icon", drawing("", tallBar), map[string]string{"icons.0.d": `[114.06,114.06,7.5,11.88]`, "icons.0.m": `[117.81,120]`, "icons.0.e": `3`, "icons.0.h": `2`}},
	{"an icon of a line", drawing("", `<path d="M2 10H18" stroke="#000" stroke-width="2"/>`), map[string]string{"icons.0.d": `[112.19,119.06,15.63,1.88]`, "icons.0.m": `[120,120]`}},
	{"an icon with what is not drawn", drawing("", `<defs><rect width="20" height="20"/></defs><rect width="20" height="20" fill="none"/><rect width="20" height="20" visibility="hidden"/><rect width="20" height="20" opacity="0"/>`+tallBar), map[string]string{"icons.0.d": `[114.06,114.06,7.5,11.88]`}},
	{"an icon with a place to click", drawing("", `<rect width="20" height="20" fill="transparent"/><rect width="20" height="20" fill-opacity="0"/><rect width="20" height="20" fill="none" stroke="rgba(0,0,0,0)"/><rect width="20" height="20" fill="none" stroke="red" stroke-opacity="0"/>`+tallBar), map[string]string{"icons.0.d": `[114.06,114.06,7.5,11.88]`}},
	{"an icon of a shade", drawing("", `<linearGradient id="g"><stop stop-color="red"/></linearGradient><rect x="4" y="4" width="8" height="12" fill="url(#g)"/>`), map[string]string{"icons.0.d": `[114.06,114.06,7.5,11.88]`}},
	{"an icon with a shape too long to ask", drawing("", tallBar+`<path d="M0 0h20v20H0z`+strings.Repeat("M0 0h1z", 800)+`"/>`), map[string]string{"icons": `[]`}},
	{"an icon with a long shape", drawing("", tallBar+`<path d="M0 0h20v20H0z`+strings.Repeat("M0 0h1z", 500)+`"/>`), map[string]string{"icons.0.d": `[110.31,110.31,19.38,19.38]`}},
	{"an icon of an outline", drawing("", `<rect x="4" y="4" width="12" height="12" fill="none" stroke="red" stroke-width="2"/><rect x="9" y="9" width="2" height="2"/>`), map[string]string{"icons.0.d": `[113.44,113.44,13.13,13.13]`, "icons.0.m": `[120,120]`}},
	{"an icon two boxes in", `<button><i><b>` + `<svg viewBox="0 0 20 20" width="20" height="20">` + tallBar + `</svg></b></i></button>`, map[string]string{"icons.0.h": `2`, "icons.0.e": `5`}},
	{"an icon three boxes in", `<button><i><b><u>` + `<svg viewBox="0 0 20 20" width="20" height="20">` + tallBar + `</svg></u></b></i></button>`, map[string]string{"icons": `[]`}},
	{"an icon in a painted box", placed("background:#def", `<svg viewBox="0 0 20 20" width="20" height="20">`+tallBar+`</svg>`), map[string]string{"icons.0.h": `2`}},
	{"an icon in a box of a line", placed("border:1px solid", `<svg viewBox="0 0 20 20" width="20" height="20">`+tallBar+`</svg>`), map[string]string{"icons.0.h": `2`}},
	{"an icon with another", placed("background:#def", strings.Repeat(`<svg viewBox="0 0 20 20" width="20" height="20">`+tallBar+`</svg>`, 2)), map[string]string{"icons": `[]`}},
	{"an icon turned", drawing("transform:rotate(90deg)", tallBar), map[string]string{"icons.0.d": `[114.06,114.06,11.88,7.5]`, "icons.0.m": `[120,117.81]`}},
	{"an icon turned by its own word", drawing("rotate:90deg", tallBar), map[string]string{"icons.0.d": `[114.06,114.06,11.88,7.5]`}},
	{"an icon made smaller", drawing("scale:.5", tallBar), map[string]string{"icons.0.d": `[117.03,117.03,3.75,5.94]`}},
	{"an icon moved in itself", drawing("", `<g transform="translate(4 0)">`+tallBar+`</g>`), map[string]string{"icons.0.d": `[118.44,114.06,7.5,11.88]`}},
	{"an icon of nothing", drawing("", ``), map[string]string{"icons": `[]`, "unseen": `0`}},
	{"an icon beside its word", strings.Replace(drawing("", tallBar), "<svg", "Open<svg", 1), map[string]string{"icons": `[]`}},
	{"an icon in no box", `<div><p><b>` + `<svg viewBox="0 0 20 20" width="20" height="20">` + tallBar + `</svg></b></p></div>`, map[string]string{"icons": `[]`}},

	{"a photo behind, on all", placed("border:10px solid;padding:5px;background:url("+photoURL+") 0 0/100% 100%", ""), map[string]string{"pictures": `[{"bh":110,"bw":210,"e":2,"g":"fill","h":60,"n":"","q":0,"w":90}]`, "look.2.u": `true`, "look.2.q": `[]`}},
	{"a photo behind, to its lines", placed("border:10px solid;padding:5px;background:url("+photoURL+") 0 0/cover border-box", ""), map[string]string{"pictures.0.bw": `230`, "pictures.0.bh": `130`, "pictures.0.g": `"cover"`}},
	{"a photo behind, to its content", placed("border:10px solid;padding:5px;background:url("+photoURL+") 0 0/cover content-box", ""), map[string]string{"pictures.0.bw": `200`, "pictures.0.bh": `100`}},
	{"a photo behind, of its size", placed("background:url("+photoURL+") 0 0/70px 50%", ""), map[string]string{"pictures.0.bw": `70`, "pictures.0.bh": `50`, "pictures.0.g": `"fill"`}},
	{"a photo behind, in its shape", placed("background:url("+photoURL+") 0 0/contain", ""), map[string]string{"pictures.0.g": `"none"`, "pictures.0.bw": `200`}},
	{"a photo behind the window", placed("background:url("+photoURL+") 0 0/cover fixed", ""), map[string]string{"pictures.0.g": `"none"`, "pictures.0.bw": `1280`, "pictures.0.bh": `720`}},
	{"a photo under a shade", placed("background:linear-gradient(red,blue),url("+photoURL+") 0 0/cover", ""), map[string]string{"pictures.0.g": `"cover"`, "look.2.q": `[[[255,0,0,1],[0,0,255,1]]]`, "look.2.u": `true`}},
	{"a photo of a ::before", before("", "position:absolute;left:0;top:0;width:60px;height:30px;background:url("+photoURL+") 0 0/cover"), map[string]string{"pictures.0.bw": `60`, "pictures.0.bh": `30`, "pictures.0.w": `90`}},
	{"a photo of an ::after", strings.Replace(before("", "position:absolute;left:0;top:0;width:60px;height:30px;background:url("+photoURL+") 0 0/cover"), "::before", "::after", 1), map[string]string{"pictures.0.bw": `60`, "pictures.0.bh": `30`}},
	{"a photo behind a word", `<p><span style="background:url(` + photoURL + `) 0 0/cover">one</span></p>`, map[string]string{"pictures.0.bw": `0`, "pictures.0.bh": `0`}},
	{"a photo behind the body is behind the page", `<style>html{width:1000px;height:900px}body{margin:50px;height:300px;background:url(` + photoURL + `) 0 0/cover}</style>`, map[string]string{"pictures.0.bw": `1000`, "pictures.0.bh": `900`}},
	{"a photo behind the body alone", `<style>html{width:1000px;height:900px;background:#fff}body{margin:50px;height:300px;background:url(` + photoURL + `) 0 0/cover}</style>`, map[string]string{"pictures.0.bw": `900`, "pictures.0.bh": `300`}},
	{"a photo of a ::before not seen", before("", "position:absolute;inset:0;opacity:0;background:url("+photoURL+") 0 0/cover"), map[string]string{"pictures": `[]`}},
	{"a photo", photo(300, 200) + `<img alt="Room" style="position:absolute;left:5px;top:6px;width:90px;height:60px;padding:1px 2px 3px 4px;border:5px solid">`, map[string]string{"pictures.0": `{"bh":60,"bw":90,"e":2,"h":200,"q":0,"w":300}`, "els.2.w": `"Room"`, "els.2.o": `null`}},
	{"a photo missing", `<img src="img/photo-1.png?x=1" width=90 height=60>`, map[string]string{"pictures.0.q": `1`, "els.2.w": `"photo-1.png"`, "els.2.o": `true`}},

	// a quarter of the dots each: the dark is where red begins, the pale white
	{"the tones of a picture", `<p><span style="font-size:40px;background:url(` + stripes + `) 0 0/100% 100%">words to be read</span></p>`, map[string]string{"texts.0.o": `{"e":3,"q":[[255,0,0,1],[255,255,255,1]]}`}},
	{"the tones of its left", placed("background:url("+stripes+") 0 0/800px 100px no-repeat #000", "hello"), map[string]string{"texts.0.o.q": `[[255,255,255,1],[255,255,255,1]]`}},
	{"the tones where it was moved", placed("background:url("+stripes+") -200px 0/800px 100px no-repeat #000", "hello"), map[string]string{"texts.0.o.q": `[[0,255,0,1],[0,255,0,1]]`}},
	{"the tones where it is laid again", placed("background:url("+stripes+") 400px 0/800px 100px", "hello"), map[string]string{"texts.0.o.q": `[[0,0,255,1],[0,0,255,1]]`}},
	{"the tones where it is not", placed("background:url("+stripes+") 100px 0/80px 100px no-repeat red", "hello"), map[string]string{"texts.0.o.q": `[[255,0,0,1],[255,0,0,1]]`}},
	{"the tones where it is not, on nothing", placed("background:url("+stripes+") 100px 0/80px 100px no-repeat", "hello"), map[string]string{"texts.0.o": `null`}},
	{"the tones of its right", placed("background:url("+stripes+") 100% 0/800px 100px no-repeat #000", "hello"), map[string]string{"texts.0.o.q": `[[255,0,0,1],[255,0,0,1]]`}},
	{"the tones past its line", placed("border-left:200px solid;background:url("+stripes+") 0 0/800px 100px border-box #000", "hello"), map[string]string{"texts.0.o.q": `[[0,255,0,1],[0,255,0,1]]`}},
	{"the tones past its padding", placed("padding-left:200px;background:url("+stripes+") 0 0/800px 100px #000", "hello"), map[string]string{"texts.0.o.q": `[[0,255,0,1],[0,255,0,1]]`}},
	{"the tones from its content", placed("padding-left:200px;background:url("+stripes+") 0 0/800px 100px content-box #000", "hello"), map[string]string{"texts.0.o.q": `[[255,255,255,1],[255,255,255,1]]`}},
	{"no tones of a drawing whose shape is not told", placed("background:url("+stripes+") -200px 0/800px #000", "hello"), map[string]string{"texts.0.o": `null`}},
	{"the tones as tall as told", placed("background:url("+stripes+") -200px 0/auto 400px #000", "hello"), map[string]string{"texts.0.o": `null`}},
	{"the tones laid again across", placed("background:url("+stripes+") 400px 0/800px 100px repeat-x", "hello"), map[string]string{"texts.0.o.q": `[[0,0,255,1],[0,0,255,1]]`}},
	{"the tones laid again down", placed("background:url("+stripes+") 400px 0/800px 100px repeat-y #f00", "hello"), map[string]string{"texts.0.o.q": `[[255,0,0,1],[255,0,0,1]]`}},
	{"the tones of the smallest", placed("font-size:40px;background:url("+stripes+") 0 0/4px 2px", "words"), map[string]string{"texts.0.o.q": `[[255,0,0,1],[255,255,255,1]]`}},
	{"no tones when it is fixed", placed("background:url("+stripes+") 0 0/800px 100px fixed #000", "hello"), map[string]string{"texts.0.o": `null`}},
	{"no tones when it scrolls", placed("background:url("+stripes+") 0 0/800px 100px local #000", "hello"), map[string]string{"texts.0.o": `null`}},
	{"no tones of a drawing of its size", placed("background:url("+stripes+") #000", "hello"), map[string]string{"texts.0.o": `null`}},
	{"no tones when it is rounded", placed("background:url("+stripes+") 0 0/60px 100px round", "hello"), map[string]string{"texts.0.o": `null`}},
	{"the tones of a photo", overImg("fill", ""), map[string]string{"texts.0.o": `{"e":2,"q":[[255,255,255,1],[255,255,255,1]]}`}},
	{"the tones of a photo that covers", overImg("cover", ""), map[string]string{"texts.0.o.q": `[[0,255,0,1],[0,255,0,1]]`}},
	{"the tones of a photo that covers, from its side", overImg("cover", "object-position:0 0"), map[string]string{"texts.0.o.q": `[[255,255,255,1],[255,255,255,1]]`}},
	{"the tones of a photo not so tall", overImg("contain", ""), map[string]string{"texts.0.o": `null`}},
	{"the tones of a photo not so tall, at its top", overImg("contain", "object-position:0 0"), map[string]string{"texts.0.o.q": `[[255,255,255,1],[255,255,255,1]]`}},
	{"no tones when it is spaced", placed("background:url("+stripes+") 0 0/60px 100px space", "hello"), map[string]string{"texts.0.o": `null`}},

	{"a drawing with a shape too long to ask of", drawing("", tallBar+`<polyline id=a stroke="#000"/><script>a.setAttribute("points","2,2 9,9 ".repeat(800))</script>`), map[string]string{"icons": `[]`}},
	{"a page as it was left", `<style>#a{transition:margin-left 99999s linear}</style><p id=a>one</p><script>onload=()=>{a.offsetWidth;a.style.marginLeft="900px"};__after=(r)=>JSON.stringify({...JSON.parse(r),toJSON:undefined,moved:parseFloat(getComputedStyle(a).marginLeft)>800,running:a.getAnimations().length})</script>`, map[string]string{"moved": `false`, "running": `1`}},
	{"what lists were given", `<script>Array.prototype.toJSON=function(){return 7};__after=(r)=>{const said=JSON.stringify([1]);delete Array.prototype.toJSON;return JSON.stringify({...JSON.parse(r),said})}</script>`, map[string]string{"said": `"7"`}},
	{"lines that end where they were written to", `<p style="font:10px/17px monospace;white-space:nowrap">one<br>two<br>six</p>`, map[string]string{"texts.0.r": `null`}},
	{"what a click goes through, after", `<style>*{transition:all 9s allow-discrete}</style><p id=a style="pointer-events:none">one</p><script>__after=(r)=>JSON.stringify({...JSON.parse(r),clicks:getComputedStyle(a).pointerEvents,running:a.getAnimations().length})</script>`, map[string]string{"clicks": `"none"`, "running": `0`}},
	{"what no click may reach", `<style>#b{pointer-events:none!important;position:absolute;inset:0}</style><p>one</p><div id=b></div>`, map[string]string{"texts.0.u.0": `[3,2,1,0]`}},
	{"words", `<p> one   two
 six </p>`, map[string]string{"texts.0.w": `"one two six"`, "texts.0.n": `11`, "texts.0.l": `true`, "texts.0.e": `2`, "texts.0.f": `null`, "all": `11`, "hidden": `0`, "veil": `-1`}},
	// ten lines of a word of ten, in letters all as wide
	{"lines of words", `<p style="font:10px/17px monospace;width:0">` + strings.Repeat("0123456789 ", 10) + `</p>`, map[string]string{"texts.0.r": `10`, "texts.0.m": `10`, "look.2.l": `17`, "texts.0.k": `null`}},
	{"a line of words", `<p>one two</p>`, map[string]string{"texts.0.r": `null`, "texts.0.m": `null`, "texts.0.s": `null`, "look.2.l": `0`}},
	{"a line with a link in it", `<p style="font:10px/17px monospace;width:0"><span style="white-space:nowrap">01234<a>56789</a>01234</span> <span style="color:red">0123456789</span></p>`, map[string]string{"texts.0.r": `null`}},
	{"lines with a link in them", `<p style="font:10px/17px monospace;width:0;white-space:pre">01234<a>56789</a>01234
0123</p>`, map[string]string{"texts.0.r": `null`}},
	{"lines from the right", `<p dir=rtl style="font:10px/17px monospace;width:0">` + strings.Repeat("0123456789 ", 10) + `</p>`, map[string]string{"texts.0.r": `10`, "texts.0.m": `10`}},
	{"lines with a word that is not theirs", `<p style="font:10px/17px monospace;width:21.5ch;margin:0">` + strings.Repeat("0123456789 <a>0</a> 01234567 ", 4) + `</p>`, map[string]string{"texts.0.r": `4`, "texts.0.m": `20`}},
	{"lines around what is wide", `<p>` + strings.Repeat(`a<b style="display:inline-block;width:900px"></b>b<br>`, 3) + `</p>`, map[string]string{"texts.0.r": `3`, "texts.0.m": `11`}},
	{"lines of Chinese and not", `<p style="width:3.5em">一二三四五六七八九</p><p style="width:3em">一二三 one two six</p>`, map[string]string{"texts.0.s": `true`, "texts.0.m": `3`, "texts.1.s": `null`}},
	{"vowels on letters", `<p>هَذِهِ</p>`, map[string]string{"texts.0.n": `3`}},
	{"letters made large", `<p style="transform:scale(2)">one</p><p style="transform:scale(.5)">two</p><p>six</p>`, map[string]string{"texts.0.z": `2`, "texts.1.z": `null`, "texts.2.z": `null`}},
	{"letters turned, and in what is made large", `<p style="transform:rotate(45deg);width:90px;height:90px">one</p><div style="scale:1.5"><p style="transform:rotate(20deg) scale(2)">two</p></div><p style="transform:scale(3,1)">six</p><p style="zoom:2">six</p>`, map[string]string{"texts.0.z": `null`, "texts.1.z": `3`, "texts.2.z": `null`, "texts.3.z": `2`}},
	{"words with their spaces", `<p style="font:10px/17px monospace;width:12.5ch">` + strings.Repeat(`<b style="display:inline-block">one&nbsp;</b>`, 9) + `</p>`, map[string]string{"texts.0.g": `2`, "texts.0.a": `35`, "texts.0.r": `3`}},
	{"words by themselves, two on a line", `<p style="font:10px/17px monospace;width:12.5ch">` + strings.Repeat(`<b>01234</b> `, 8) + `</p>`, map[string]string{"texts.0.a": `47`, "texts.0.r": `4`, "texts.0.m": `11`}},
	{"letters drawn as one", `<p style="font:16px/20px 'DejaVu Sans',sans-serif;width:60px">` + strings.Repeat(`<b>f</b><b>f</b><b>i</b> `, 8) + `</p>`, map[string]string{"texts.0.a": `31`}},
	{"letters and a space of no width", `<p style="font:16px/20px 'DejaVu Sans',sans-serif;width:60px">` + strings.Repeat(`<b>a</b><b>a</b><b>&#8203;</b> `, 12) + `</p>`, map[string]string{"texts.0.a": `null`}},
	{"letters and a hyphen not seen", `<p style="font:16px/20px 'DejaVu Sans',sans-serif;width:60px">` + strings.Repeat(`<b>a</b><b>a</b><b>&shy;</b> `, 12) + `</p>`, map[string]string{"texts.0.a": `null`}},
	{"letters and a letter drawn back", `<p style="font:16px/20px 'DejaVu Sans',sans-serif;width:60px">` + strings.Repeat(`<b>a</b><b>a</b><b style="letter-spacing:-1em">f</b> `, 12) + `</p>`, map[string]string{"texts.0.a": `null`}},
	{"words of two sizes", `<p style="font:10px/17px monospace;width:12.5ch">` + strings.Repeat(`<b>one</b> <b>two</b> <b>six</b> <b style="font-size:9px">six</b> `, 4) + `</p>`, map[string]string{"texts.0.g": `null`, "texts.4.g": `null`}},
	{"words by themselves", `<p style="font:10px/17px monospace;width:11ch"><b>0123456789</b> <b>01234</b><b>56789</b> <b>012</b><b>34</b><b>56789</b></p><p style="width:0"><b>one</b> <b>two</b> <b>six</b> <b>six</b></p>`, map[string]string{"texts.0.g": `2`, "texts.0.a": `32`, "texts.0.r": `3`, "texts.0.m": `10`, "texts.1.g": `null`, "texts.6.g": `null`}},
	{"what is written in", `<p contenteditable>a</p><p contenteditable=false>b</p>`, map[string]string{"els.2.f": `true`, "els.3.f": `null`}},
	{"letters beside others", `<p>a<sup>b</sup><span style="vertical-align:sub">c</span></p>`, map[string]string{"look.3.a": `true`, "look.4.a": `true`, "look.2.a": `null`}},
	{"fields not written in", `<input readonly><input style="visibility:hidden"><input type=password>`, map[string]string{"els.2.f": `null`, "els.3.f": `null`, "els.4.f": `true`}},
	{"scripts", `<p>one</p><p>مرحبا a</p><p>一二 a</p><p>12</p><p>ภาษา</p><p>한국어 a</p><p>٠١٢ ٣٤٥</p>`, map[string]string{"texts.0.c": `null`, "texts.1.c": `1`, "texts.2.c": `2`, "texts.3.c": `null`, "texts.4.c": `2`, "texts.5.c": `null`, "texts.6.c": `null`}},
	{"lines that are not stretched", `<style>p{text-align:justify}</style><p>한국어</p><p style="word-break:keep-all">한국어</p><p style="word-break:break-all">a</p><p style="white-space:pre-line">a
b
c</p>`, map[string]string{"texts.0.j": `null`, "texts.1.j": `1`, "texts.2.j": `null`, "texts.3.j": `3`}},
	{"lines a block ends", `<div style="text-align:justify">a<div>b</div>c<hr>d <i>e</i> f<br><br>g</div>`, map[string]string{"texts.0.j": `4`}},
	{"a font, corners and a border", `<p style="font-family:'Source Serif 4',serif;border-radius:4px 12px;border-bottom:2px solid red">a</p>`, map[string]string{"look.2.ff": `"Source Serif 4"`, "look.2.rad": `12`, "look.2.bc": `[255,0,0,1]`}},
	{"corners of a circle, and no border", `<p style="font-family:Arial;border-radius:50%">a</p>`, map[string]string{"look.2.ff": `"Arial"`, "look.2.rad": `10000`, "look.2.bc": `null`}},
	{"what opens over the page", `<ul role="menu"></ul><dialog open>a</dialog><div role="dialog">b</div><ul>c</ul><div popover role="menu" style="display:block">d</div>`, map[string]string{"els.6.y": `null`, "els.2.y": `1`, "els.3.y": `2`, "els.4.y": `2`, "els.5.y": `null`}},
	{"lines kept in a part", "<div style='text-align:justify'>a <span style='white-space:pre-line'>b\nc\nd</span></div>", map[string]string{"texts.0.j": `3`, "texts.1.j": `3`}},
	{"lines with links in boxes", `<p style="text-align:justify">a <a style="display:inline-flex">b</a> c <a style="display:inline-grid">d</a> e</p>`, map[string]string{"texts.0.j": `1`}},
	{"more lines than are looked at", `<p style="text-align:justify">` + strings.Repeat("a<br>", 2600) + `</p>`, map[string]string{"texts.0.j": `null`}},
	{"lines of words in boxes", `<style>b{display:inline-block}</style><h2 style="text-align:justify"><b>a</b> <b>b</b><br><b>c</b></h2>`, map[string]string{"texts.0.j": `2`, "texts.2.j": `2`}},
	{"tall letters of the first word alone", `<p style="font:10px/17px monospace;width:12.5ch">` + strings.Repeat(`<b style="display:inline-block">A</b> <b style="display:inline-block">loaf</b> `, 9) + `</p>`, map[string]string{"texts.0.v": `null`, "texts.0.a": `62`}},
	{"tall letters", `<p>OPEN DAILY 7am</p><p>ANSA We bake each loaf</p><p>12 34</p>`, map[string]string{"texts.0.v": `true`, "texts.1.v": `null`, "texts.2.v": `true`}},
	{"how letters are set", `<p>a</p><p style="letter-spacing:.1em;font-size:20px">a</p><p style="text-align:justify">a</p><p style="text-align:justify;-webkit-hyphens:auto;hyphens:auto">a</p><p style="text-align:justify">a&shy;b</p><p style="text-align:justify"><b>a</b><br></p><p style="letter-spacing:2%">a</p><p style="letter-spacing:2px;font-variant-caps:small-caps">a</p>`, map[string]string{"look.2.ls": `null`, "look.3.ls": `2`, "texts.0.j": `null`, "texts.2.j": `1`, "texts.3.j": `null`, "texts.4.j": `null`, "texts.5.j": `1`, "look.9.ls": `0.32`, "look.10.ls": `null`}},
	{"capitals", `<p>ONE TWO</p><p style="text-transform:uppercase">one</p><p>One</p><p>123</p><p>一二</p>`, map[string]string{"texts.0.k": `6`, "texts.1.k": `3`, "texts.2.k": `null`, "texts.3.k": `null`, "texts.4.k": `null`}},
	{"fields", `<input><textarea></textarea><select></select><input type=checkbox><input type=submit value=a><button>b</button><input type=range>`, map[string]string{"els.2.f": `true`, "els.3.f": `true`, "els.4.f": `true`, "els.5.f": `null`, "els.6.f": `null`, "els.7.f": `null`, "els.8.f": `null`}},
	{"a sign", `<p>✳ — •</p>`, map[string]string{"texts.0.l": `false`}},
	{"many words", `<p>` + strings.Repeat("0123456789", 6) + `</p>`, map[string]string{"texts.0.w": `"` + strings.Repeat("0123456789", 4) + `"`, "texts.0.n": `60`}},
	{"a page that takes the text of all", `<p aria-label="one two"><span aria-hidden=true>one</span> <span aria-hidden=true>two</span></p><script>Object.defineProperty(Node.prototype,"textContent",{get(){throw 1}})</script>`, map[string]string{"left": `0`, "texts.1.w": `"two"`}},
	{"more than is looked at by a name", `<div aria-label="x"><b aria-hidden=true>` + strings.Repeat("<!---->", 20001) + `x</b></div>`, map[string]string{"unseen": `1`}},
	{"words nobody hears", `<p aria-hidden=true>one</p><p>two</p>`, map[string]string{"texts.0.w": `"two"`, "all": `3`}},
	{"words written", `<input value="written"><input type=password value="secret"><textarea>other</textarea>`, map[string]string{"texts.0.w": `"written"`, "texts.0.f": `true`, "texts.1.w": `"other"`, "texts.2": `null`}},
	{"words not shown", `<p>one</p><div style="opacity:0"><p>seventh</p></div>`, map[string]string{"all": `10`, "hidden": `7`, "veil": `3`, "texts.1": `null`}},
	{"words not visible", `<p>one</p><p style="visibility:hidden">seventh</p>`, map[string]string{"hidden": `7`, "veil": `3`}},
	{"words hardly shown", `<p style="opacity:.03">seventh</p>`, map[string]string{"hidden": `0`, "texts.0.n": `7`}},
	{"words waiting over the page", `<div style="opacity:0;position:fixed"><p>seventh</p></div>`, map[string]string{"hidden": `0`, "veil": `-1`, "all": `7`}},
	{"words in a tab", `<div><p style="opacity:0;height:20px;margin:0">seventh</p><p style="margin:-20px 0 0;height:20px">eighth</p></div>`, map[string]string{"hidden": `0`}},
	{"words hidden beside others", `<div><p style="opacity:0;height:20px;margin:0">seventh</p><p style="margin:-9px 0 0;height:20px">eighth</p></div>`, map[string]string{"hidden": `7`}},
	{"words in a window that waits", `<div role=dialog style="opacity:0">seventh</div><div role=tooltip style="opacity:0">seventh</div><div role=tabpanel style="opacity:0">seventh</div><div role=menu style="opacity:0">seventh</div>`, map[string]string{"all": `28`, "hidden": `0`}},
	{"words in what is closed and clipped", `<div style="overflow:clip;height:2px"><p style="opacity:0">seventh</p></div>`, map[string]string{"hidden": `0`}},
	{"words in what is low and lets out", `<div style="height:2px"><p style="opacity:0">seventh</p></div>`, map[string]string{"hidden": `7`}},
	{"words seen while passing", `<p id=a>seventh</p><p id=b style="opacity:0">eighth</p><script>__passing();a.style.opacity=0</script>`, map[string]string{"hidden": `6`, "all": `13`}},
	{"words in what is closed", `<div style="overflow:hidden;height:2px"><p style="opacity:0">seventh</p></div>`, map[string]string{"hidden": `0`}},

	{"a control", `<button aria-label=" Open  now ">x</button><button disabled title=b></button><a href=# title=Home></a>`, map[string]string{"els.2.k": `true`, "els.2.w": `"Open now"`, "els.2.x": `null`, "els.3.x": `true`, "els.3.w": `"b"`, "els.4.w": `"Home"`, "els.2.i": `null`}},
	{"links in a sentence and not", `<p>go! <a href=#>here</a></p><p><a href=#>one</a></p><p>go! <a href=# style="display:inline-block">here</a></p><a>x</a>`, map[string]string{"els.3.i": `true`, "els.5.i": `null`, "els.5.k": `true`, "els.7.i": `null`, "els.8.k": `null`}},
	{"a tick and its words", `<label><input type=checkbox>one</label><input type=checkbox>`, map[string]string{"els.3.k": `null`, "els.4.k": `true`}},
	{"a choice, a file and their words", `<label><input type=radio>one</label><label><input type=file>two</label>`, map[string]string{"els.3.k": `null`, "els.5.k": `null`}},
	{"a long name", `<button>` + strings.Repeat("0123456789", 6) + `</button>`, map[string]string{"els.2.w": `"` + strings.Repeat("0123456789", 4) + `"`}},
	{"a picture that is only seen", `<img alt="Room" style="pointer-events:none"><img alt="Room">`, map[string]string{"els.2.o": `true`, "els.3.o": `null`}},
	{"marks of its own", `<div id=a></div><script>for(const m of ["7","x7","7x","1234567890"])a.append(Object.assign(document.createElement("p"),{}));[...a.children].forEach((p,i)=>p.setAttribute("data-wd-at",["7","x7","7x","1234567890"][i]))</script>`, map[string]string{"els.3.r": `7`, "els.4.r": `-1`, "els.5.r": `-1`, "els.6.r": `-1`}},
	{"one that moves", `<style>@keyframes a{to{color:red}}</style><p style="animation:a 9s infinite">one</p><p>two</p>`, map[string]string{"els.2.a": `true`, "els.3.a": `null`}},

	{"a page that fits", placed("", ""), map[string]string{"side": `false`, "wide": `1280`, "rtl": `false`, "dark": `false`}},
	{"a page too wide", placed("left:1200px", ""), map[string]string{"side": `true`, "wide": `1400`}},
	{"a page too wide that hides it", `<style>html{overflow-x:hidden}</style>` + placed("left:1200px", ""), map[string]string{"side": `false`}},
	{"a page too wide whose body hides it", `<style>body{overflow-x:clip}</style>` + placed("left:1200px", ""), map[string]string{"side": `false`}},
	{"a page too wide whose body has hidden it", `<style>body{overflow-x:hidden}</style>` + placed("left:1200px", ""), map[string]string{"side": `false`}},
	{"a page too wide that shows it", `<style>html{overflow-x:auto}body{overflow-x:hidden}</style>` + placed("left:1200px", ""), map[string]string{"side": `true`}},
	{"a page read from the right", `<style>body{direction:rtl}</style>`, map[string]string{"rtl": `true`}},
	{"a dark page", `<style>:root{color-scheme:dark}</style>`, map[string]string{"dark": `true`}},

	{"two texts in a place", placed("", "one") + placed("", "two"), map[string]string{"pairs": `[{"a":0,"b":1,"u":[3,2,0]}]`}},
	{"two texts side by side", placed("", "one") + placed("left:300px", "two"), map[string]string{"pairs": `[]`}},
	{"what is at the ends of a text", `<p style="width:max-content;font-size:40px;position:relative">words to be read<b style="position:absolute;right:0;top:0;width:25%;height:100%"></b></p>`, map[string]string{"texts.0.u.0.0": `2`, "texts.0.u.1.0": `2`, "texts.0.u.2.0": `3`}},
	{"a text with something at its left end", `<p style="width:max-content;font-size:40px;position:relative">words to be read<b style="position:absolute;left:0;top:0;width:25%;height:100%"></b></p>`, map[string]string{"texts.0.u.0.0": `2`, "texts.0.u.1.0": `3`, "texts.0.u.2.0": `2`}},
	// letters are 14 tall in a font of 20
	{"letters that touch", overlaid20(0, 10.5), map[string]string{"pairs": `[]`}},
	{"letters one on the other in part", overlaid20(0, 9.5), map[string]string{"pairs.0.a": `0`, "pairs.0.b": `1`}},
	{"words that touch", overlaid20(-3, 0), map[string]string{"pairs": `[]`}},
	{"words one on the other at an end", overlaid20(-15, 0), map[string]string{"pairs.0.a": `0`, "pairs.0.b": `1`}},
	{"what is put behind the body", `<style>body{background:#fff}</style><div style="position:fixed;inset:0;z-index:-1"></div><p>one</p>`, map[string]string{"texts.0.u.0": `[3,2,1,0]`}},
	{"what is put behind the page", `<style>html{background:#fff}</style><div style="position:fixed;inset:0;z-index:-1"></div><p>one</p>`, map[string]string{"texts.0.u.0": `[3,1,2,0]`}},
	{"a short text has no ends", placed("", "a"), map[string]string{"texts.0.u.0.0": `2`, "texts.0.u.1": `null`}},
}

// manyShades has 501 of them, no two the same.
var manyShades = func() string {
	var b strings.Builder
	for i := range 501 {
		fmt.Fprintf(&b, `<i style="background:linear-gradient(rgb(%d,%d,0),blue)"></i>`, i%250, i/250)
	}
	return b.String()
}()

func TestMeasured(t *testing.T) {
	if testing.Short() {
		t.Skip("opens browsers")
	}
	var pages []drawn
	want := map[string]map[string]string{}
	for _, x := range measuredPages {
		pages = append(pages, drawn{name: x.name, body: x.body})
		want[x.name] = x.want
	}
	inEngines(t, pages, func(t *testing.T, measures string, p drawn) {
		var all map[string]any
		if err := json.Unmarshal([]byte(measures), &all); err != nil {
			t.Fatalf("%v: %.300s", err, measures)
		}
		for path, told := range want[p.name] {
			var x any
			if err := json.Unmarshal([]byte(told), &x); err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			if got := reach(all, path); !alike(got, x) {
				said, _ := json.Marshal(got)
				t.Errorf("%s is %s, want %s", path, said, told)
			}
		}
	})
}

// reach is what is at a path of the measures, nil for nothing.
func reach(all map[string]any, path string) any {
	steps := strings.Split(path, ".")
	if steps[0] == "look" { // the style of an element
		steps = append([]string{"styles", fmt.Sprint(reach(all, "els."+steps[1]+".s"))}, steps[2:]...)
	}
	var x any = all
	for _, step := range steps {
		switch in := x.(type) {
		case map[string]any:
			x = in[step]
		case []any:
			if i, err := strconv.Atoi(step); err != nil || i >= len(in) {
				return nil
			}
			i, _ := strconv.Atoi(step)
			x = in[i]
		default:
			return nil
		}
	}
	return x
}

// alike says whether two measures are the same, but for how they are rounded.
func alike(a, b any) bool {
	switch x := a.(type) {
	case float64:
		y, ok := b.(float64)
		return ok && math.Abs(x-y) < 0.021
	case []any:
		y, ok := b.([]any)
		return ok && slices.EqualFunc(x, y, alike)
	case map[string]any:
		y, ok := b.(map[string]any)
		return ok && maps.EqualFunc(x, y, alike)
	}
	return a == b
}
