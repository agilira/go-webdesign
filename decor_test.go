// decor_test.go: what a page is dressed with, and nobody chose
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"maps"
	"slices"
	"testing"
)

var (
	blue  = []float64{59, 130, 246, 1}
	gone  = []float64{0, 0, 0, 0}
	night = []float64{11, 13, 19, 1}
)

func dim(c []float64, by float64) []float64 { return []float64{c[0], c[1], c[2], by} }

// plate is a box of 300 x 160 with a word in it, on the page.
func plate(p *made, how ...any) int {
	b := at{100, 100, 300, 160}
	e := p.el(0, "div", b, append([]any{styled{"b": grey(240)}}, how...)...)
	p.text(e, "Bread", at{130, 130, 60, 20})
	return e
}

// striped is a card with a line of so many px on its left, and one on the others.
func striped(p *made, px, others float64, how ...any) int {
	return plate(p, append([]any{styled{"n": []float64{others, others, others, px}, "es": blue, "rad": 12}}, how...)...)
}

func shadow(x, y, soft, more float64, c []float64) is {
	return is{"d": []float64{x, y, soft, more}, "c": c}
}

func shaded(p *made, c is, how ...any) int {
	return plate(p, append([]any{styled{"sh": []any{c}}}, how...)...)
}

// onNight makes the page dark.
func onNight(p *made) { p.styles[0].(styled)["b"] = night }

// washed is a wide box with something painted on it, and a text over.
func washed(p *made, b at, all ...any) int {
	p.more["laid"] = []any{all}
	e := p.el(0, "section", b, styled{"gr": 1, "i": true, "z": true})
	p.text(e, "Bread", at{b[0] + 20, b[1] + 20, 60, 20})
	return e
}

func haloOf(c []float64) is { return is{"k": 2, "q": [][]float64{c, gone}} }

func gridLine(tile, hair float64) is {
	return is{"k": 1, "t": []float64{tile, tile}, "h": hair, "e": hair, "q": [][]float64{grey(200), gone}}
}

func stripe(far float64) is {
	return is{"k": 1, "a": true, "e": far, "h": far / 2, "q": [][]float64{grey(200), gone}}
}

// torn is the outline of a sheet whose lower side goes up and down with no order.
func torn(n int) (all [][]float64) {
	all = [][]float64{{0, 0}, {100, 0}}
	for i := range n - 2 {
		all = append(all, []float64{100 - 100*float64(i)/float64(n-3), 90 + float64(i*i*7%11)})
	}
	return all
}

var large = at{0, 0, 1280, 400}

var decorEdges = []edge{
	{"how thick a line is", "side-line", []float64{2, 4, 16}, []float64{1, 1.9, 17}, func(p *made, v float64) { striped(p, v, 1) }},
	{"how much thicker than the others", "side-line", []float64{4, 6}, []float64{3.9, 2}, func(p *made, v float64) { striped(p, v, 2) }},
	{"how much colour a line has", "side-line", []float64{225, 0}, []float64{226, 255}, func(p *made, v float64) {
		striped(p, 4, 0, styled{"es": []float64{255, 255, v, 1}})
	}},
	{"how tall a box with a line is", "side-line", []float64{40, 300}, []float64{39}, func(p *made, v float64) { striped(p, 4, 0, is{"b": at{100, 100, 300, v}}) }},
	{"how wide a box with a line is", "side-line", []float64{120, 500}, []float64{119}, func(p *made, v float64) { striped(p, 4, 0, is{"b": at{100, 100, v, 100}}) }},
	{"how wide a strip is", "side-line", []float64{2, 12}, []float64{1, 13}, func(p *made, v float64) {
		p.el(plate(p), "i", at{100, 100, v, 160}, styled{"b": blue})
	}},
	{"how long a strip is", "side-line", []float64{144, 160}, []float64{143, 40}, func(p *made, v float64) {
		p.el(plate(p), "i", at{100, 100, 4, v}, styled{"b": blue})
	}},
	{"how far in a strip is", "side-line", []float64{98, 100, 102}, []float64{97, 103, 200}, func(p *made, v float64) {
		p.el(plate(p), "i", at{v, 100, 4, 160}, styled{"b": blue})
	}},

	{"how far a hard shadow goes", "shadow-hard", []float64{4, -4, 12}, []float64{3, 0, -3}, func(p *made, v float64) { shaded(p, shadow(v, 2, 0, 0, black)) }},
	{"how soft a shadow is", "shadow-hard", []float64{0}, []float64{1, 12}, func(p *made, v float64) { shaded(p, shadow(4, 4, v, 0, black)) }},
	{"how opaque a hard shadow is", "shadow-hard", []float64{0.11, 1}, []float64{0.1}, func(p *made, v float64) { shaded(p, shadow(4, 4, 0, 0, dim(black, v))) }},

	{"how many are outlined twice", "edge-twice", []float64{3, 5}, []float64{1, 2}, func(p *made, v float64) { twice(p, int(v), 40, 0) }},
	{"how wide the shadow of an outlined one is", "edge-twice", []float64{32, 60}, []float64{31, 8}, func(p *made, v float64) { twice(p, 3, v, 0) }},
	{"how much a wide shadow is drawn in", "edge-twice", []float64{-8, 0, 4}, []float64{-9, -20}, func(p *made, v float64) { twice(p, 3, 40, v) }},

	{"how large what glows is", "colour-glow", []float64{24, 200}, []float64{23}, func(p *made, v float64) { shaded(p, shadow(0, 0, 20, 0, blue), is{"b": at{100, 100, v, 60}}) }},
	{"how large what casts a hard shadow is", "shadow-hard", []float64{24, 200}, []float64{23}, func(p *made, v float64) { shaded(p, shadow(4, 4, 0, 0, black), is{"b": at{100, 100, v, 60}}) }},
	{"how thick the line of an outlined one is", "edge-twice", []float64{1, 1.5}, []float64{1.6, 2}, func(p *made, v float64) {
		twice(p, 3, 40, 0)
		for _, s := range p.styles[1:] {
			s.(styled)["n"] = []float64{v, v, v, v}
		}
	}},
	{"how bright a light is", "colour-glow", []float64{100, 255}, []float64{99, 70}, func(p *made, v float64) { shaded(p, shadow(0, 0, 20, 0, []float64{0, 0, v, 1})) }},
	{"how much colour a light has", "colour-glow", []float64{60, 200}, []float64{59}, func(p *made, v float64) { shaded(p, shadow(0, 0, 20, 0, []float64{200, 200, 200 - v, 1})) }},
	{"how dark it is where a coloured shadow is light", "colour-glow", []float64{0, 80}, []float64{100, 255}, func(p *made, v float64) {
		p.styles[0].(styled)["b"] = grey(v)
		shaded(p, shadow(0, 8, 20, 0, blue))
	}},
	{"how tall a halo is", "colour-glow", []float64{160, 400}, []float64{159}, func(p *made, v float64) { washed(p, at{0, 0, 800, v}, haloOf(blue)) }},
	{"how apart a halo is from what it is on", "colour-glow", []float64{0}, []float64{150}, func(p *made, v float64) {
		p.styles[0].(styled)["b"] = []float64{0, v, v, 1}
		washed(p, large, haloOf([]float64{0, 160, 160, 0.9}))
	}},
	{"how opaque squares are", "ground-pattern", []float64{0.04, 1}, []float64{0.03}, func(p *made, v float64) {
		one := stripe(16)
		one["q"] = [][]float64{dim(black, v), gone}
		washed(p, large, one)
	}},
	{"how strong a glow is", "colour-glow", []float64{0.2, 1}, []float64{0.19, 0.05}, func(p *made, v float64) { shaded(p, shadow(0, 0, 20, 0, dim(blue, v))) }},
	{"how wide a glow is", "colour-glow", []float64{8, 40}, []float64{7, 0}, func(p *made, v float64) { shaded(p, shadow(0, 0, v, 0, blue)) }},
	{"how strong a halo is", "colour-glow", []float64{0.3, 0.8}, []float64{0.1, 0.13}, func(p *made, v float64) {
		onNight(p)
		washed(p, large, haloOf(dim(blue, v)))
	}},
	{"how strong a halo of light is", "colour-glow", []float64{0.14, 0.3}, []float64{0.13, 0.1}, func(p *made, v float64) {
		onNight(p)
		washed(p, large, haloOf([]float64{0, 255, 255, v}))
	}},
	{"how large a blurred spot before is", "colour-glow", []float64{80, 300}, []float64{79, 20}, func(p *made, v float64) {
		stuck(p, is{"b": at{0, 0, v, 300}, "q": -1, "f": 60, "o": 0.4, "c": blue})
	}},
	{"how far from the middle a shape is the same", "shape-torn", []float64{51, 60}, []float64{50, 50.5}, func(p *made, v float64) {
		plate(p, is{"u": [][]float64{{v, 0}, {61, 35}, {98, 36}, {68, 57}, {79, 91}, {50, 70}, {21, 91}, {32, 57}, {2, 36}, {39, 35}}})
	}},
	{"how wide a halo is", "colour-glow", []float64{240, 1280}, []float64{239, 40}, func(p *made, v float64) { washed(p, at{0, 0, v, 400}, haloOf(blue)) }},
	{"how blurred a spot is", "colour-glow", []float64{20, 80}, []float64{19, 4}, func(p *made, v float64) {
		p.el(0, "div", at{0, 0, 300, 300}, styled{"b": dim(blue, 0.3), "bl": v, "m": true})
	}},
	{"how large a blurred spot is", "colour-glow", []float64{80, 600}, []float64{79}, func(p *made, v float64) {
		p.el(0, "div", at{0, 0, v, 300}, styled{"b": blue, "bl": 60, "m": true})
	}},

	{"how large the squares are", "ground-pattern", []float64{8, 200}, []float64{201, 0}, func(p *made, v float64) { washed(p, at{0, 0, 1280, 700}, gridLine(v, 1), gridLine(v, 1)) }},
	{"how thick the lines are", "ground-pattern", []float64{1, 3}, []float64{4, 20}, func(p *made, v float64) { washed(p, large, gridLine(40, v), gridLine(40, v)) }},
	{"how far stripes go", "ground-pattern", []float64{4, 200}, []float64{201, 0}, func(p *made, v float64) { washed(p, large, stripe(v)) }},
	{"how tall what is striped is", "ground-pattern", []float64{64, 400}, []float64{63, 16}, func(p *made, v float64) { washed(p, at{0, 0, 600, v}, stripe(16)) }},
	{"how wide what is striped is", "ground-pattern", []float64{200}, []float64{199}, func(p *made, v float64) { washed(p, at{0, 0, v, 100}, stripe(16)) }},

	{"how many points a shape has", "shape-torn", []float64{10, 20}, []float64{9, 6}, func(p *made, v float64) { plate(p, is{"u": torn(int(v))}) }},
}

// twice is a row of cards with a thin line around and a shadow so soft.
func twice(p *made, n int, soft, more float64) {
	for i := range n {
		p.el(0, "div", at{float64(320 * i), 100, 300, 160}, styled{"b": white, "n": []float64{1, 1, 1, 1}, "sh": []any{shadow(0, 8, soft, more, dim(black, 0.1))}})
	}
}

// stuck is a card with a ::before.
func stuck(p *made, x is, how ...any) int {
	p.more["tints"] = []any{[][][]float64{{blue}}, [][][]float64{{dim(blue, 0)}}, [][][]float64{{grey(200)}}}
	all := is{"p": 1, "q": 0}
	maps.Copy(all, x)
	return plate(p, append([]any{styled{"rad": 12}, is{"g": []any{all}}}, how...)...)
}

var decorCases = []oneCase{
	{"a line on the left", "side-line", `has a line of 4 px down its left side`, func(p *made) { striped(p, 4, 0) }},
	{"a line on the right", "side-line", `down its right side`, func(p *made) { striped(p, 0, 0, styled{"n": []float64{0, 4, 0, 0}}) }},
	{"a line on top", "side-line", `along its top`, func(p *made) { striped(p, 0, 0, styled{"n": []float64{4, 0, 0, 0}}) }},
	{"a line on top, square", "side-line", "", func(p *made) { striped(p, 0, 0, styled{"n": []float64{4, 0, 0, 0}, "rad": nil}) }},
	{"a line on the left, square", "side-line", "down its left", func(p *made) { striped(p, 4, 0, styled{"rad": nil}) }},
	{"a line by what has no box", "side-line", "", func(p *made) { striped(p, 4, 0, styled{"rad": nil, "b": none}) }},
	{"a line on a white card with a shadow", "side-line", "down its left", func(p *made) {
		striped(p, 4, 0, styled{"rad": nil, "b": white, "sh": []any{shadow(0, 2, 8, 0, black)}})
	}},
	{"a quote", "side-line", "", func(p *made) { striped(p, 4, 0, is{"t": "blockquote"}) }},
	{"a cell", "side-line", "", func(p *made) { striped(p, 4, 0, is{"t": "td"}) }},
	{"a line of code", "side-line", "", func(p *made) {
		pre := p.el(0, "pre", at{100, 100, 600, 300})
		p.el(pre, "div", at{100, 100, 300, 60}, styled{"b": grey(240), "n": []float64{0, 0, 0, 4}, "es": blue})
	}},
	{"what it is, or a warning", "side-line", "", func(p *made) { striped(p, 4, 0, is{"l": true}) }},
	{"in a warning", "side-line", "", func(p *made) {
		in := p.el(0, "div", at{50, 50, 600, 300}, is{"l": true})
		p.el(in, "div", at{100, 100, 300, 60}, styled{"b": grey(240), "n": []float64{0, 0, 0, 4}, "es": blue})
	}},
	{"a link of a menu", "side-line", "", func(p *made) { striped(p, 4, 0, is{"k": true, "b": at{100, 100, 200, 44}}) }},
	{"a card that is a link", "side-line", "down its left", func(p *made) { striped(p, 4, 0, is{"k": true}) }},
	{"not there to be seen", "side-line", "", func(p *made) { striped(p, 4, 0, styled{"o": 0}) }},
	{"a line by a card nearly as wide as the page", "side-line", "down its left", func(p *made) { striped(p, 4, 0, is{"b": at{24, 100, 1232, 160}}) }},
	{"a line across the page", "side-line", "", func(p *made) { striped(p, 4, 0, is{"b": at{0, 100, 1280, 160}}) }},

	{"a strip before", "side-line", "down its left", func(p *made) { stuck(p, is{"b": at{100, 100, 4, 160}}) }},
	{"a strip over", "side-line", "along its top", func(p *made) { stuck(p, is{"b": at{100, 100, 300, 4}}) }},
	{"a strip under", "side-line", "along its bottom", func(p *made) { stuck(p, is{"b": at{100, 256, 300, 4}}) }},
	{"a strip on the right", "side-line", "down its right", func(p *made) { stuck(p, is{"b": at{396, 100, 4, 160}}) }},
	{"a strip not shown yet", "side-line", "", func(p *made) { stuck(p, is{"b": at{100, 100, 4, 160}, "q": 1}) }},
	{"a grey strip", "side-line", "", func(p *made) { stuck(p, is{"b": at{100, 100, 4, 160}, "q": 2}) }},
	{"a strip of no known colour", "side-line", "", func(p *made) { stuck(p, is{"b": at{100, 100, 4, 160}, "q": -1}) }},
	{"a button along a side", "side-line", "", func(p *made) { p.el(plate(p), "a", at{100, 100, 4, 160}, styled{"b": blue}, is{"k": true}) }},
	{"how things are, along a side", "side-line", "", func(p *made) { p.el(plate(p), "i", at{100, 100, 4, 160}, styled{"b": blue}, is{"l": true}) }},
	{"a grey box along a side", "side-line", "", func(p *made) { p.el(plate(p), "i", at{100, 100, 4, 160}, styled{"b": grey(120)}) }},
	{"a box that is over all of it", "side-line", "", func(p *made) { p.el(plate(p), "i", at{100, 100, 300, 60}, styled{"b": blue}) }},
	{"a line of code alone", "side-line", "", func(p *made) { striped(p, 4, 0, is{"t": "code"}) }},
	{"a white card that is round", "side-line", "down its left", func(p *made) { striped(p, 4, 0, styled{"b": white}) }},
	{"a strip hidden", "side-line", "", func(p *made) { p.el(plate(p), "i", at{100, 100, 4, 160}, styled{"b": blue, "o": 0}) }},
	{"a strip clipped", "side-line", "", func(p *made) { p.el(plate(p), "i", at{100, 100, 4, 160}, styled{"b": blue, "k": true}) }},
	{"how far one has come", "side-line", "", func(p *made) { stuck(p, is{"b": at{100, 256, 120, 4}}) }},
	{"a strip of a shade", "side-line", "along its top", func(p *made) {
		p.el(plate(p, styled{"rad": 12}), "div", at{100, 100, 300, 4}, styled{"i": true, "q": [][][]float64{{blue, grey(200)}}})
	}},
	{"a strip with words", "side-line", "", func(p *made) {
		e := p.el(plate(p), "div", at{100, 100, 12, 160}, styled{"b": blue})
		p.text(e, "New", at{100, 100, 12, 30})
	}},
	{"a shadow inside, down a side", "side-line", "down its left", func(p *made) {
		c := shadow(4, 0, 0, 0, blue)
		c["i"] = true
		shaded(p, c)
	}},
	{"a grey shadow inside", "side-line", "", func(p *made) {
		c := shadow(4, 0, 0, 0, grey(120))
		c["i"] = true
		shaded(p, c)
	}},
	{"a wide shadow inside", "side-line", "", func(p *made) {
		c := shadow(40, 0, 0, 0, blue)
		c["i"] = true
		shaded(p, c)
	}},
	{"a shadow inside, larger all round", "side-line", "", func(p *made) {
		c := shadow(4, 0, 0, 3, blue)
		c["i"] = true
		shaded(p, c)
	}},
	{"a sharp shadow outside, down a side", "side-line", "", func(p *made) { shaded(p, shadow(4, 0, 0, 0, blue)) }},
	{"a shadow inside, soft", "side-line", "", func(p *made) {
		c := shadow(4, 0, 8, 0, blue)
		c["i"] = true
		shaded(p, c)
	}},

	{"a hard shadow", "shadow-hard", "casts a hard shadow, 4 px to the side and 6 down", func(p *made) { shaded(p, shadow(4, 6, 0, 0, black)) }},
	{"a hard shadow inside", "shadow-hard", "", func(p *made) {
		c := shadow(4, 4, 0, 0, black)
		c["i"] = true
		shaded(p, c)
	}},
	{"a hard shadow behind it", "shadow-hard", "", func(p *made) { shaded(p, shadow(4, 4, 0, -8, black)) }},
	{"a ring", "shadow-hard", "", func(p *made) { shaded(p, shadow(0, 0, 0, 4, black)) }},
	{"drawn by its shadows", "shadow-hard", "", func(p *made) { shaded(p, shadow(4, 4, 0, 0, black), is{"b": at{0, 0, 4, 4}}) }},
	{"the side of a key", "shadow-hard", "", func(p *made) { shaded(p, shadow(0, 4, 0, 0, black), is{"k": true}) }},
	{"a key that is no control", "shadow-hard", "0 px to the side and 4 down", func(p *made) { shaded(p, shadow(0, 4, 0, 0, black)) }},
	{"a cell that stays", "shadow-hard", "", func(p *made) { shaded(p, shadow(4, 0, 0, 0, black), is{"t": "td"}) }},
	{"a row that stays", "shadow-hard", "", func(p *made) { shaded(p, shadow(0, 4, 0, 0, black), is{"t": "tr"}) }},
	{"the first cell, that stays", "shadow-hard", "", func(p *made) { shaded(p, shadow(4, 0, 0, 0, black), is{"t": "th"}) }},
	{"one faded nearly to nothing", "shadow-hard", "", func(p *made) { shaded(p, shadow(4, 4, 0, 0, dim(black, 0.5)), styled{"o": 0.15}) }},
	{"an unseen one", "shadow-hard", "", func(p *made) { shaded(p, shadow(4, 4, 0, 0, black), styled{"o": 0}) }},

	{"outlined twice", "edge-twice", "a thin line around it and a shadow 40 px wide", func(p *made) { twice(p, 3, 40, 0) }},
	{"small ones outlined twice", "edge-twice", "a thin line", func(p *made) {
		twice(p, 3, 40, 0)
		for i := range 3 {
			p.els[i+1].(is)["b"] = at{float64(320 * i), 100, 180, 88}
		}
	}},
	{"outlined twice, some hidden", "edge-twice", "", func(p *made) {
		twice(p, 3, 40, 0)
		p.styles[2].(styled)["o"] = 0
	}},
	{"outlined by a shadow, and a wide one", "edge-twice", "a thin line", func(p *made) {
		for i := range 3 {
			p.el(0, "div", at{float64(320 * i), 100, 300, 160}, styled{"b": white, "sh": []any{shadow(0, 0, 0, 1, black), shadow(0, 8, 40, 0, black)}})
		}
	}},
	{"a thick ring, and a wide shadow", "edge-twice", "", func(p *made) {
		for i := range 3 {
			p.el(0, "div", at{float64(320 * i), 100, 300, 160}, styled{"b": white, "sh": []any{shadow(0, 0, 0, 2, black), shadow(0, 0, 0, -1, black), shadow(0, 8, 40, 0, black)}})
		}
	}},
	{"menus outlined twice", "edge-twice", "", func(p *made) {
		twice(p, 3, 40, 0)
		for _, e := range p.els[1:] {
			e.(is)["y"] = 1
		}
	}},
	{"outlined thickly", "edge-twice", "", func(p *made) {
		twice(p, 3, 40, 0)
		p.styles[2].(styled)["n"] = []float64{2, 2, 2, 2}
	}},

	{"a glow", "colour-glow", "glows with a colour", func(p *made) { shaded(p, shadow(0, 0, 20, 0, dim(blue, 0.4))) }},
	{"a coloured shadow under it", "colour-glow", "", func(p *made) { shaded(p, shadow(0, 8, 20, 0, dim(blue, 0.4))) }},
	{"a coloured shadow under it, on the dark", "colour-glow", "glows", func(p *made) { onNight(p); shaded(p, shadow(0, 8, 20, 0, dim(blue, 0.4))) }},
	{"a ring of a colour", "colour-glow", "", func(p *made) { shaded(p, shadow(0, 0, 0, 10, blue)) }},
	{"a coloured shadow on a photo", "colour-glow", "", func(p *made) {
		onNight(p)
		p.styles[0].(styled)["i"] = true
		shaded(p, shadow(0, 8, 20, 0, dim(blue, 0.4)))
	}},
	{"a grey glow", "colour-glow", "", func(p *made) { onNight(p); shaded(p, shadow(0, 0, 20, 0, dim(black, 0.4))) }},
	{"a shadow of the dark of the page", "colour-glow", "", func(p *made) {
		onNight(p)
		shaded(p, shadow(0, 0, 20, 0, []float64{10, 10, 80, 1}))
	}},
	{"a small light", "colour-glow", "", func(p *made) { shaded(p, shadow(0, 0, 12, 0, blue), is{"b": at{100, 100, 8, 8}}) }},
	{"letters that glow", "colour-glow", "glows", func(p *made) { plate(p, styled{"ts": []any{shadow(0, 0, 12, 0, blue)}}) }},
	{"a halo under a text", "colour-glow", "a halo of colour behind", func(p *made) { onNight(p); washed(p, large, haloOf(dim(blue, 0.4))) }},
	{"a halo under nothing", "colour-glow", "", func(p *made) {
		washed(p, large, haloOf(dim(blue, 0.8)))
		p.texts = nil
	}},
	{"a halo of no colour", "colour-glow", "", func(p *made) { onNight(p); washed(p, large, haloOf(dim(white, 0.4))) }},
	{"a shade from the middle that does not end", "colour-glow", "", func(p *made) { washed(p, large, is{"k": 2, "q": [][]float64{blue, night}}) }},
	{"a line that ends", "colour-glow", "", func(p *made) { washed(p, large, is{"k": 1, "q": [][]float64{blue, gone}}) }},
	{"a halo over a photo", "colour-glow", "", func(p *made) {
		washed(p, large, haloOf(blue))
		p.styles[1].(styled)["u"] = true
	}},
	{"a halo before", "colour-glow", "a halo", func(p *made) {
		onNight(p)
		p.more["laid"] = []any{[]any{haloOf(dim(blue, 0.4))}}
		stuck(p, is{"b": large, "q": -1, "l": 1, "o": 1})
	}},
	{"a halo before, far from any word", "colour-glow", "", func(p *made) {
		onNight(p)
		p.more["laid"] = []any{[]any{haloOf(dim(blue, 0.4))}}
		stuck(p, is{"b": at{200, 200, 400, 400}, "q": -1, "l": 1, "o": 1})
	}},
	{"a halo before, not shown yet", "colour-glow", "", func(p *made) {
		onNight(p)
		p.more["laid"] = []any{[]any{haloOf(dim(blue, 0.4))}}
		stuck(p, is{"b": large, "q": -1, "l": 1, "o": 0})
	}},
	{"a blurred spot before", "colour-glow", "a blurred spot of colour", func(p *made) {
		stuck(p, is{"b": at{0, 0, 300, 300}, "q": -1, "f": 60, "o": 0.4, "c": blue})
	}},
	{"a blurred extra of no colour", "colour-glow", "", func(p *made) { stuck(p, is{"b": at{0, 0, 300, 300}, "q": -1, "f": 60, "o": 0.4}) }},
	{"a blurred spot under a text", "colour-glow", "a blurred spot of colour", func(p *made) {
		spot := p.el(0, "div", at{0, 0, 300, 300}, styled{"b": blue, "bl": 60, "m": true})
		b := at{20, 20, 200, 60}
		h := p.el(0, "h1", b)
		p.text(h, "Bread", b, is{"u": [][]int{{h, spot, 0}}})
	}},
	{"a blurred spot before, not shown yet", "colour-glow", "", func(p *made) {
		stuck(p, is{"b": at{0, 0, 300, 300}, "q": -1, "f": 60, "o": 0.1, "c": blue})
	}},
	{"a field one is in", "colour-glow", "", func(p *made) { shaded(p, shadow(0, 0, 8, 0, blue), is{"f": true}) }},
	{"a halo laid again", "colour-glow", "", func(p *made) {
		one := haloOf(blue)
		one["t"] = []float64{300, 300}
		washed(p, large, one)
	}},
	{"a halo that goes on by itself", "colour-glow", "", func(p *made) {
		one := haloOf(blue)
		one["a"] = true
		washed(p, large, one)
	}},
	{"a halo on a ground of its own", "colour-glow", "", func(p *made) { p.styles[washed(p, large, haloOf(blue))].(styled)["b"] = blue }},
	{"a grey blurred spot", "colour-glow", "", func(p *made) {
		p.el(0, "div", at{0, 0, 300, 300}, styled{"b": grey(90), "bl": 60, "m": true})
	}},
	{"a blurred box with words", "colour-glow", "", func(p *made) {
		e := p.el(0, "div", at{0, 0, 300, 300}, styled{"b": blue, "bl": 60, "m": true})
		p.text(e, "Bread", at{20, 20, 60, 20})
	}},

	{"squares", "ground-pattern", "is drawn with squares", func(p *made) { washed(p, large, gridLine(40, 1), gridLine(40, 1)) }},
	{"lines one way", "ground-pattern", "", func(p *made) { washed(p, large, gridLine(40, 1)) }},
	{"dots", "ground-pattern", "is drawn with dots", func(p *made) {
		washed(p, large, is{"k": 2, "t": []float64{24, 24}, "h": 1, "e": 1, "q": [][]float64{grey(200), gone}})
	}},
	{"stripes", "ground-pattern", "is drawn with stripes", func(p *made) { washed(p, large, stripe(16)) }},
	{"stripes on what cannot be used, or says how things are", "ground-pattern", "", func(p *made) {
		e := p.els[washed(p, large, stripe(16))].(is)
		p.els[p.el(0, "div", large, styled{"gr": 1, "i": true})].(is)["x"] = true
		e["l"] = true
	}},
	{"a large round shade laid again", "ground-pattern", "", func(p *made) {
		washed(p, large, is{"k": 2, "t": []float64{150, 150}, "h": 60, "e": 90, "q": [][]float64{grey(200), gone}})
	}},
	{"stripes of one colour", "ground-pattern", "", func(p *made) {
		one := stripe(16)
		one["q"] = [][]float64{grey(200), grey(202)}
		washed(p, large, one)
	}},
	{"stripes nobody sees", "ground-pattern", "", func(p *made) {
		one := stripe(16)
		one["q"] = [][]float64{dim(black, 0.02), gone}
		washed(p, large, one)
	}},
	{"stripes of a chart", "ground-pattern", "", func(p *made) {
		p.more["laid"] = []any{[]any{stripe(16)}}
		p.el(p.el(0, "figure", large), "div", large, styled{"gr": 1})
	}},
	{"squares before", "ground-pattern", "squares", func(p *made) {
		p.more["laid"] = []any{[]any{gridLine(40, 1), gridLine(40, 1)}}
		stuck(p, is{"b": large, "q": -1, "l": 1, "o": 1})
	}},

	{"a torn sheet", "shape-torn", "cut along 12 points", func(p *made) { plate(p, is{"u": torn(12)}) }},
	{"a star", "shape-torn", "", func(p *made) {
		plate(p, is{"u": [][]float64{{50, 0}, {61, 35}, {98, 35}, {68, 57}, {79, 91}, {50, 70}, {21, 91}, {32, 57}, {2, 35}, {39, 35}}})
	}},
	{"the edge of a ticket", "shape-torn", "", func(p *made) {
		plate(p, is{"u": [][]float64{{0, 0}, {100, 0}, {100, 20}, {96, 40}, {100, 60}, {96, 80}, {100, 100}, {0, 100}, {0, 70}, {0, 30}}})
	}},
	{"the same over and under", "shape-torn", "", func(p *made) {
		plate(p, is{"u": [][]float64{{0, 10}, {13, 0}, {31, 12}, {55, 3}, {80, 9}, {100, 1}, {100, 99}, {80, 91}, {55, 97}, {31, 88}, {13, 100}, {0, 90}}})
	}},
	{"a torn sheet not there", "shape-torn", "", func(p *made) { plate(p, is{"u": torn(12)}, styled{"o": 0}) }},
	{"teeth along the lower side", "shape-torn", "", func(p *made) {
		plate(p, is{"u": [][]float64{{0, 0}, {100, 0}, {100, 97}, {90, 100}, {77, 97}, {66, 100}, {52, 97}, {41, 100}, {27, 97}, {12, 100}, {0, 97}}})
	}},
	{"a place on a map", "shape-torn", "", func(p *made) { plate(p, is{"u": torn(12), "l": true}) }},
	{"steps", "shape-torn", "", func(p *made) {
		var all [][]float64
		for i := range 6 {
			all = append(all, []float64{float64(i * 13), float64(i * 17)}, []float64{float64(i*13 + 13), float64(i * 17)})
		}
		plate(p, is{"u": all})
	}},
}

// tiled are so many icons, each in a tile so large over its title.
func tiled(p *made, n int, side, far float64, how ...any) {
	for i := range n {
		x := float64(100 + 300*i)
		box := p.el(0, "div", at{x, 100, 260, 300})
		tile := p.el(box, "div", at{x, 100, side, side}, append([]any{styled{"b": grey(225), "rad": 12}}, how...)...)
		p.el(tile, "svg", at{x + side/4, 100 + side/4, side / 2, side / 2})
		b := at{x, 100 + side + far, 200, 30}
		p.text(p.el(box, "h3", b, styled{"f": 20}), "Bread", b)
	}
}

// pulsing is a thing so large that goes on changing.
func pulsing(p *made, wide, tall float64, how ...any) int {
	e := p.el(0, "span", at{100, 100, wide, tall}, append([]any{styled{"b": blue}}, how...)...)
	p.moved(e, is{"a": []any{is{"p": []string{"opacity"}, "d": 2000, "n": 0}}})
	return e
}

func scene(p *made, simple, all, colours, words float64) {
	p.el(0, "svg", at{0, 0, 400, 300}, is{"d": []float64{simple, all, colours, words, simple / 2}})
}

var habitEdges = []edge{
	{"how many tiles", "icon-tiles", []float64{3, 6}, []float64{1, 2}, func(p *made, v float64) { tiled(p, int(v), 48, 16) }},
	{"how large a tile is", "icon-tiles", []float64{32, 96}, []float64{31, 97}, func(p *made, v float64) { tiled(p, 3, v, 16) }},
	{"how far a title is from its tile", "icon-tiles", []float64{0, 40}, []float64{41}, func(p *made, v float64) { tiled(p, 3, 48, v) }},
	{"how many shapes", "drawing-shapes", []float64{8, 40}, []float64{7}, func(p *made, v float64) { scene(p, v, v, 3, 0) }},
	{"how many of them are simple", "drawing-shapes", []float64{10, 20}, []float64{9}, func(p *made, v float64) { scene(p, v, 20, 3, 0) }},
	{"how many colours", "drawing-shapes", []float64{3, 9}, []float64{1, 2}, func(p *made, v float64) { scene(p, 10, 10, v, 0) }},
	{"how many words", "drawing-shapes", []float64{0, 2}, []float64{3}, func(p *made, v float64) { scene(p, 10, 10, 4, v) }},
	{"how many are of one kind", "drawing-shapes", []float64{10, 14}, []float64{15, 20}, func(p *made, v float64) {
		p.el(0, "svg", at{0, 0, 400, 300}, is{"d": []float64{20, 20, 4, 0, v}})
	}},
	{"how large a dot is laid, however it is drawn", "moves-idle", []float64{8, 14}, []float64{15}, func(p *made, v float64) { pulsing(p, 40, 40, is{"z": []float64{v, v}}) }},
	{"how thin a cursor is", "moves-idle", []float64{2, 9.9}, []float64{10, 12}, func(p *made, v float64) { pulsing(p, v, 20) }},
	{"how far past its end a movement goes", "moves-bouncing", []float64{1.12, 1.56}, []float64{1.1, 1}, func(p *made, v float64) { eased(p, is{"e": []float64{0.34, v, 0.64, 1}}) }},
	{"how far back it begins", "moves-bouncing", []float64{-0.2}, []float64{-0.1, 0}, func(p *made, v float64) { eased(p, is{"e": []float64{0.34, v, 0.64, 1}}) }},
	{"how large a dot that pulses is", "moves-idle", []float64{4, 14}, []float64{15, 40}, func(p *made, v float64) { pulsing(p, v, v) }},
	{"how tall a cursor is", "moves-idle", []float64{16, 80}, []float64{81}, func(p *made, v float64) { pulsing(p, 3, v) }},
}

var habitCases = []oneCase{
	{"icons in tiles", "icon-tiles", "is an icon in a tile over a title, as those by it", func(p *made) { tiled(p, 3, 48, 16) }},
	{"icons with no tile", "icon-tiles", "", func(p *made) { tiled(p, 3, 48, 16, styled{"b": none, "rad": 0}) }},
	{"faces over names", "icon-tiles", "", func(p *made) {
		tiled(p, 3, 48, 16)
		for _, e := range p.els {
			if e.(is)["t"] == "svg" {
				e.(is)["t"] = "img"
			}
		}
	}},
	{"icons deep in their tiles", "icon-tiles", "in a tile", func(p *made) {
		tiled(p, 3, 48, 16)
		for _, e := range p.els {
			if e.(is)["t"] == "svg" {
				e.(is)["t"] = "span"
			}
		}
		for i, e := range slices.Clone(p.els) {
			if e.(is)["t"] == "span" {
				p.el(i, "svg", at{112, 112, 24, 24})
			}
		}
	}},
	{"icons in wide boxes", "icon-tiles", "", func(p *made) {
		tiled(p, 3, 48, 16)
		for i, e := range p.els {
			if i > 0 && p.els[i-1].(is)["t"] == "div" && e.(is)["t"] == "div" {
				b := e.(is)["b"].(at)
				e.(is)["b"] = at{b[0], b[1], 90, b[3]}
			}
		}
	}},
	{"icons of a menu", "icon-tiles", "", func(p *made) { p.els[0].(is)["t"] = "nav"; tiled(p, 3, 48, 16) }},
	{"tiles not seen", "icon-tiles", "", func(p *made) { tiled(p, 3, 48, 16, styled{"o": 0}) }},
	{"a drawing not there", "drawing-shapes", "", func(p *made) {
		scene(p, 10, 12, 4, 0)
		p.styles[1].(styled)["o"] = 0
	}},
	{"a drawing of a figure", "drawing-shapes", "", func(p *made) { p.els[0].(is)["t"] = "figure"; scene(p, 10, 12, 4, 0) }},
	{"a drawing of shapes", "drawing-shapes", "is a drawing put together from 10 simple shapes", func(p *made) { scene(p, 10, 12, 4, 0) }},
	{"a movement that bounces", "moves-bouncing", `"Reserve" goes past where it is to stop, and comes back`, func(p *made) { eased(p, is{"e": []float64{0.34, 1.56, 0.64, 1}}) }},
	{"an animation that bounces", "moves-bouncing", "goes past", func(p *made) { playing(p, 800, is{"e": []float64{0.68, -0.55, 0.27, 1.55}, "n": 1}) }},
	{"in steps", "moves-bouncing", "", func(p *made) { eased(p, is{"e": nil}) }},
	{"a dot that pulses", "moves-idle", "goes on moving, and says nothing", func(p *made) { pulsing(p, 8, 8) }},
	{"a dot that says how things are", "moves-idle", "", func(p *made) { pulsing(p, 8, 8, is{"l": true}) }},
	{"a dot, seen as it fades", "moves-idle", "goes on", func(p *made) { pulsing(p, 8, 8, styled{"o": 0}) }},
	{"a dot not there", "moves-idle", "", func(p *made) {
		pulsing(p, 8, 8, styled{"o": 0})
		p.more["motions"] = []any{is{"a": []any{is{"p": []string{"transform"}, "d": 2000, "n": 0}}}}
	}},
	{"a dot hidden", "moves-idle", "", func(p *made) { pulsing(p, 8, 8, styled{"s": true}) }},
	{"a dot of a shade", "moves-idle", "goes on", func(p *made) { pulsing(p, 8, 8, styled{"b": none, "i": true, "q": [][][]float64{{blue, violet}}}) }},
	{"a black cursor", "moves-idle", "goes on", func(p *made) { pulsing(p, 2, 20, styled{"b": black}) }},
	{"a dot of a button", "moves-idle", "", func(p *made) { p.els[pulsing(p, 8, 8)].(is)["k"] = true }},
	{"a dot in a place that waits", "moves-idle", "", func(p *made) {
		in := p.el(0, "div", at{0, 0, 200, 200}, is{"l": true})
		p.els[pulsing(p, 8, 8)].(is)["p"] = in
	}},
	{"a dot that pulses once", "moves-idle", "", func(p *made) {
		pulsing(p, 8, 8)
		p.more["motions"] = []any{is{"a": []any{is{"p": []string{"opacity"}, "d": 2000, "n": 1}}}}
	}},
	{"three dots, while one waits", "moves-idle", "", func(p *made) {
		for range 3 {
			pulsing(p, 8, 8)
		}
	}},
}

// Six of the same kind on a page are told once.
func TestDecorToldOnce(t *testing.T) {
	p := newPage()
	for i := range 6 {
		p.el(0, "div", at{float64(200 * i), 100, 180, 160}, styled{"b": grey(240), "n": []float64{0, 0, 0, 4}, "es": blue})
	}
	r := p.check(t)
	if f := said(r, "side-line"); f == nil || f.Count != 6 || f.Level != Advice {
		t.Error(r)
	}
}

// What a hostile page says of its decorations is refused, not judged.
func TestDecorRefused(t *testing.T) {
	many := slices.Repeat([]any{shadow(0, 0, 1, 0, black)}, 7)
	for name, draw := range map[string]func(p *made){
		"a shadow of three numbers": func(p *made) { plate(p, styled{"sh": []any{is{"d": []float64{1, 2, 3}, "c": black}}}) },
		"a shadow of no colour":     func(p *made) { plate(p, styled{"sh": []any{is{"d": []float64{1, 2, 3, 4}}}}) },
		"a shadow too far":          func(p *made) { shaded(p, shadow(1e9, 0, 0, 0, black)) },
		"too many shadows":          func(p *made) { plate(p, styled{"ts": many}) },
		"a blur below nothing":      func(p *made) { plate(p, styled{"bl": -1}) },
		"a line of no colour":       func(p *made) { plate(p, styled{"es": []float64{1}}) },
		"a shade that is not there": func(p *made) { plate(p, styled{"gr": 1}) },
		"a shade before the first":  func(p *made) { plate(p, styled{"gr": -1}) },
		"an extra's not there":      func(p *made) { stuck(p, is{"b": large, "l": 2}) },
		"an extra too opaque":       func(p *made) { stuck(p, is{"b": large, "o": 2}) },
		"an extra of no colour":     func(p *made) { stuck(p, is{"b": large, "c": []float64{1, 2}}) },
		"an extra too blurred":      func(p *made) { stuck(p, is{"b": large, "f": 1e9}) },
		"a tile of one side":        func(p *made) { washed(p, large, is{"k": 1, "t": []float64{4}, "q": [][]float64{blue}}) },
		"a shade of no colour":      func(p *made) { washed(p, large, is{"k": 1, "q": [][]float64{{1}}}) },
		"a shade of none":           func(p *made) { washed(p, large, is{"k": 1}) },
		"a point of one number":     func(p *made) { plate(p, is{"u": [][]float64{{1}}}) },
		"a size of one number":      func(p *made) { plate(p, is{"z": []float64{1}}) },
		"a shadow not there":        func(p *made) { plate(p, styled{"sh": 3}) },
		"a drawing of one number":   func(p *made) { plate(p, is{"d": []float64{1}}) },
		"too many points":           func(p *made) { plate(p, is{"u": torn(61)}) },
	} {
		p := newPage()
		draw(p)
		if _, err := Check(p.data(t), Options{}); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
}
