// page_test.go: what of a page is cut, veiled, or left beside a hole
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import "maps"

var cuts = styled{"p": "relative", "x": "hidden", "y": "hidden"}

// menu is one so tall, 100 px down a box of 200 px that cuts it.
func menu(p *made, tall float64, box styled, how ...any) int {
	in := p.el(0, "div", at{100, 100, 300, 200}, box)
	e := p.el(in, "ul", at{120, 200, 200, tall}, append([]any{styled{"p": "absolute"}, is{"y": 1}}, how...)...)
	p.text(e, "Rename", at{130, 210, 60, 20})
	return e
}

// veiledPhoto is a photo behind a box, under a shade so opaque.
func veiledPhoto(p *made, by float64, how ...any) {
	e := p.el(0, "section", at{0, 0, 800, 400}, append([]any{styled{"i": true, "u": true, "q": [][][]float64{{{255, 255, 255, by}, {255, 255, 255, 1}}}}}, how...)...)
	p.pictures = append(p.pictures, is{"e": e, "g": "cover", "n": "room.jpg", "w": 900, "h": 600, "bw": 800, "bh": 400})
}

func faded(p *made, by float64, more is, how ...any) {
	e := p.el(0, "img", at{0, 0, 400, 300}, append([]any{styled{"o": by, "j": "cover"}, is{"w": "The room"}}, how...)...)
	x := is{"e": e, "w": 800, "h": 600, "bw": 400, "bh": 300}
	maps.Copy(x, more)
	p.pictures = append(p.pictures, x)
}

// opening is a page that opens on two columns so tall, the first with a title.
func opening(p *made, tag string, first, second float64, how ...any) {
	row := p.el(0, "section", at{0, 0, 1280, max(first, second)}, styled{"d": "grid"})
	for i, tall := range []float64{first, second} {
		x := 40 + 620*float64(i)
		col := p.el(row, "div", at{x, 0, 580, max(first, second)}, how...)
		name := tag
		if i == 1 {
			name = "p"
		}
		b := at{x, 0, 580, tall}
		p.text(p.el(col, name, b), "A quiet voice", b)
	}
}

var parts = []edge{
	{"how much of a menu is cut", "menu-cut", []float64{105, 300}, []float64{104, 50}, func(p *made, v float64) { menu(p, v, cuts) }},
	{"how opaque the shade over a photo is", "photo-faint", []float64{0.9, 0.96, 1}, []float64{0.89, 0.45}, func(p *made, v float64) { veiledPhoto(p, v) }},
	{"how opaque a photo is", "photo-faint", []float64{0.14, 0.05}, []float64{0.15, 0.6, 1, 0.04}, func(p *made, v float64) { faded(p, v, nil) }},
	{"how large a faint photo is", "photo-faint", []float64{80, 300}, []float64{79, 24}, func(p *made, v float64) { faded(p, 0.1, is{"bh": v}) }},
	{"how tall the other column is", "column-short", []float64{1121, 3000}, []float64{1120, 600}, func(p *made, v float64) { opening(p, "h1", 400, v) }},
	{"how tall a column beside a short title is", "column-short", []float64{1009}, []float64{1007}, func(p *made, v float64) { opening(p, "h1", 100, v) }},
	{"how tall the column of the title is", "column-short", []float64{720, 200}, []float64{721, 1500}, func(p *made, v float64) { opening(p, "h1", v, 1700) }},
}

var partCases = []oneCase{
	{"says by what", "menu-cut", `"Rename" is cut by what it is in, a <div>: 200 px of it do not show`, func(p *made) { menu(p, 300, cuts) }},
	{"closed", "menu-cut", "is cut by", func(p *made) { menu(p, 300, cuts, styled{"s": true, "o": 0}) }},
	{"in what does not cut", "menu-cut", "", func(p *made) { menu(p, 300, styled{"p": "relative"}) }},
	{"in what it is not placed in", "menu-cut", "", func(p *made) { menu(p, 300, styled{"x": "hidden", "y": "hidden"}) }},
	{"in what turns what is in it", "menu-cut", "is cut by", func(p *made) { menu(p, 300, styled{"x": "hidden", "y": "hidden", "r": 1}) }},
	{"in what scrolls", "menu-cut", "", func(p *made) { menu(p, 300, styled{"p": "relative", "x": "hidden", "y": "auto"}) }},
	{"in what is shut", "menu-cut", "", func(p *made) {
		menu(p, 300, cuts, is{"b": at{120, 100, 200, 90}})
		p.els[1].(is)["b"] = at{100, 100, 300, 0}
	}},
	{"fixed, in what turns it", "menu-cut", "is cut by", func(p *made) { menu(p, 300, styled{"x": "hidden", "y": "hidden", "r": 1}, styled{"p": "fixed"}) }},
	{"fixed", "menu-cut", "", func(p *made) { menu(p, 300, cuts, styled{"p": "fixed"}) }},
	{"laid in the page", "menu-cut", "", func(p *made) { menu(p, 300, cuts, styled{"p": "static"}) }},
	{"no menu", "menu-cut", "", func(p *made) { menu(p, 300, cuts, is{"y": 0}) }},
	{"a drawer put aside", "menu-cut", "", func(p *made) { menu(p, 300, cuts, is{"y": 2, "b": at{400, 100, 200, 200}}) }},
	{"a dialog cut in part", "menu-cut", "is cut by", func(p *made) { menu(p, 300, cuts, is{"y": 2}) }},
	{"a menu under its box", "menu-cut", "is cut by", func(p *made) { menu(p, 300, cuts, is{"b": at{120, 300, 200, 100}}) }},
	{"a menu that waits further", "menu-cut", "", func(p *made) { menu(p, 300, cuts, is{"b": at{-9999, 120, 200, 100}}) }},
	{"a menu that waits higher", "menu-cut", "", func(p *made) { menu(p, 300, cuts, is{"b": at{120, -900, 200, 100}}, styled{"s": true}) }},
	{"a note over its box", "menu-cut", "is cut by", func(p *made) { menu(p, 300, cuts, is{"b": at{120, 60, 200, 30}}) }},
	{"a menu that opens at the side", "menu-cut", "is cut by", func(p *made) { menu(p, 300, cuts, is{"b": at{400, 120, 200, 100}}) }},
	{"a closed menu at the side", "menu-cut", "", func(p *made) { menu(p, 300, cuts, is{"b": at{400, 120, 200, 100}}, styled{"s": true}) }},
	{"a menu that takes the place of another", "menu-cut", "", func(p *made) { menu(p, 300, cuts, is{"b": at{400, 100, 300, 200}}) }},
	{"a menu at the side of a page", "menu-cut", "", func(p *made) {
		in := p.el(0, "div", at{0, 0, 1280, 300}, cuts)
		p.text(p.el(in, "ul", at{0, 300, 200, 90}, styled{"p": "absolute"}, is{"y": 1}), "Rename", at{10, 310, 60, 20})
	}},
	{"a closed menu in what is moved", "menu-cut", "", func(p *made) {
		in := p.el(p.el(0, "div", at{100, 100, 300, 200}, cuts), "div", at{100, 110, 300, 200}, styled{"t": true, "o": 0})
		p.el(in, "ul", at{120, 200, 200, 110}, styled{"p": "absolute"}, is{"y": 1})
	}},
	{"an open menu that is moved", "menu-cut", "is cut by", func(p *made) { menu(p, 300, cuts, styled{"t": true}) }},
	{"a menu moved away until it opens", "menu-cut", "", func(p *made) { menu(p, 300, cuts, is{"b": at{120, 300, 200, 100}}, styled{"t": true, "o": 0}) }},
	{"in a box in one that cuts", "menu-cut", "what it is in, a <section>", func(p *made) {
		out := p.el(0, "section", at{100, 100, 300, 200}, cuts)
		in := p.el(out, "div", at{100, 100, 300, 100}, styled{"p": "relative"})
		p.text(p.el(in, "ul", at{120, 200, 200, 300}, styled{"p": "absolute"}, is{"y": 1}), "Rename", at{130, 210, 60, 20})
	}},

	{"says how much is hidden", "photo-faint", `"room.jpg" is a picture one does not see: what is over it hides 96% of it`, func(p *made) { veiledPhoto(p, 0.96) }},
	{"under a shade not told", "photo-faint", "", func(p *made) { veiledPhoto(p, 0.96, styled{"q": nil}) }},
	{"says how opaque it is", "photo-faint", `"The room" is a picture one does not see: its opacity is 0.05`, func(p *made) { faded(p, 0.05, nil) }},
	{"a drawing", "photo-faint", "", func(p *made) { faded(p, 0.1, is{"v": true}) }},
	{"an ornament", "photo-faint", "", func(p *made) { faded(p, 0.1, nil, is{"o": true}) }},
	{"one that comes in", "photo-faint", "", func(p *made) { faded(p, 0.1, nil, is{"a": true}) }},
	{"a texture put behind", "photo-faint", "", func(p *made) { faded(p, 0.1, is{"g": "cover"}) }},
	{"one on its way", "photo-faint", "", func(p *made) { faded(p, 0.1, is{"q": 2}) }},
	{"under a layer", "photo-faint", "hides 95% of it", func(p *made) { layered(p, 0.95, at{0, 0, 400, 300}) }},
	{"under a layer that mixes", "photo-faint", "", func(p *made) { layered(p, 0.95, at{0, 0, 400, 300}, styled{"m": true}) }},
	{"under a layer cut in a shape", "photo-faint", "", func(p *made) { layered(p, 0.95, at{0, 0, 400, 300}, styled{"k": true}) }},
	{"under a layer that goes away", "photo-faint", "", func(p *made) { layered(p, 0.95, at{0, 0, 400, 300}, is{"a": true}) }},
	{"under a bar that stays", "photo-faint", "", func(p *made) { layered(p, 0.95, at{0, 0, 400, 300}, styled{"p": "sticky"}) }},
	{"one that waits for its turn", "photo-faint", "", func(p *made) { faded(p, 0.1, nil); faded(p, 1, nil) }},
	{"one beside a smaller one", "photo-faint", "its opacity is 0.1", func(p *made) { faded(p, 0.1, nil); faded(p, 1, is{"bw": 200, "bh": 150}) }},
	{"under a card", "photo-faint", "", func(p *made) { layered(p, 1, at{0, 0, 400, 300}) }},
	{"under a layer on a part", "photo-faint", "", func(p *made) { layered(p, 0.95, at{0, 200, 400, 100}) }},

	{"says how tall both are", "column-short", "ends after 400 px, and what is beside it goes on for 1600", func(p *made) { opening(p, "h1", 400, 1600) }},
	{"a picture with a style of its own", "photo-faint", "", func(p *made) { faded(p, 1, nil, styled{"q": [][][]float64{{white}}}) }},
	{"in no row", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600); p.styles[1].(styled)["d"] = "block" }},
	{"in a narrow row", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600); p.els[1].(is)["b"] = at{0, 0, 639, 1600} }},
	{"in a row further down", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600); p.els[1].(is)["b"] = at{0, 648, 1280, 1600} }},
	{"in a column that is a strip", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600, is{"b": at{40, 0, 300, 1600}}) }},
	{"laid over the page", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600, styled{"p": "absolute"}) }},
	{"one under the other", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600); under(p, at{40, 100, 580, 1600}) }},
	{"that begin apart", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600); under(p, at{660, 181, 580, 1600}) }},
	{"in a column of its own colour", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600, styled{"b": grey(200)}) }},
	{"in a column with a line down it", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600, styled{"n": []float64{0, 1, 0, 0}}) }},
	{"in a column with a photo", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600, styled{"i": true}) }},
	{"in a column with a ::before", "column-short", "", func(p *made) {
		opening(p, "h1", 400, 1600)
		p.els[2].(is)["g"] = []any{is{"b": at{40, 0, 580, 1600}, "p": 1, "q": -1}}
	}},
	{"in a column a script moves", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600, styled{"t": true}) }},
	{"beside a pane that scrolls", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600); p.els[1].(is)["b"] = at{0, 60, 1280, 720} }},
	{"fixed in its column", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600); p.styles[3].(styled)["p"] = "fixed" }},
	{"with no title", "column-short", "", func(p *made) { opening(p, "p", 400, 1600) }},
	{"that stays", "column-short", "", func(p *made) { opening(p, "h1", 400, 1600, styled{"p": "sticky"}) }},
	{"on a phone", "column-short", "", func(p *made) { p.more["w"] = 390; opening(p, "h1", 400, 1600) }},
}

// under puts the text of the second column elsewhere.
func under(p *made, b at) { p.texts[1].(is)["b"] = []at{b} }

// layered is a photo under a layer so opaque, and a text on both.
func layered(p *made, by float64, b at, how ...any) {
	faded(p, 1, nil)
	over := p.el(0, "div", b, append([]any{styled{"p": "absolute", "b": []float64{255, 255, 255, by}}}, how...)...)
	p.text(over, "On it", at{10, 210, 60, 20}, is{"u": [][]int{{over, 1, 0}}})
}
