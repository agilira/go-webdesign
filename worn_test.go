// worn_test.go: the colours, the fonts and the labels most pages have
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
)

var (
	violet  = []float64{124, 58, 237, 1}
	cream   = []float64{250, 245, 235, 1}
	clay    = []float64{193, 90, 54, 1}
	oldBook = styled{"f": 48, "ff": "Playfair Display", "rf": true}
)

// wash is a wide box with a gradient of such colours.
func wash(p *made, all ...[]float64) int {
	p.more["laid"] = []any{[]any{is{"k": 1, "q": all}}}
	return p.el(0, "section", large, styled{"gr": 1, "i": true})
}

// headed is a title at y 200, with some words more.
func headed(p *made, tag, words string, how ...any) int {
	h := p.el(0, tag, at{100, 200, 600, 60}, append([]any{styled{"f": 48}}, how...)...)
	p.text(h, words, at{100, 200, 300, 60})
	return h
}

// partly gives a title a part of so many letters, drawn otherwise.
func partly(p *made, n int, how ...any) {
	h := headed(p, "h1", "Bread for all who")
	part := p.el(h, "em", at{400, 200, 200, 60}, append([]any{styled{"f": 48, "d": "inline"}}, how...)...)
	p.text(part, "wake up early in the morning"[:n], at{400, 200, 200, 60})
}

// tinge is a full colour so many degrees round the wheel.
func tinge(deg float64) []float64 {
	c := []float64{0, 0, 0, 1}
	for i, at := range []float64{0, 120, 240} {
		far := math.Abs(math.Mod(deg-at+540, 360) - 180)
		c[i] = 255 * max(0, min(1, 2-far/60))
	}
	return c
}

// tagged is a small label so far above a title.
func tagged(p *made, far float64, says is, how ...any) {
	headed(p, "h2", "Bread for all")
	b := at{100, 200 - far - 16, 120, 16}
	t := is{"k": 9}
	maps.Copy(t, says)
	p.text(p.el(0, "p", b, append([]any{styled{"f": 12, "ls": 1.2}}, how...)...), "OUR BREAD", b, t)
}

// numbered are titles, each with a label by it.
func numbered(p *made, in string, labels ...string) {
	for i, w := range labels {
		y := float64(100 + 200*i)
		box := p.el(0, "div", at{100, y, 600, 120})
		if in != "" {
			box = p.el(box, in, at{100, y, 600, 120})
		}
		b := at{100, y, 20, 16}
		p.text(p.el(box, "span", b, styled{"f": 13}), w, b)
		h := at{100, y + 24, 300, 30}
		p.text(p.el(box, "h3", h, styled{"f": 24}), "Bread", h)
	}
}

func lines(p *made, all ...string) {
	for i, w := range all {
		b := at{100, float64(100 + 60*i), min(200, 20*float64(len([]rune(w)))), 20}
		p.text(p.el(0, "p", b), w, b, is{"l": hasLetters(w), "n": len([]rune(w))})
	}
}

func hasLetters(s string) bool {
	return slices.ContainsFunc([]rune(s), func(r rune) bool { return r >= '0' && r <= 'z' })
}

// inFont is a page of so many letters in a font, and some in another.
func inFont(p *made, font string, n, others int) {
	for i, x := range []struct {
		font string
		n    int
	}{{font, n}, {"Alegreya", others}} {
		b := at{100, float64(100 + 60*i), 200, 20}
		p.text(p.el(0, "p", b, styled{"ff": x.font}), "Bread", b, is{"n": x.n})
	}
}

// tasteful is a page on cream, with a title and a button.
func tasteful(p *made, ground []float64, title styled, button1 []float64) {
	p.styles[0].(styled)["b"] = ground
	headed(p, "h1", "Bread for all", title)
	button(p, styled{"b": button1})
}

var wornEdges = []edge{
	{"how much violet there is", "colours-worn", []float64{58, 100}, []float64{124, 190}, func(p *made, v float64) { wash(p, []float64{124, v, 237, 1}, blue) }},
	{"how opaque a violet is", "colours-worn", []float64{0.5, 1}, []float64{0.4}, func(p *made, v float64) { wash(p, dim(violet, v), dim(blue, v)) }},
	{"how wide what is violet is", "colours-worn", []float64{40, 900}, []float64{39}, func(p *made, v float64) {
		p.els[wash(p, violet, blue)].(is)["b"] = at{0, 0, v, 40}
	}},
	{"how pale a page is", "palette-cream", []float64{209, 235, 244}, []float64{208, 245, 201}, func(p *made, v float64) { tasteful(p, []float64{250, 245, v, 1}, oldBook, clay) }},
	{"how much colour clay has", "palette-cream", []float64{90, 140}, []float64{89, 40}, func(p *made, v float64) { tasteful(p, cream, oldBook, []float64{200, 200 - 0.75*v, 200 - v, 1}) }},
	{"how bright clay is", "palette-cream", []float64{235, 180}, []float64{236, 255}, func(p *made, v float64) { tasteful(p, cream, oldBook, []float64{v, v - 90, v - 120, 1}) }},
	{"which colour clay is", "palette-cream", []float64{0.14, 0.53}, []float64{0.12, 0.55}, func(p *made, v float64) { tasteful(p, cream, oldBook, []float64{200, 80 + 120*v, 80, 1}) }},
	{"how tall what is violet is", "colours-worn", []float64{24, 90}, []float64{23}, func(p *made, v float64) {
		p.els[wash(p, violet, blue)].(is)["b"] = at{0, 0, 400, v}
	}},
	{"which colour is next to violet", "colours-worn", []float64{170, 200, 345}, []float64{169, 346, 60}, func(p *made, v float64) { wash(p, tinge(270), tinge(v)) }},
	{"which colour is a violet", "colours-worn", []float64{248, 315}, []float64{247, 316}, func(p *made, v float64) { wash(p, tinge(v), tinge(200)) }},
	{"how near two violets are", "colours-worn", []float64{262, 278}, []float64{263, 270, 277}, func(p *made, v float64) { wash(p, tinge(270), tinge(v)) }},
	{"how much of the titles is in a font", "font-worn", []float64{5, 10}, []float64{4, 1}, func(p *made, v float64) {
		inFont(p, "Alegreya", 1000, 0)
		headed(p, "h1", "Bread", styled{"ff": "Inter"})
		p.texts[len(p.texts)-1].(is)["n"] = v
		b := at{100, 400, 600, 60}
		p.text(p.el(0, "h2", b, styled{"f": 40, "ff": "Alegreya"}), "Salt", b, is{"n": 10 - v})
	}},
	{"how much of a page is in a font", "font-worn", []float64{30, 90}, []float64{29, 5}, func(p *made, v float64) { inFont(p, "Inter", int(v), 100-int(v)) }},
	{"how large a title is", "title-dressed", []float64{32, 80}, []float64{31}, func(p *made, v float64) {
		partly(p, 7, styled{"it": true})
		for _, s := range p.styles[1:] {
			s.(styled)["f"] = v
		}
	}},
	{"how many letters are drawn otherwise", "title-dressed", []float64{2, 27}, []float64{1}, func(p *made, v float64) { partly(p, int(v), styled{"it": true}) }},
	{"how far a label is from its title", "label-over-title", []float64{0, 40}, []float64{41, 90}, func(p *made, v float64) { tagged(p, v, nil) }},
	{"how large a label is", "label-over-title", []float64{12, 16}, []float64{17, 20}, func(p *made, v float64) { tagged(p, 8, nil, styled{"f": v}) }},
	{"how far its letters are", "label-over-title", []float64{0.72, 3}, []float64{0.7, 0}, func(p *made, v float64) { tagged(p, 8, nil, styled{"ls": v}) }},
	{"how long a label is", "label-over-title", []float64{2, 40}, []float64{1, 41}, func(p *made, v float64) { tagged(p, 8, is{"n": v}) }},
	{"how large a label is by its title", "label-over-title", []float64{14}, []float64{15}, func(p *made, v float64) {
		tagged(p, 8, nil, styled{"f": v})
		p.styles[1].(styled)["f"] = 28
	}},
	{"how far a label goes into its title", "label-over-title", []float64{-2}, []float64{-3, -10}, func(p *made, v float64) { tagged(p, v, nil) }},
	{"how wide a pill is", "label-over-title", []float64{24, 90}, []float64{23, 16}, func(p *made, v float64) {
		tagged(p, 8, is{"k": nil, "b": []at{{100, 176, v, 16}}}, styled{"ls": 0, "rad": 999, "b": grey(230)}, is{"b": at{100, 176, v, 16}})
	}},
	{"how tall a pill is", "label-over-title", []float64{16, 48}, []float64{49}, func(p *made, v float64) {
		tagged(p, 8, is{"k": nil}, styled{"ls": 0, "rad": 999, "b": grey(230)}, is{"b": at{100, 100, 300, v}})
	}},
	{"how far a number is from its title", "titles-numbered", []float64{60, 0}, []float64{61, 200}, func(p *made, v float64) {
		for i, w := range []string{"01", "02"} {
			y := float64(100 + 400*i)
			b, h := at{100, y, 20, 16}, at{100, y + 16 + v, 300, 30}
			p.text(p.el(0, "span", b), w, b)
			p.text(p.el(0, "h3", h, styled{"f": 24}), "Bread", h)
		}
	}},
	{"how many stars", "signs-in-row", []float64{3, 5}, []float64{2, 1}, func(p *made, v float64) { lines(p, strings.Repeat("★", int(v))) }},
	{"how far a number is from its stars", "signs-in-row", []float64{13, 60}, []float64{12, 0}, func(p *made, v float64) {
		lines(p, "★★★★★")
		b := at{100, 120 + v, 100, 20}
		p.text(p.el(0, "p", b), "4.8 of 5", b)
	}},
	{"how large the title under a label is", "label-over-title", []float64{28, 60}, []float64{27}, func(p *made, v float64) {
		tagged(p, 8, nil)
		p.styles[1].(styled)["f"] = v
	}},
}

var wornCases = []oneCase{
	{"from violet to blue", "colours-worn", "goes from violet to another colour next to it", func(p *made) { wash(p, violet, blue) }},
	{"from violet to pink", "colours-worn", "goes from violet", func(p *made) { wash(p, violet, []float64{236, 72, 153, 1}) }},
	{"from violet to yellow", "colours-worn", "", func(p *made) { wash(p, violet, []float64{250, 204, 21, 1}) }},
	{"from blue to green", "colours-worn", "", func(p *made) { wash(p, blue, []float64{34, 197, 94, 1}) }},
	{"from violet to itself, darker", "colours-worn", "", func(p *made) { wash(p, violet, []float64{76, 29, 149, 1}) }},
	{"from violet to blue, before", "colours-worn", "goes from violet", func(p *made) {
		p.more["laid"] = []any{[]any{is{"k": 1, "q": [][]float64{violet, blue}}}}
		stuck(p, is{"b": large, "q": -1, "l": 1, "o": 1})
	}},
	{"from violet to blue, before, not shown yet", "colours-worn", "", func(p *made) {
		p.more["laid"] = []any{[]any{is{"k": 1, "q": [][]float64{violet, blue}}}}
		stuck(p, is{"b": large, "q": -1, "l": 1, "o": 0.1})
	}},
	{"a violet to choose", "colours-worn", "", func(p *made) { p.els[wash(p, violet, blue)].(is)["l"] = true }},
	{"the violet of a chart", "colours-worn", "", func(p *made) { p.els[wash(p, violet, blue)].(is)["t"] = "figure" }},
	{"one violet alone", "colours-worn", "", func(p *made) { wash(p, violet) }},
	{"a button of the violet of all", "colours-worn", `"Reserve" is of the violet`, func(p *made) { button(p, styled{"b": []float64{99, 102, 241, 1}}) }},
	{"a small button of the violet of all", "colours-worn", "", func(p *made) { button(p, styled{"b": []float64{99, 102, 241, 1}}, is{"b": at{100, 100, 20, 20}}) }},
	{"from violet to a grey", "colours-worn", "", func(p *made) { wash(p, violet, grey(120)) }},
	{"a button of a violet of its own", "colours-worn", "", func(p *made) { button(p, styled{"b": []float64{90, 40, 110, 1}}) }},
	{"a box of the violet of all, no button", "colours-worn", "", func(p *made) { plate(p, styled{"b": []float64{99, 102, 241, 1}}) }},

	{"cream, serifs and clay", "palette-cream", "cream ground, serifs in the title and a colour of clay", func(p *made) { tasteful(p, cream, oldBook, clay) }},
	{"cream, serifs and green", "palette-cream", "", func(p *made) { tasteful(p, cream, oldBook, []float64{30, 90, 60, 1}) }},
	{"cream, no serifs and clay", "palette-cream", "", func(p *made) { tasteful(p, cream, styled{"f": 48}, clay) }},
	{"white, serifs and clay", "palette-cream", "", func(p *made) { tasteful(p, white, oldBook, clay) }},
	{"cream, a serif known by its name, and clay", "palette-cream", "cream ground", func(p *made) { tasteful(p, cream, styled{"f": 48, "ff": "Fraunces Variable"}, clay) }},
	{"cream on what is not seen", "palette-cream", "", func(p *made) {
		tasteful(p, white, oldBook, clay)
		p.el(0, "div", at{0, 0, 1280, 720}, styled{"b": cream, "o": 0})
	}},
	{"a cream button on white", "palette-cream", "", func(p *made) {
		tasteful(p, white, oldBook, clay)
		p.el(0, "div", at{0, 0, 1280, 200}, styled{"b": cream})
		p.el(0, "div", at{100, 0, 300, 720}, styled{"b": cream})
	}},
	{"clay on what is not seen", "palette-cream", "", func(p *made) {
		tasteful(p, cream, oldBook, clay)
		p.styles[2].(styled)["o"] = 0
	}},
	{"clay in the letters", "palette-cream", "cream ground", func(p *made) {
		tasteful(p, cream, oldBook, black)
		p.text(p.el(0, "p", at{100, 400, 200, 20}, styled{"c": clay}), "Our bread", at{100, 400, 100, 20})
	}},

	{"a font of most pages", "font-worn", `is written in "Inter", as most pages are`, func(p *made) { inFont(p, "Inter", 100, 0) }},
	{"a font as a builder names it", "font-worn", "most pages", func(p *made) { inFont(p, "__Space_Grotesk_a1b2c3", 100, 0) }},
	{"a font few have", "font-worn", "", func(p *made) { inFont(p, "Alegreya", 100, 0) }},
	{"that of the computer", "font-worn", "", func(p *made) { inFont(p, "system-ui", 100, 0) }},
	{"only the titles in it", "font-worn", "most pages", func(p *made) {
		inFont(p, "Alegreya", 1000, 0)
		headed(p, "h1", "Bread for all", styled{"ff": "Inter"})
	}},

	{"letters cut out of a shade", "letters-shaded", "letters filled with a shade", func(p *made) {
		wash(p, violet, blue)
		headed(p, "h1", "Bread", styled{"gt": 1, "h": true, "b": none})
	}},
	{"letters cut out of one colour", "letters-shaded", "", func(p *made) {
		wash(p, blue, blue)
		headed(p, "h1", "Bread", styled{"gt": 1, "h": true, "b": none})
	}},

	{"a part of a title in italics", "title-dressed", `"wake up" is a part of a title in italics`, func(p *made) { partly(p, 7, styled{"it": true}) }},
	{"a part of a title in a colour", "title-dressed", "in a colour of its own", func(p *made) { partly(p, 7, styled{"c": blue}) }},
	{"a part of a title in a shade, told by its letters", "title-dressed", "", func(p *made) {
		wash(p, violet, blue)
		partly(p, 7, styled{"gt": 1})
	}},
	{"a part of a title in a paler grey", "title-dressed", "", func(p *made) { partly(p, 7, styled{"c": grey(120)}) }},
	{"a part as the rest", "title-dressed", "", func(p *made) { partly(p, 7) }},
	{"a title of a colour, all in italics", "title-dressed", "", func(p *made) {
		partly(p, 7, styled{"it": true})
		p.styles[1].(styled)["it"] = true
	}},
	{"a sign in a title", "title-dressed", "", func(p *made) {
		partly(p, 7, styled{"c": blue})
		p.texts[1].(is)["l"] = nil
	}},
	{"a link in a title", "title-dressed", "", func(p *made) { partly(p, 7, styled{"c": blue}, is{"k": true}) }},
	{"a part of a title longer than the rest", "title-dressed", "wake up early in the mornin", func(p *made) { partly(p, 27, styled{"c": blue}) }},
	{"the name of a book in a title", "title-dressed", "", func(p *made) { partly(p, 7, styled{"it": true}, is{"t": "cite"}) }},
	{"a word one explains in a title", "title-dressed", "", func(p *made) { partly(p, 7, styled{"it": true}, is{"t": "dfn"}) }},
	{"a key in a title", "title-dressed", "", func(p *made) { partly(p, 7, styled{"c": blue}, is{"t": "kbd"}) }},
	{"a price in a title", "title-dressed", "", func(p *made) {
		partly(p, 7, styled{"c": blue})
		p.texts[1].(is)["w"] = "20% off"
	}},
	{"a part of a title in nearly its colour", "title-dressed", "", func(p *made) {
		partly(p, 7, styled{"c": blue})
		p.styles[1].(styled)["c"] = []float64{64, 130, 240, 1}
	}},
	{"a large title in italics, with serifs", "title-dressed", "a large title all in italics", func(p *made) {
		headed(p, "h1", "Bread", styled{"it": true, "rf": true})
	}},
	{"a large title in italics, in two parts", "title-dressed", "a large title all in italics", func(p *made) {
		partly(p, 7, styled{"it": true, "rf": true})
		p.styles[1].(styled)["it"], p.styles[1].(styled)["rf"] = true, true
	}},
	{"a large title in italics, with none", "title-dressed", "", func(p *made) { headed(p, "h1", "Bread", styled{"it": true}) }},
	{"a smaller title in italics", "title-dressed", "", func(p *made) { headed(p, "h1", "Bread", styled{"it": true, "rf": true, "f": 40}) }},

	{"a label over a title", "label-over-title", `"OUR BREAD" is a small label over the title "Bread for all"`, func(p *made) { tagged(p, 8, nil) }},
	{"a line over a title", "label-over-title", "", func(p *made) { tagged(p, 8, is{"k": nil}) }},
	{"a pill over a title", "label-over-title", "a small label", func(p *made) {
		tagged(p, 8, is{"k": nil}, styled{"ls": 0, "rad": 999, "b": grey(230)})
	}},
	{"a pill with a dot in it, over a title", "label-over-title", "a small label", func(p *made) {
		tagged(p, 8, is{"k": nil}, styled{"ls": 0})
		p.els[2].(is)["p"] = 3
		p.els = append(p.els[:2], is{"t": "div", "p": 0, "r": -1, "b": at{90, 172, 150, 24}, "s": len(p.styles)}, p.els[2])
		p.els[3].(is)["p"] = 2
		p.texts[1].(is)["e"], p.texts[1].(is)["u"] = 3, [][]int{{3, 2, 0}}
		pill := maps.Clone(p.styles[2].(styled))
		pill["rad"], pill["b"] = 999, grey(230)
		p.styles = append(p.styles, pill)
	}},
	{"a few words of a colour over a title", "label-over-title", "a small label", func(p *made) { tagged(p, 8, is{"k": nil}, styled{"ls": 0, "c": blue, "w": 600}) }},
	{"a weak line of a colour over a title", "label-over-title", "", func(p *made) { tagged(p, 8, is{"k": nil}, styled{"ls": 0, "c": blue, "w": 500}) }},
	{"a strong grey line over a title", "label-over-title", "", func(p *made) { tagged(p, 8, is{"k": nil}, styled{"ls": 0, "c": grey(130), "w": 600}) }},
	{"a page of a colour, by its letters", "label-over-title", "", func(p *made) {
		tagged(p, 8, is{"k": nil}, styled{"ls": 0, "c": blue, "w": 600})
		b := at{100, 400, 600, 200}
		p.text(p.el(0, "p", b, styled{"c": blue}), "Our bread", b, is{"n": 400})
		p.text(p.el(0, "p", b), "Salt", b)
		p.text(p.el(0, "p", b), "Oil", b)
	}},
	{"a page all of a colour", "label-over-title", "", func(p *made) {
		tagged(p, 8, is{"k": nil}, styled{"ls": 0, "c": blue, "w": 600})
		p.styles[1].(styled)["c"] = blue
	}},
	{"a warning over a title", "label-over-title", "", func(p *made) { tagged(p, 8, is{"k": nil}, styled{"ls": 0, "c": blue, "w": 600}, is{"l": true}) }},
	{"a cell over a title", "label-over-title", "", func(p *made) {
		p.els[0].(is)["t"] = "table"
		tagged(p, 8, is{"k": nil}, styled{"ls": 0, "c": blue, "w": 600})
	}},
	{"a word of a line over a title", "label-over-title", "", func(p *made) { tagged(p, 8, is{"k": nil}, styled{"ls": 0, "c": blue, "w": 600, "d": "inline"}) }},
	{"a year over a title", "label-over-title", "", func(p *made) { tagged(p, 8, is{"w": "MAY 2026"}) }},
	{"a link over a title", "label-over-title", "", func(p *made) { tagged(p, 8, nil, is{"k": true}) }},
	{"where one is, over a title", "label-over-title", "", func(p *made) {
		tagged(p, 8, nil)
		p.els[2].(is)["t"] = "nav"
	}},
	{"how many there are, over a title", "label-over-title", "", func(p *made) { tagged(p, 8, is{"w": "12 LEFT"}) }},
	{"signs over a title", "label-over-title", "", func(p *made) { tagged(p, 8, is{"l": nil}) }},
	{"a title over a title", "label-over-title", "", func(p *made) { tagged(p, 8, nil, is{"t": "h3"}) }},
	{"a label over a title not there", "label-over-title", "", func(p *made) {
		tagged(p, 8, nil)
		p.styles[1].(styled)["o"] = 0
	}},
	{"a label over a number", "label-over-title", "", func(p *made) {
		tagged(p, 8, nil)
		p.texts[0].(is)["w"] = "318"
	}},
	{"what ends a section, over the next", "label-over-title", "", func(p *made) {
		headed(p, "h2", "Bread for all")
		b := at{100, 176, 120, 16}
		p.text(p.el(p.el(0, "section", b), "p", b, styled{"f": 12, "ls": 1.2}), "PHOTO BY ANNA", b, is{"k": 11})
	}},
	{"a label beside a title", "label-over-title", "", func(p *made) {
		tagged(p, 8, nil)
		p.texts[1].(is)["b"] = []at{{900, 170, 100, 16}}
	}},

	{"titles with a number each", "titles-numbered", `"01" is a number by a title, and says nothing`, func(p *made) { numbered(p, "", "01", "02", "03") }},
	{"numbers with a line", "titles-numbered", "a number", func(p *made) { numbered(p, "", "01 / Bread", "02 / Salt") }},
	{"numbers with words after", "titles-numbered", "a number", func(p *made) { numbered(p, "", "01 Bread", "02 Salt") }},
	{"numbers with letters right after", "titles-numbered", "", func(p *made) { numbered(p, "", "01b", "02b") }},
	{"arabic figures", "titles-numbered", "a number", func(p *made) { numbered(p, "", "٠١", "٠٢") }},
	{"steps", "titles-numbered", "", func(p *made) { numbered(p, "", "1", "2", "3") }},
	{"a list in order", "titles-numbered", "", func(p *made) { numbered(p, "ol", "01", "02", "03") }},
	{"one number", "titles-numbered", "", func(p *made) { numbered(p, "", "01") }},
	{"the same number twice", "titles-numbered", "", func(p *made) { numbered(p, "", "05", "05") }},
	{"large numbers", "titles-numbered", "", func(p *made) { numbered(p, "", "42", "98") }},
	{"three figures", "titles-numbered", "", func(p *made) { numbered(p, "", "012", "025") }},
	{"a zero and a letter", "titles-numbered", "", func(p *made) { numbered(p, "", "0a12", "0b34") }},
	{"rows of a table", "titles-numbered", "", func(p *made) { numbered(p, "table", "01", "02") }},
	{"numbers by no title", "titles-numbered", "", func(p *made) { lines(p, "01", "02", "03") }},

	{"emojis for icons", "emoji-icons", "is an emoji in the place of an icon", func(p *made) { numbered(p, "", "🚀", "🔒") }},
	{"an emoji before the words of a button", "emoji-icons", "an emoji", func(p *made) {
		for range 2 {
			p.text(button(p), "🚀 Go", at{101, 110, 60, 20})
		}
	}},
	{"one emoji", "emoji-icons", "", func(p *made) { numbered(p, "", "🚀") }},
	{"emojis in a text", "emoji-icons", "", func(p *made) { lines(p, "🚀 goes the bread", "and the salt 🧂") }},
	{"flags", "emoji-icons", "", func(p *made) { numbered(p, "", "🇮🇹", "🇫🇷", "🇩🇪") }},
	{"signs", "emoji-icons", "", func(p *made) { numbered(p, "", "✓", "→", "×") }},
	{"a sign asked for as an emoji", "emoji-icons", "an emoji", func(p *made) { numbered(p, "", "⚡\ufe0f", "❤\ufe0f") }},

	{"emojis that ask for nothing", "emoji-icons", "an emoji", func(p *made) { numbered(p, "", "✨", "⚡", "✅") }},
	{"the last of the emojis", "emoji-icons", "an emoji", func(p *made) { numbered(p, "", "🫠", "🫶") }},
	{"emojis of more parts", "emoji-icons", "an emoji", func(p *made) { numbered(p, "", "👩\u200d🍳", "👨\u200d🌾") }},
	{"an emoji beside its title", "emoji-icons", "an emoji", func(p *made) {
		for i := range 2 {
			b, h := at{100, float64(100 + 90*i), 24, 24}, at{130, float64(100 + 90*i), 200, 24}
			p.text(p.el(0, "span", b), "🚀", b, is{"l": nil})
			p.text(p.el(0, "h3", h), "Bread", h)
		}
	}},
	{"letters past the emojis", "emoji-icons", "", func(p *made) { numbered(p, "", "𠀀", "𠀁") }},
	{"emojis by no title", "emoji-icons", "", func(p *made) { lines(p, "👍", "🚀") }},
	{"emojis to choose from", "emoji-icons", "", func(p *made) {
		for range 3 {
			p.text(button(p), "👍 12", at{101, 110, 60, 20})
		}
	}},
	{"a list of emojis", "emoji-icons", "an emoji", func(p *made) {
		for range 2 {
			p.text(p.el(0, "li", at{100, 100, 200, 20}), "✅ Bread", at{100, 100, 200, 20})
		}
	}},
	{"who wrote it, and when", "words-dotted", "", func(p *made) { lines(p, "Anna · 4 May · Milan", "Ugo · 5 May · Turin") }},
	{"words with dots between", "words-dotted", "strings words together with dots", func(p *made) { lines(p, "Bread · Salt · Oil", "Milan · Turin · Rome") }},
	{"one line with dots", "words-dotted", "", func(p *made) { lines(p, "Bread · Salt · Oil") }},
	{"two words with a dot", "words-dotted", "", func(p *made) { lines(p, "12 May · 5 min", "13 May · 6 min") }},

	{"stars for a number", "signs-in-row", `is a row of 5 stars`, func(p *made) { lines(p, "★★★★★") }},
	{"stars with room between", "signs-in-row", `is a row of 5 stars`, func(p *made) { lines(p, "★ ★ ★ ★ ☆") }},
	{"stars with the number beside", "signs-in-row", "", func(p *made) {
		lines(p, "★★★★★")
		b := at{210, 100, 100, 20}
		p.text(p.el(0, "p", b), "4.8 of 5", b)
	}},
	{"a star in each its own", "signs-in-row", "is a row of 5 stars", func(p *made) {
		in := p.el(0, "div", at{100, 100, 100, 20})
		for i := range 5 {
			b := at{100 + 20*float64(i), 100, 20, 20}
			p.text(p.el(in, "span", b), "★", b, is{"l": nil, "n": 1})
		}
	}},
	{"stars of a button", "signs-in-row", "", func(p *made) { p.text(button(p), "★★★★", at{101, 110, 60, 20}) }},
	{"stars drawn as emojis", "signs-in-row", "a row of 3 stars", func(p *made) { lines(p, "⭐\ufe0f⭐\ufe0f⭐\ufe0f") }},
	{"stars not there", "signs-in-row", "", func(p *made) { lines(p, "★★★"); p.styles[1].(styled)["o"] = 0 }},
	{"a star in each its own, with the number", "signs-in-row", "", func(p *made) {
		in := p.el(0, "div", at{100, 100, 300, 20})
		for i := range 5 {
			b := at{100 + 20*float64(i), 100, 20, 20}
			p.text(p.el(in, "span", b), "★", b, is{"l": nil, "n": 1})
		}
		b := at{204, 100, 30, 20}
		p.text(p.el(in, "b", b), "4.8", b)
	}},
	{"the number before a star in each its own", "signs-in-row", "", func(p *made) {
		in := p.el(0, "div", at{100, 100, 300, 20})
		b := at{100, 100, 30, 20}
		p.text(p.el(in, "b", b), "4.8", b)
		for i := range 5 {
			b := at{220 - 20*float64(i), 100, 20, 20}
			p.text(p.el(in, "span", b), "★", b, is{"l": nil, "n": 1})
		}
	}},
	{"stars far one from the other", "signs-in-row", "", func(p *made) {
		in := p.el(0, "div", at{100, 100, 900, 20})
		for i := range 3 {
			b := at{100 + 300*float64(i), 100, 20, 20}
			p.text(p.el(in, "span", b), "★", b, is{"l": nil, "n": 1})
		}
	}},
	{"stars with a number under, far to the side", "signs-in-row", "a row of 5 stars", func(p *made) {
		lines(p, "★★★★★")
		b := at{900, 124, 100, 20}
		p.text(p.el(0, "p", b), "318 loaves", b)
	}},
	{"a star on each line", "signs-in-row", "", func(p *made) {
		for i := range 4 {
			b := at{100, float64(100 + 60*i), 20, 20}
			p.text(p.el(0, "p", b), "★", b, is{"l": nil, "n": 1})
		}
	}},
	{"stars and a half", "signs-in-row", "a row of 5 stars", func(p *made) { lines(p, "★★★★⯨") }},
	{"stars to choose by", "signs-in-row", "", func(p *made) { p.text(p.el(0, "label", at{100, 100, 100, 20}), "★★★★", at{100, 100, 100, 20}) }},
	{"stars of a hotel", "signs-in-row", "", func(p *made) { headed(p, "h1", "★★★★") }},
	{"notes, hearts and pieces", "signs-in-row", "", func(p *made) { lines(p, "♫ ♪ ♫", "♥♥♥", "♜♞♝") }},
	{"stars of a field", "signs-in-row", "", func(p *made) {
		p.text(p.el(0, "input", at{100, 100, 100, 20}), "★★★★", at{100, 100, 100, 20}, is{"f": true})
	}},
	{"what goes on", "signs-in-row", "", func(p *made) { lines(p, "...", "———", "* * *") }},
	{"two signs", "signs-in-row", "", func(p *made) { lines(p, "★★") }},
}

// What the system of a page is made of is a choice: it is not told.
func TestWornYetChosen(t *testing.T) {
	p := newPage()
	inFont(p, "Inter", 100, 0)
	wash(p, violet, blue)
	button(p, styled{"b": []float64{99, 102, 241, 1}})
	r, err := Check(p.data(t), Options{System: System{Fonts: []string{"Inter", "Alegreya"}, Colors: []string{"#7c3aed", "#6366f1", "#000000", "#ffffff"}}})
	if err != nil {
		t.Fatal(err)
	}
	if said(r, "font-worn") != nil || said(r, "colours-worn") != nil {
		t.Error(r)
	}
}

// Who chooses a font may leave these out, and changes nothing of the list.
func TestWornFonts(t *testing.T) {
	all := WornFonts()
	if !slices.Contains(all, "inter") || slices.Contains(all, "alegreya") {
		t.Error(all)
	}
	all[0] = "changed"
	if slices.Contains(WornFonts(), "changed") {
		t.Error("the list can be changed")
	}
	for _, f := range WornFonts() {
		if family(f) != f {
			t.Errorf("%q is not written as it is compared", f)
		}
	}
}
