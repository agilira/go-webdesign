// motion_test.go: how a page moves, and what of it is in the way of who uses it
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
)

var (
	slowly  = []float64{0.42, 0, 1, 1}
	quickly = []float64{0, 0, 0.58, 1}
)

// moved gives an element a way to move, the only one of the page.
func (p *made) moved(el int, m is) {
	p.more["motions"] = []any{m}
	p.els[el].(is)["m"] = 1
}

// eased is a button that changes so when it is pointed at.
func eased(p *made, how is, more ...any) {
	e := is{"p": "background-color", "d": 200, "e": quickly, "a": []string{"background-color"}}
	maps.Copy(e, how)
	p.moved(button(p, more...), is{"t": []any{e}})
}

// playing is a box of so many px with some words, that moves so by itself.
func playing(p *made, wide float64, how is, more ...any) int {
	a := is{"p": []string{"transform"}, "d": 8000, "n": 0, "g": 400}
	maps.Copy(a, how)
	b := at{0, 100, wide, wide / 8}
	in := p.el(0, "section", at{0, 100, 1280, 200})
	e := p.el(in, "div", b, more...)
	p.text(e, "Bread, salt and oil", b)
	p.moved(e, is{"a": []any{a}})
	return e
}

// windowed is a page on a phone, that says so of its window.
func windowed(p *made, says string) { p.more["w"] = 390; p.more["port"] = is{"r": 0, "c": says} }

// unseenButton is one so opaque that is there for the key and the finger.
func unseenButton(p *made, by float64, in is, how ...any) int {
	box := p.el(0, "div", at{100, 80, 300, 200}, styled{"o": by}, in)
	return p.el(box, "a", at{100, 100, 100, 40}, append([]any{is{"k": true, "w": "Rename", "h": true}}, how...)...)
}

func photosGoBy(p *made, n int) {
	e := playing(p, 800, nil)
	p.texts = nil
	for range n {
		p.pictures = append(p.pictures, is{"e": p.el(e, "img", at{0, 100, 90, 60}), "w": 90, "h": 60, "bw": 90, "bh": 60})
	}
}

func roundBox(p *made, tag string, wide, tall float64, how ...any) int {
	e := p.el(0, tag, at{100, 100, wide, tall}, append([]any{styled{"b": grey(90), "ov": true, "rad": 1e4}, is{"w": "Ada", "c": true}}, how...)...)
	if tag != "img" {
		p.text(e, "AL", at{110, 110, 20, 20})
	}
	return e
}

func unsized(p *made, more is) {
	picture1(p, 1600, 900, 800, 450, "fill")
	p.text(0, "Bread", at{0, 460, 60, 20})
	maps.Copy(p.pictures[0].(is), more)
}

var motionEdges = []edge{
	{"how long a button takes", "moves-slow", []float64{301, 900}, []float64{300, 150}, func(p *made, v float64) { eased(p, is{"d": v}) }},
	{"how tall what is slow is", "moves-slow", []float64{80, 40}, []float64{81, 400}, func(p *made, v float64) { eased(p, is{"d": 600}, is{"b": at{0, 0, 300, v}}) }},
	{"how far what goes on goes", "moves-endless", []float64{48, 900}, []float64{47, 0}, func(p *made, v float64) { playing(p, 800, is{"g": v}) }},
	{"how large what turns is", "moves-always", []float64{137, 800}, []float64{136, 20}, func(p *made, v float64) { playing(p, v, is{"g": 0}, is{"b": at{0, 0, v, v}}) }},
	{"how much a page may grow", "zoom-barred", []float64{1, 1.9}, []float64{2, 5}, func(p *made, v float64) { windowed(p, "maximum-scale="+fmt.Sprint(v)) }},
	{"a window as wide", "zoom-barred", []float64{390, 500}, []float64{501, 1280}, func(p *made, v float64) { windowed(p, "user-scalable=no"); p.more["w"] = v }},
	{"how opaque a button is", "control-unseen", []float64{0, 0.04}, []float64{0.05, 1}, func(p *made, v float64) { unseenButton(p, v, nil) }},
	{"how wide a round photo is", "round-squashed", []float64{37, 43, 60}, []float64{38.5, 40, 41.5, 61}, func(p *made, v float64) { roundBox(p, "img", v, 40) }},
	{"how wide a larger round photo is", "round-squashed", []float64{95, 105}, []float64{97, 100, 103}, func(p *made, v float64) { roundBox(p, "img", v, 100) }},
	{"how large a round photo is", "round-squashed", []float64{128}, []float64{129, 400}, func(p *made, v float64) { roundBox(p, "img", v, v*0.8) }},
	{"how round a photo in px is", "round-squashed", []float64{24, 9999}, []float64{23, 8}, func(p *made, v float64) { roundBox(p, "img", 48, 40, styled{"ov": nil, "rad": v}) }},
	{"how large a photo with no size is", "image-unsized", []float64{80, 800}, []float64{79, 20}, func(p *made, v float64) { unsized(p, is{"r": 1, "bw": v}) }},
}

var motionCases = []oneCase{
	{"says how long it takes", "moves-slow", `"Reserve" takes 600 ms to answer`, func(p *made) { eased(p, is{"d": 600}) }},
	{"slow in what nothing asks for", "moves-slow", "", func(p *made) { eased(p, is{"d": 600, "a": nil}) }},
	{"slow, and no button", "moves-slow", "", func(p *made) { eased(p, is{"d": 600}, is{"k": nil}) }},

	{"begins slowly", "moves-late", `"Reserve" begins slowly`, func(p *made) { eased(p, is{"e": slowly}) }},
	{"begins at once", "moves-late", "", func(p *made) { eased(p, nil) }},
	{"in steps", "moves-late", "", func(p *made) { eased(p, is{"e": nil}) }},
	{"begins slowly, with nothing that asks", "moves-late", "", func(p *made) { eased(p, is{"e": slowly, "a": nil}) }},
	{"comes in slowly", "moves-late", "begins slowly", func(p *made) { playing(p, 800, is{"e": slowly, "n": 1, "c": true, "p": []string{"opacity"}}) }},
	{"goes away slowly", "moves-late", "", func(p *made) { playing(p, 800, is{"e": slowly, "n": 1, "p": []string{"opacity"}}) }},
	{"comes in slowly as it scrolls", "moves-late", "", func(p *made) { playing(p, 800, is{"e": slowly, "n": 1, "c": true, "d": 0}) }},
	{"begins slowly, switched off", "moves-late", "", func(p *made) { eased(p, is{"e": slowly}, is{"x": true}) }},
	{"goes on and on", "moves-late", "", func(p *made) { playing(p, 800, is{"e": slowly, "c": true}) }},

	{"all", "moves-all", "whatever changes in it", func(p *made) { eased(p, is{"p": "all"}) }},
	{"one thing", "moves-all", "", func(p *made) { eased(p, nil) }},

	{"a button that grows", "moves-layout", `"Reserve" changes its padding`, func(p *made) {
		eased(p, is{"p": "all", "a": []string{"color", "padding-left"}})
	}},
	{"a field that grows", "moves-layout", "", func(p *made) { eased(p, is{"a": []string{"width"}}, is{"f": true}) }},
	{"a button that turns", "moves-layout", "", func(p *made) { eased(p, is{"a": []string{"transform", "border-top-color"}}) }},
	{"a button with a line that grows", "moves-layout", "its border", func(p *made) { eased(p, is{"a": []string{"border-top-width"}}) }},
	{"a box that opens", "moves-layout", "", func(p *made) { eased(p, is{"p": "height", "a": nil}, is{"k": nil}) }},
	{"a drawer by its side", "moves-layout", "its left", func(p *made) { eased(p, is{"p": "left", "a": nil}, is{"k": nil}, styled{"p": "fixed"}) }},
	{"a link that comes from over the page", "moves-layout", "", func(p *made) { eased(p, is{"p": "all", "a": []string{"top"}}, styled{"p": "absolute"}) }},
	{"a link at its side", "moves-layout", "", func(p *made) { eased(p, is{"p": "top", "a": nil}, styled{"p": "absolute"}) }},
	{"a bar that fills", "moves-layout", "", func(p *made) { playing(p, 800, is{"p": []string{"width"}}) }},
	{"a box in its place", "moves-layout", "", func(p *made) { eased(p, is{"p": "left", "a": nil}, is{"k": nil}) }},
	{"played by its margin", "moves-layout", "its margin", func(p *made) { playing(p, 800, is{"p": []string{"margin-left"}}) }},
	{"opened by its height", "moves-layout", "", func(p *made) { playing(p, 800, is{"p": []string{"height"}}) }},

	{"moves for all", "moves-always", "who asked", func(p *made) { playing(p, 800, is{"n": 1}) }},
	{"moves less for who asks", "moves-always", "", func(p *made) { playing(p, 800, nil); p.more["calm"] = true }},
	{"a style that cannot be read", "moves-always", "", func(p *made) { playing(p, 800, nil); p.more["sealed"] = true }},
	{"only fades", "moves-always", "", func(p *made) { playing(p, 800, is{"p": []string{"opacity", "color"}}) }},
	{"moves, and is not seen", "moves-always", "", func(p *made) { playing(p, 800, nil, styled{"s": true}) }},
	{"turns", "moves-always", "who asked", func(p *made) { playing(p, 800, is{"p": []string{"rotate"}}) }},
	{"grows", "moves-always", "who asked", func(p *made) { playing(p, 800, is{"p": []string{"scale"}}) }},
	{"follows a line", "moves-always", "who asked", func(p *made) { playing(p, 800, is{"p": []string{"offset-distance"}}) }},
	{"moves by its side", "moves-always", "who asked", func(p *made) { playing(p, 800, is{"p": []string{"left"}}) }},
	{"a style that is not told", "moves-always", "", func(p *made) { playing(p, 800, nil); p.more["vague"] = true }},
	{"small, and once", "moves-always", "who asked", func(p *made) { playing(p, 40, is{"n": 1}) }},

	{"goes on without end", "moves-endless", "never stops", func(p *made) { playing(p, 800, nil) }},
	{"goes by the scroll", "moves-endless", "", func(p *made) { playing(p, 800, is{"d": 0}) }},
	{"a style that is not told, without end", "moves-endless", "", func(p *made) { playing(p, 800, nil); p.more["vague"] = true }},
	{"beside a link in a sentence", "moves-endless", "never stops", func(p *made) {
		p.el(p.parents[playing(p, 800, nil)], "a", at{0, 250, 60, 20}, is{"k": true, "i": true, "w": "terms"})
	}},
	{"beside a box to tick", "moves-endless", "", func(p *made) { p.el(p.parents[playing(p, 800, nil)], "input", at{0, 250, 20, 20}) }},
	{"beside a button three boxes out", "moves-endless", "", func(p *made) {
		p.el(0, "main", at{0, 0, 1280, 700})
		in := p.el(p.el(1, "section", at{0, 0, 1280, 600}), "div", at{0, 0, 1280, 500})
		e := playing(p, 800, nil)
		p.els[p.parents[e]].(is)["p"], p.parents[e] = in, in
		p.els[e].(is)["p"] = in
		p.el(1, "button", at{0, 650, 60, 40}, is{"k": true, "w": "Pause"})
	}},
	{"with an ornament in it", "moves-endless", "", func(p *made) {
		e := playing(p, 800, nil)
		p.texts = nil
		p.pictures = append(p.pictures, is{"e": p.el(e, "img", at{0, 100, 90, 60}, is{"o": true}), "w": 90, "h": 60, "bw": 90, "bh": 60})
	}},
	{"with a photo in it", "moves-endless", "", func(p *made) { photosGoBy(p, 1) }},
	{"with two photos in it", "moves-endless", "never stops", func(p *made) { photosGoBy(p, 2) }},
	{"goes on for a while", "moves-endless", "", func(p *made) { playing(p, 800, is{"n": 1}) }},
	{"stops when pointed at", "moves-endless", "", func(p *made) { playing(p, 800, is{"z": true}) }},
	{"beside a button", "moves-endless", "", func(p *made) {
		e := playing(p, 800, nil)
		p.el(p.parents[e], "button", at{0, 250, 60, 40}, is{"k": true, "w": "Pause"})
	}},
	{"beside a button of the page", "moves-endless", "never stops", func(p *made) { button(p); playing(p, 800, nil) }},
	{"with a button in it", "moves-endless", "never stops", func(p *made) {
		p.el(playing(p, 800, nil), "a", at{0, 100, 60, 40}, is{"k": true, "w": "Bread"})
	}},
	{"with nothing in it", "moves-endless", "", func(p *made) { playing(p, 800, nil); p.texts = nil }},
	{"a style that cannot be read, without end", "moves-endless", "", func(p *made) { playing(p, 800, nil); p.more["sealed"] = true }},
	{"an old marquee", "moves-endless", "never stops", func(p *made) { playing(p, 800, is{"p": nil}) }},

	{"no fingers", "zoom-barred", "cannot be made larger", func(p *made) { windowed(p, "width=device-width, user-scalable = NO") }},
	{"no fingers, in figures", "zoom-barred", "cannot be made larger", func(p *made) { windowed(p, "user-scalable=0") }},
	{"fingers", "zoom-barred", "", func(p *made) { windowed(p, "width=device-width, initial-scale=1, user-scalable=yes") }},
	{"a scale that is none", "zoom-barred", "", func(p *made) { windowed(p, "maximum-scale=large") }},
	{"a scale under nothing", "zoom-barred", "", func(p *made) { windowed(p, "maximum-scale=-1") }},
	{"the last is that which counts", "zoom-barred", "", func(p *made) { windowed(p, "maximum-scale=1, maximum-scale=5") }},

	{"not seen, and there", "control-unseen", `"Rename" is not seen`, func(p *made) { unseenButton(p, 0, nil) }},
	{"two not seen", "control-unseen", "and 1 more", func(p *made) {
		e := unseenButton(p, 0, nil)
		p.el(p.parents[e], "a", at{100, 150, 100, 40}, is{"k": true, "w": "Move", "h": true})
	}},
	{"not there for a key", "control-unseen", "", func(p *made) { unseenButton(p, 0, nil, is{"h": nil}) }},
	{"not there by its style", "control-unseen", "", func(p *made) { unseenButton(p, 0, nil, styled{"s": true}) }},
	{"seen when pointed at", "control-unseen", "", func(p *made) { unseenButton(p, 0, is{"v": true}) }},
	{"over all of an item of a menu not seen", "control-unseen", "is not seen", func(p *made) {
		e := unseenButton(p, 0, nil)
		p.els[e].(is)["b"] = p.els[p.parents[e]].(is)["b"]
		p.styles[e].(styled)["p"] = "absolute"
	}},
	{"switched off", "control-unseen", "", func(p *made) { unseenButton(p, 0, nil, is{"x": true}) }},
	{"by a style that is not told", "control-unseen", "", func(p *made) { unseenButton(p, 0, nil); p.more["vague"] = true }},
	{"by two that are faint", "control-unseen", "", func(p *made) { unseenButton(p, 0.2, nil, styled{"o": 0.2}) }},
	{"a button as large as what it is in", "control-unseen", "is not seen", func(p *made) {
		card := p.el(0, "div", at{100, 100, 300, 40})
		p.el(card, "a", at{100, 100, 300, 40}, styled{"o": 0}, is{"k": true, "w": "Read", "h": true})
	}},
	{"on its way", "control-unseen", "", func(p *made) { unseenButton(p, 0, nil, is{"a": true}) }},
	{"a field over a drawing", "control-unseen", "", func(p *made) { p.els[unseenButton(p, 0, nil)].(is)["t"] = "input" }},
	{"by a style that cannot be read", "control-unseen", "", func(p *made) { unseenButton(p, 0, nil); p.more["sealed"] = true }},
	{"a link laid over all its card", "control-unseen", "", func(p *made) {
		card := p.el(0, "div", at{100, 100, 300, 200})
		p.el(card, "a", at{100, 100, 300, 200}, styled{"o": 0, "p": "absolute"}, is{"k": true, "w": "Read", "h": true})
	}},

	{"says how wide and tall", "round-squashed", `"Ada" is round, and 32 x 40 px`, func(p *made) { roundBox(p, "img", 32, 40) }},
	{"letters in an oval", "round-squashed", "is round, and 32 x 40 px", func(p *made) { roundBox(p, "span", 32, 40) }},
	{"a pill", "round-squashed", "", func(p *made) { roundBox(p, "span", 50, 40, styled{"ov": nil, "rad": 9999}) }},
	{"an oval with nothing in it", "round-squashed", "", func(p *made) { roundBox(p, "span", 32, 40); p.texts = nil }},
	{"an oval on purpose", "round-squashed", "", func(p *made) { roundBox(p, "span", 32, 40, is{"c": nil}) }},
	{"an oval on its way", "round-squashed", "", func(p *made) { roundBox(p, "img", 32, 40, is{"a": true}) }},
	{"a dot", "round-squashed", "", func(p *made) { roundBox(p, "img", 12, 15) }},
	{"a drawing in an oval", "round-squashed", "is round", func(p *made) {
		e := roundBox(p, "span", 32, 40)
		p.texts = nil
		p.icons = append(p.icons, is{"e": p.el(e, "svg", at{106, 110, 20, 20}), "h": e, "d": at{106, 110, 20, 20}, "m": []float64{116, 120}})
	}},
	{"a photo a little round", "round-squashed", "", func(p *made) { roundBox(p, "img", 32, 40, styled{"ov": nil}) }},

	{"no size said", "image-unsized", "says nothing of its shape", func(p *made) { unsized(p, is{"r": 1}) }},
	{"the size to say", "image-unsized", `width="1600" height="900"`, func(p *made) { unsized(p, is{"r": 1}) }},
	{"a size said", "image-unsized", "", func(p *made) { unsized(p, nil) }},
	{"nothing under it", "image-unsized", "", func(p *made) { unsized(p, is{"r": 1}); p.texts = nil }},
	{"a text out of what holds it", "image-unsized", "", func(p *made) {
		e := p.el(0, "div", at{0, 0, 800, 450})
		unsized(p, is{"r": e + 1})
	}},
	{"a text at its left", "image-unsized", "", func(p *made) {
		unsized(p, is{"r": 1})
		p.els[1].(is)["b"] = at{400, 0, 800, 450}
	}},
	{"a text that stays in its place", "image-unsized", "", func(p *made) {
		unsized(p, is{"r": 1})
		bar := p.el(0, "div", at{0, 460, 800, 40}, styled{"p": "fixed"})
		p.texts[0].(is)["e"] = bar
	}},
	{"a text beside it", "image-unsized", "", func(p *made) {
		unsized(p, is{"r": 1})
		p.texts[0].(is)["b"] = []at{{820, 460, 60, 20}}
	}},
	{"one that did not come", "image-unsized", "", func(p *made) { unsized(p, is{"r": 1, "q": 1}) }},
}

// What is only advice comes last.
func TestAdviceGoesLast(t *testing.T) {
	p := newPage()
	eased(p, is{"d": 600})
	b := at{0, 300, 300, 20}
	p.text(p.el(0, "p", b, styled{"f": 9}), "Bread and salt", b)
	r := p.check(t)
	if n := len(r.Findings); n < 2 || r.Findings[n-1].Level != Advice || r.Findings[0].Level != Flaw {
		t.Error(r)
	}
}

// Advice is a rule until the user asks for something else: it is said once,
// before the first of it, and only when there is some.
func TestAdviceYieldsToTheUser(t *testing.T) {
	p := newPage()
	b := at{0, 300, 300, 20}
	p.text(p.el(0, "p", b, styled{"f": 9}), "Bread and salt", b)
	if r := p.check(t); strings.Contains(r.String(), yields) {
		t.Errorf("with no advice:\n%s", r)
	}
	eased(p, is{"p": "all", "d": 600})
	r := p.check(t).String()
	flaw, line, advice := strings.Index(r, "is written at"), strings.Index(r, yields), strings.Index(r, "takes 600 ms")
	if strings.Count(r, yields) != 1 || flaw < 0 || line < flaw || advice < line {
		t.Error(r)
	}
}

// A page that moves everywhere is told of once.
func TestMotionToldOnce(t *testing.T) {
	p := newPage()
	p.more["motions"] = []any{is{"t": []any{is{"p": "all", "d": 200, "e": quickly}}}}
	for i := range 30 {
		p.el(0, "div", at{0, 20 * float64(i), 100, 10}, is{"m": 1, "r": i})
	}
	r := p.check(t)
	if len(r.Findings) != 1 || r.Findings[0].Count != 30 {
		t.Error(r)
	}
}

// Of a style that cannot be read, one is told.
func TestSealedIsTold(t *testing.T) {
	p := newPage()
	for _, why := range []string{"sealed", "vague"} {
		p.more["sealed"], p.more["vague"] = why == "sealed", why == "vague"
		if r := p.check(t); !r.Sealed || !strings.Contains(r.String(), "cannot be read") {
			t.Errorf("%s: %s", why, r)
		}
	}
}

// So are the shades left out, and what else there is to say is said.
func TestUntoldIsTold(t *testing.T) {
	p := newPage()
	p.more["untold"] = 3
	shaded(p, shadow(4, 4, 0, 0, black))
	if r := p.check(t); r.Untold != 3 || r.Left != 0 || !strings.Contains(r.String(), "3 shades and shadows were not looked at") || said(r, "shadow-hard") == nil {
		t.Error(r)
	}
}

func TestHalfWay(t *testing.T) {
	for name, x := range map[string]struct {
		curve []float64
		want  float64
	}{
		"linear": {[]float64{0, 0, 1, 1}, 0.5},
		"in":     {slowly, 0.3154},
		"out":    {quickly, 0.6846},
		"in-out": {[]float64{0.42, 0, 0.58, 1}, 0.5},
		"ease":   {[]float64{0.25, 0.1, 0.25, 1}, 0.8024},
	} {
		if got := halfWay(x.curve); math.Abs(got-x.want) > 0.001 {
			t.Errorf("%s: %v, want %v", name, got, x.want)
		}
	}
}

func TestMotionRefused(t *testing.T) {
	many := make([]any, 9)
	for i := range many {
		many[i] = is{"p": "all"}
	}
	for name, spoil := range map[string]func(p *made){
		"a motion that is not there": func(p *made) { p.el(0, "p", at{}, is{"m": 1}) },
		"one before the first":       func(p *made) { p.el(0, "p", at{}, is{"m": -1}) },
		"half a curve":               func(p *made) { eased(p, is{"e": []float64{0, 1}}) },
		"a curve back in time":       func(p *made) { eased(p, is{"e": []float64{-1, 0, 1, 1}}) },
		"a time under nothing":       func(p *made) { eased(p, is{"d": -1}) },
		"times under nothing":        func(p *made) { playing(p, 80, is{"n": -1}) },
		"half a curve that plays":    func(p *made) { playing(p, 80, is{"e": []float64{0, 1}}) },
		"held by nothing":            func(p *made) { unsized(p, is{"r": 99}) },
		"held by less":               func(p *made) { unsized(p, is{"r": -1}) },
		"too far":                    func(p *made) { playing(p, 80, is{"g": 1e9}) },
		"too many":                   func(p *made) { p.more["motions"] = []any{is{"t": many}} },
		"too many answers": func(p *made) {
			p.more["motions"] = []any{is{"t": []any{is{"p": "all", "a": slices.Repeat([]string{"color"}, 13)}}}}
		},
		"too much changed": func(p *made) {
			p.more["motions"] = []any{is{"a": []any{is{"p": slices.Repeat([]string{"color"}, 13)}}}}
		},
	} {
		p := newPage()
		spoil(p)
		if _, err := Check(p.data(t), Options{}); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
}
