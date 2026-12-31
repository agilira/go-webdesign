// space_test.go: the rules on the room things have, no browser
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"maps"
	"testing"
)

const sentence = "A text that is long enough to be read with calm"

// card is a grey box of 400 x 200 with a sentence in it, that has so much
// room on its left, above, on its right and below.
func card(p *made, left, over, right, under float64, how ...any) int {
	in := p.el(0, "div", at{100, 100, 400, 200}, append([]any{styled{"b": grey(200)}}, how...)...)
	p.text(p.el(in, "p", at{100, 100, 400, 200}), sentence, at{100 + left, 100 + over, 400 - left - right, 200 - over - under})
	return in
}

// flat is a card with a line of letters of 16 px, and so much room over and
// under it.
func flat(p *made, over, under float64, how ...any) int {
	in := p.el(0, "div", at{100, 100, 400, 16 + over + under}, append([]any{styled{"b": grey(200)}}, how...)...)
	p.text(p.el(in, "p", at{100, 100, 400, 100}), sentence, at{120, 100 + over, 300, 16})
	return in
}

// row is a row that scrolls sideways, of three cards, the first at left.
func row(p *made, left float64, how ...any) {
	in := p.el(0, "div", at{0, 100, 1280, 200}, append([]any{styled{"x": "auto"}}, how...)...)
	for i := range 3 {
		p.el(in, "article", at{left + 600*float64(i), 100, 580, 200}, styled{"b": grey(200)})
	}
}

// cards is a row that scrolls, of cards so large.
func cards(p *made, w, h float64) {
	in := p.el(0, "div", at{0, 100, 1280, 200}, styled{"x": "auto"})
	for i := range 20 {
		p.el(in, "article", at{(w + 20) * float64(i), 100, w, h}, styled{"b": grey(200)})
	}
}

// labelled puts a label so near over the titles of titled, far from what is
// before them.
func labelled(p *made, near, size float64) {
	for i := range 2 {
		b := at{100, 1000*float64(i) + 280 - near, 80, 20}
		p.text(p.el(0, "p", b, styled{"f": size}), "Service", b)
	}
}

// between puts a thing in the room over the titles of titled.
func between(draw func(y float64)) {
	for i := range 2 {
		draw(1000*float64(i) + 100)
	}
}

// titled is twice a text, a title and a text, with so much room between.
func titled(p *made, over, under float64, how ...any) {
	for i := range 2 {
		y := 1000 * float64(i)
		p.text(p.el(0, "p", at{100, y, 600, 100}), sentence+sentence, at{100, y, 600, 100})
		p.text(p.el(0, "h2", at{100, y + 100 + over, 600, 40}, append([]any{styled{"f": 32}}, how...)...), "A title", at{100, y + 100 + over, 300, 40})
		p.text(p.el(0, "p", at{100, y + 140 + over + under, 600, 100}), sentence, at{100, y + 140 + over + under, 600, 100})
	}
}

var spaces = []edge{
	{"room on the left", "box-padding", []float64{0, 7, -2.5}, []float64{8, 20, -2.6}, func(p *made, v float64) { card(p, v, 20, 20, 20) }},
	{"room on the right", "box-padding", []float64{0, 7}, []float64{8, 20}, func(p *made, v float64) { card(p, 20, 20, v, 20) }},
	{"room above", "box-padding", []float64{0, 5}, []float64{6, 20}, func(p *made, v float64) { flat(p, v, 20) }},
	{"room below", "box-padding", []float64{0, 5}, []float64{6, 20}, func(p *made, v float64) { flat(p, 20, v) }},
	{"larger letters want more", "box-padding", []float64{11}, []float64{12}, func(p *made, v float64) {
		card(p, v, 20, 20, 20)
		p.styles[2].(styled)["f"] = 24
	}},
	{"never more than 16 px", "box-padding", []float64{15}, []float64{16}, func(p *made, v float64) {
		card(p, v, 20, 20, 20)
		p.styles[2].(styled)["f"] = 90
	}},
	{"a line is as tall as its letters", "box-padding", []float64{16, 20}, []float64{30, 40}, func(p *made, v float64) {
		in := p.el(0, "div", at{100, 100, 400, 60}, styled{"b": grey(200)})
		p.text(p.el(in, "p", at{100, 100, 400, 60}), sentence, at{120, 100, 300, v})
	}},
	{"past the line itself", "box-padding", []float64{8, 11}, []float64{12}, func(p *made, v float64) {
		card(p, v, 20, 20, 20, styled{"n": []float64{4, 4, 4, 4}})
	}},
	{"a band as wide as the window but for its bar", "box-padding", []float64{1261}, []float64{1262, 1265}, func(p *made, v float64) {
		p.text(p.el(0, "div", at{0, 0, v, 200}, styled{"b": grey(200)}), sentence, at{0, 50, 400, 20})
	}},
	{"a band as wide as the window", "box-padding", []float64{100}, []float64{0}, func(p *made, v float64) {
		in := p.el(0, "div", at{v, 0, 1280 - v, 200}, styled{"b": grey(200)})
		p.text(in, sentence, at{v, 50, 400, 20})
	}},
	{"how long the words are", "box-padding", []float64{21}, []float64{20}, func(p *made, v float64) {
		card(p, 0, 20, 20, 20)
		p.texts[0].(is)["n"] = v
	}},

	{"how wide a box is", "box-padding", []float64{101}, []float64{100}, func(p *made, v float64) {
		p.text(p.el(0, "div", at{100, 100, v, 200}, styled{"b": grey(200)}), sentence, at{100, 120, 90, 100})
	}},

	{"from the side", "text-at-edge", []float64{0, 10.9}, []float64{11, 16, -3}, func(p *made, v float64) { p.text(0, sentence, at{v, 50, 600, 20}) }},
	{"from the other side", "text-at-edge", []float64{0, 10.9}, []float64{11, 16, -3}, func(p *made, v float64) { p.text(0, sentence, at{680 - v, 50, 600, 20}) }},
	{"from the side of a phone", "text-at-edge", []float64{0, 10.9}, []float64{11, 16}, func(p *made, v float64) {
		p.more["w"] = 390
		p.text(0, sentence, at{v, 50, 300, 20})
	}},
	{"how long what is at the side is", "text-at-edge", []float64{41}, []float64{40}, func(p *made, v float64) { p.text(0, sentence, at{0, 50, 600, 20}, is{"n": v}) }},

	{"from the side of the window", "cards-at-edge", []float64{0, 3.9}, []float64{4, 24, -30}, func(p *made, v float64) { row(p, v) }},

	{"how wide a card is", "cards-at-edge", []float64{80}, []float64{79}, func(p *made, v float64) { cards(p, v, 200) }},
	{"how tall a card is", "cards-at-edge", []float64{60}, []float64{59}, func(p *made, v float64) { cards(p, 200, v) }},

	{"how near a label is", "title-adrift", []float64{29}, []float64{28}, func(p *made, v float64) {
		titled(p, 200, 60)
		labelled(p, v, 12)
	}},
	{"how long a label is", "title-adrift", []float64{81}, []float64{80}, func(p *made, v float64) {
		titled(p, 200, 60)
		labelled(p, 10, 40)
		for _, t := range p.texts[len(p.texts)-2:] {
			t.(is)["n"] = v
		}
	}},
	{"how far apart cards are", "cards-at-edge", []float64{4, 20}, []float64{0, 3}, func(p *made, v float64) {
		in := p.el(0, "div", at{0, 100, 1280, 200}, styled{"x": "auto"})
		for i := range 4 {
			p.el(in, "article", at{(400 + v) * float64(i), 100, 400, 200}, styled{"b": grey(200)})
		}
	}},
	{"how alike in height cards are", "cards-at-edge", []float64{200, 160}, []float64{159, 400}, func(p *made, v float64) {
		in := p.el(0, "div", at{0, 100, 1280, 200}, styled{"x": "auto"})
		p.el(in, "article", at{0, 100, 800, 200}, styled{"b": grey(200)})
		p.el(in, "article", at{820, 100, 800, v}, styled{"b": grey(200)})
	}},
	{"a cell of a table", "box-padding", []float64{0, 2.9}, []float64{3, 12}, func(p *made, v float64) {
		p.text(p.el(0, "td", at{100, 100, 400, 200}, styled{"n": []float64{1, 1, 1, 1}}), sentence, at{101 + v, 120, 300, 100})
	}},
	{"large letters and what is over them", "box-padding", []float64{9}, []float64{10}, func(p *made, v float64) {
		p.text(p.el(0, "div", at{100, 100, 900, 200}, styled{"b": grey(200), "f": 56}), sentence, at{140, 100 + v, 700, 56})
	}},
	{"letters as wide as two", "box-padding", []float64{11}, []float64{10}, func(p *made, v float64) {
		card(p, 0, 20, 20, 20)
		maps.Copy(p.texts[0].(is), is{"n": v, "s": true})
	}},
	{"nearer to what is before", "title-adrift", []float64{8, 20, 28}, []float64{30, 40, 80}, func(p *made, v float64) { titled(p, v, 40) }},
	{"by a little", "title-adrift", []float64{12}, []float64{11}, func(p *made, v float64) { titled(p, 0, v) }},
	{"far from its text", "title-adrift", []float64{160}, []float64{161}, func(p *made, v float64) { titled(p, 20, v) }},
}

var spaceCases = []oneCase{
	{"says how much", "box-padding", "has 3 px on its left between its words and its side", func(p *made) { card(p, 3, 20, 20, 20) }},
	{"says the worst", "box-padding", "has 1 px below", func(p *made) {
		p.text(flat(p, 20, 1), sentence, at{103, 110, 100, 16})
	}},
	{"in a line", "box-padding", "", func(p *made) { card(p, 0, 0, 0, 0, styled{"d": "inline"}) }},
	{"of the colour of the page", "box-padding", "", func(p *made) { card(p, 0, 0, 0, 0, styled{"b": white}) }},
	{"above, where a box of the same ground ends", "box-padding", "", func(p *made) {
		p.el(0, "div", at{100, 0, 400, 100}, styled{"b": grey(200)})
		flat(p, 0, 20)
	}},
	{"above, where a box of another ground ends", "box-padding", "above", func(p *made) {
		p.el(0, "div", at{100, 0, 400, 100}, styled{"b": grey(100)})
		flat(p, 0, 20)
	}},
	{"below, where a box of the same ground begins", "box-padding", "", func(p *made) {
		flat(p, 20, 0)
		p.el(0, "div", at{100, 136, 400, 100}, styled{"b": grey(200)})
	}},
	{"above, with a line between it and the same ground", "box-padding", "above", func(p *made) {
		p.el(0, "div", at{100, 0, 400, 100}, styled{"b": grey(200)})
		flat(p, 0, 20, styled{"n": []float64{1, 0, 0, 0}})
	}},
	{"where no ground is told", "box-padding", "above", func(p *made) {
		p.styles[0].(styled)["b"] = none
		flat(p, 0, 20)
	}},
	{"of a line at its sides, and nearly no ground", "box-padding", "", func(p *made) {
		p.styles[0].(styled)["b"] = none
		flat(p, 0, 0, styled{"b": []float64{0, 0, 0, 0.05}, "n": []float64{0, 1, 0, 1}})
	}},
	{"in a low label", "box-padding", "", func(p *made) {
		p.text(p.el(0, "div", at{100, 100, 400, 30}, styled{"b": grey(200)}), sentence, at{100, 105, 400, 20})
	}},
	{"turned", "box-padding", "", func(p *made) { card(p, 0, 0, 0, 0, styled{"t": true}) }},
	{"a note laid on a corner", "box-padding", "", func(p *made) {
		in := card(p, 20, 20, 20, 20)
		p.text(p.el(in, "span", at{100, 100, 200, 20}, styled{"p": "absolute"}), sentence, at{100, 100, 200, 20})
	}},
	{"in a part that scrolls", "box-padding", "", func(p *made) {
		in := p.el(0, "div", at{100, 100, 400, 200}, styled{"b": grey(200)})
		p.text(p.el(in, "div", at{100, 100, 400, 200}, styled{"x": "auto"}), sentence, at{100, 100, 300, 200})
	}},
	{"where what scrolls begins", "box-padding", "on its left", func(p *made) { card(p, 0, 20, 20, 20, styled{"x": "auto", "y": "auto"}) }},
	{"where what scrolls goes on", "box-padding", "", func(p *made) { card(p, 20, 20, 0, 0, styled{"x": "auto", "y": "auto"}) }},
	{"where what scrolls goes on, read from the right", "box-padding", "", func(p *made) {
		p.more["rtl"] = true
		card(p, 0, 20, 20, 0, styled{"x": "auto", "y": "auto"})
	}},
	{"beside the line of a quote", "box-padding", "on its left", func(p *made) {
		card(p, 3, 0, 0, 0, styled{"b": none, "n": []float64{0, 0, 0, 3}})
	}},
	{"marked in a title", "box-padding", "", func(p *made) {
		in := p.el(p.el(0, "h2", at{100, 100, 600, 60}), "span", at{100, 100, 500, 60}, styled{"b": grey(200), "d": "inline-block"})
		p.text(in, sentence, at{102, 100, 496, 60})
	}},
	{"marked", "box-padding", "", func(p *made) {
		p.text(p.el(0, "mark", at{100, 100, 500, 60}, styled{"b": grey(200), "d": "inline-block"}), sentence, at{102, 100, 496, 60})
	}},
	{"the name of a group of fields", "box-padding", "", func(p *made) {
		in := p.el(0, "fieldset", at{100, 100, 400, 200}, styled{"n": []float64{1, 1, 1, 1}})
		p.text(p.el(in, "legend", at{120, 90, 300, 20}), sentence, at{120, 100, 300, 16})
	}},
	{"beside a cell of the same ground", "box-padding", "", func(p *made) {
		p.el(0, "th", at{0, 100, 100, 200}, styled{"b": grey(200)})
		p.text(p.el(0, "th", at{100, 100, 400, 200}, styled{"b": grey(200)}), sentence, at{100, 150, 300, 16})
	}},
	{"beside a small box of the same ground", "box-padding", "on its left", func(p *made) {
		p.el(0, "div", at{0, 100, 100, 99}, styled{"b": grey(200)})
		card(p, 0, 20, 20, 20)
	}},
	{"white between two lines, on a page that says no ground", "box-padding", "", func(p *made) {
		p.styles[0].(styled)["b"] = none
		flat(p, 0, 0, styled{"b": white, "n": []float64{0, 1, 0, 1}})
	}},
	{"a button", "box-padding", "", func(p *made) {
		p.text(button(p), sentence, at{100, 100, 100, 40})
	}},
	{"a card that is a link", "box-padding", "on its left", func(p *made) { card(p, 0, 20, 20, 20, is{"k": true}) }},

	{"in a card at the side", "text-at-edge", "", func(p *made) {
		p.text(p.el(0, "div", at{0, 0, 600, 200}, styled{"b": grey(200)}), sentence, at{10, 50, 500, 20})
	}},
	{"in a band", "text-at-edge", "begins 0 px from the side of the window", func(p *made) {
		p.text(p.el(0, "div", at{0, 0, 1280, 200}, styled{"b": grey(200)}), sentence, at{0, 50, 500, 20})
	}},
	{"in a row that scrolls", "text-at-edge", "", func(p *made) {
		p.text(p.el(0, "div", at{0, 0, 1280, 200}, styled{"x": "auto"}), sentence, at{0, 50, 500, 20})
	}},
	{"on a slide not shown yet", "text-at-edge", "", func(p *made) {
		row := p.el(p.el(0, "div", at{0, 0, 800, 200}, styled{"x": "hidden", "y": "hidden"}), "div", at{0, 0, 800, 200}, styled{"d": "flex"})
		p.text(p.el(row, "div", at{0, 0, 800, 200}), sentence, at{100, 50, 600, 20})
		p.text(p.el(row, "div", at{800, 0, 800, 200}), sentence, at{860, 50, 415, 20})
	}},
	{"on the slide shown", "text-at-edge", "begins 5 px from the side of the window", func(p *made) {
		p.text(p.el(0, "div", at{0, 0, 800, 200}, styled{"x": "hidden", "y": "hidden"}), sentence, at{5, 50, 600, 20})
	}},
	{"in what stays", "text-at-edge", "", func(p *made) {
		p.text(p.el(0, "div", at{0, 0, 1280, 200}, styled{"p": "fixed"}), sentence, at{0, 50, 500, 20})
	}},
	{"ends at the side", "text-at-edge", "ends 4 px from the side of the window", func(p *made) { p.text(0, sentence, at{676, 50, 600, 20}) }},

	{"all of them in the window", "cards-at-edge", "", func(p *made) {
		in := p.el(0, "div", at{0, 100, 1280, 200}, styled{"x": "auto"})
		p.el(in, "article", at{0, 100, 300, 200}, styled{"b": grey(200)})
		p.el(in, "article", at{320, 100, 300, 200}, styled{"b": grey(200)})
	}},
	{"pictures", "cards-at-edge", "0 px from the side", func(p *made) {
		in := p.el(0, "div", at{0, 100, 1280, 200}, styled{"x": "auto"})
		for i := range 3 {
			p.el(in, "img", at{600 * float64(i), 100, 580, 200})
		}
	}},
	{"with a panel beside another", "cards-at-edge", "", func(p *made) {
		in := p.el(0, "div", at{0, 100, 1280, 600}, styled{"x": "auto"})
		p.el(in, "aside", at{0, 100, 240, 600}, styled{"b": grey(200)})
		p.el(in, "main", at{260, 100, 1100, 600}, styled{"b": grey(220)})
	}},
	{"scrolled to its end", "cards-at-edge", "", func(p *made) {
		in := p.el(0, "div", at{0, 100, 1280, 200}, styled{"x": "auto"})
		for i := range 3 {
			p.el(in, "article", at{700 - 600*float64(i), 100, 580, 200}, styled{"b": grey(200)})
		}
	}},
	{"with an ornament past the side", "cards-at-edge", "", func(p *made) {
		in := p.el(0, "div", at{0, 0, 1280, 700}, styled{"x": "auto"})
		p.el(in, "article", at{0, 100, 580, 200}, styled{"b": grey(200)})
		p.el(in, "article", at{600, 100, 580, 200}, styled{"b": grey(200)})
		p.el(in, "i", at{1200, 100, 200, 200}, styled{"b": grey(100), "p": "absolute"})
	}},
	{"photos as wide as the window", "cards-at-edge", "", func(p *made) {
		in := p.el(0, "div", at{0, 100, 1280, 200}, styled{"x": "scroll"})
		p.el(in, "article", at{0, 100, 1280, 200}, styled{"b": grey(200)})
		p.el(in, "article", at{1280, 100, 1280, 200}, styled{"b": grey(200)})
	}},
	{"cells of a table", "cards-at-edge", "", func(p *made) {
		in := p.el(0, "div", at{0, 100, 1280, 200}, styled{"x": "auto"})
		p.el(in, "td", at{0, 100, 700, 200}, styled{"b": grey(200)})
		p.el(in, "td", at{700, 100, 700, 200}, styled{"b": grey(200)})
	}},
	{"a row that is a box", "cards-at-edge", "0 px from the side", func(p *made) {
		in := p.el(0, "div", at{100, 100, 800, 200}, styled{"x": "auto", "b": grey(230)})
		p.el(in, "article", at{100, 100, 500, 200}, styled{"b": grey(100)})
		p.el(in, "article", at{620, 100, 500, 200}, styled{"b": grey(100)})
	}},
	{"a row inside the page", "cards-at-edge", "", func(p *made) {
		in := p.el(0, "div", at{100, 100, 800, 200}, styled{"x": "auto"})
		p.el(in, "article", at{100, 100, 500, 200}, styled{"b": grey(100)})
		p.el(in, "article", at{620, 100, 500, 200}, styled{"b": grey(100)})
	}},
	{"read from the right", "cards-at-edge", "2 px from the side", func(p *made) {
		p.more["rtl"] = true
		in := p.el(0, "div", at{0, 100, 1280, 200}, styled{"x": "auto"})
		p.el(in, "article", at{678, 100, 600, 200}, styled{"b": grey(200)})
		p.el(in, "article", at{-20, 100, 600, 200}, styled{"b": grey(200)})
	}},

	{"says both", "title-adrift", "has 10 px above and 40 below", func(p *made) { titled(p, 10, 40) }},
	{"one alone", "title-adrift", "", func(p *made) {
		titled(p, 10, 40)
		p.els[5].(is)["t"] = "p"
	}},
	{"that begins a paragraph", "title-adrift", "", func(p *made) { titled(p, 10, 40, styled{"d": "inline"}) }},
	{"with a line above", "title-adrift", "", func(p *made) { titled(p, 10, 40, styled{"n": []float64{1, 0, 0, 0}}) }},
	{"that ends its block", "title-adrift", "", func(p *made) {
		for i := range 2 {
			y := 500 * float64(i)
			in := p.el(0, "div", at{100, y, 600, 160})
			p.text(p.el(in, "p", at{100, y, 600, 100}), sentence+sentence, at{100, y, 600, 100})
			p.text(p.el(in, "h4", at{100, y + 110, 600, 20}), "Maria Reeds", at{100, y + 110, 100, 20})
			p.text(p.el(0, "p", at{100, y + 200, 600, 100}), sentence, at{100, y + 200, 600, 100})
		}
	}},
	{"with what plays right under", "title-adrift", "", func(p *made) {
		titled(p, 20, 120)
		between(func(y float64) { p.el(0, "video", at{100, y + 72, 600, 60}) })
	}},
	{"with a thin rule over", "title-adrift", "", func(p *made) {
		titled(p, 20, 60)
		between(func(y float64) { p.el(0, "hr", at{100, y + 10, 600, 1}) })
	}},
	{"over a block with room of its own", "title-adrift", "", func(p *made) {
		for i := range 2 {
			y := 500 * float64(i)
			p.text(p.el(0, "p", at{100, y, 600, 100}), sentence+sentence, at{100, y, 600, 100})
			p.text(p.el(0, "h2", at{100, y + 132, 600, 40}), "A title", at{100, y + 132, 300, 40})
			in := p.el(0, "div", at{100, y + 184, 600, 164})
			p.text(p.el(in, "p", at{132, y + 216, 500, 100}), sentence, at{132, y + 216, 500, 100})
		}
	}},
	{"after a quote", "title-adrift", "", func(p *made) {
		titled(p, 10, 40)
		p.els[1].(is)["t"], p.els[4].(is)["t"] = "blockquote", "blockquote"
	}},
	{"after a list of a few words", "title-adrift", "has 10 px above", func(p *made) {
		titled(p, 100, 40)
		between(func(y float64) {
			for i := range 3 {
				b := at{100, y + 6 + 28*float64(i), 300, 28}
				p.text(p.el(0, "li", b), "One item", b)
			}
		})
	}},
	{"after words marked in a line", "title-adrift", "has 10 px above", func(p *made) {
		titled(p, 10, 40)
		between(func(y float64) { p.el(0, "code", at{300, y - 20, 60, 20}, styled{"b": grey(200), "d": "inline"}) })
	}},
	{"that begins a box", "title-adrift", "", func(p *made) {
		for i := range 2 {
			y := 500 * float64(i)
			p.text(p.el(0, "p", at{100, y, 600, 100}), sentence+sentence, at{100, y, 600, 100})
			in := p.el(0, "div", at{100, y + 105, 600, 300}, styled{"b": grey(200)})
			p.text(p.el(in, "h2", at{120, y + 120, 500, 40}), "A title", at{120, y + 120, 300, 40})
			p.text(p.el(in, "p", at{120, y + 220, 500, 100}), sentence, at{120, y + 220, 500, 100})
		}
	}},
	{"over a box one sees by its shade", "title-adrift", "", func(p *made) {
		titled(p, 20, 120)
		between(func(y float64) { p.el(0, "div", at{100, y + 72, 600, 60}, styled{"i": true, "z": true}) })
	}},
	{"with a line of its own under", "title-adrift", "", func(p *made) {
		titled(p, 10, 40, styled{"n": []float64{0, 0, 1, 0}})
	}},
	{"with a number larger than it", "title-adrift", "", func(p *made) {
		titled(p, 200, 60)
		labelled(p, 10, 80)
	}},
	{"under a picture", "title-adrift", "", func(p *made) {
		titled(p, 20, 40)
		between(func(y float64) {
			e := p.el(0, "img", at{100, y, 300, 15})
			p.pictures = append(p.pictures, is{"e": e, "w": 300, "h": 15, "bw": 300, "bh": 15})
		})
	}},
	{"under a picture put behind", "title-adrift", "has 20 px", func(p *made) {
		titled(p, 20, 40)
		between(func(y float64) {
			e := p.el(0, "div", at{100, y, 300, 15})
			p.pictures = append(p.pictures, is{"e": e, "w": 300, "h": 15, "bw": 300, "bh": 15, "g": "cover"})
		})
	}},
	{"with a picture laid over", "title-adrift", "has 20 px", func(p *made) {
		titled(p, 20, 40)
		between(func(y float64) {
			e := p.el(0, "img", at{100, y, 300, 15}, styled{"p": "absolute"})
			p.pictures = append(p.pictures, is{"e": e, "w": 300, "h": 15, "bw": 300, "bh": 15})
		})
	}},
	{"with words that move over", "title-adrift", "has 100 px", func(p *made) {
		titled(p, 100, 150)
		between(func(y float64) {
			b := at{100, y + 10, 300, 20}
			p.text(p.el(0, "p", b, is{"a": true}), sentence, b)
		})
	}},
	{"with words only heard", "title-adrift", "has 100 px", func(p *made) {
		titled(p, 100, 150)
		between(func(y float64) {
			b := at{100, y + 10, 300, 20}
			p.text(p.el(0, "p", b, styled{"k": true}), sentence, b)
		})
	}},
	{"under the line of what ends", "title-adrift", "", func(p *made) {
		titled(p, 20, 40)
		between(func(y float64) { p.el(0, "div", at{100, y - 90, 600, 95}, styled{"n": []float64{0, 0, 1, 0}}) })
	}},
	{"with a line one does not see", "title-adrift", "has 20 px", func(p *made) {
		titled(p, 20, 40)
		between(func(y float64) { p.el(0, "hr", at{100, y + 5, 600, 2}, styled{"n": []float64{1, 0, 1, 0}, "k": true}) })
	}},
	{"with a line of another column", "title-adrift", "has 20 px", func(p *made) {
		titled(p, 20, 40)
		between(func(y float64) { p.el(0, "div", at{800, y + 5, 300, 10}, styled{"n": []float64{1, 0, 1, 0}}) })
	}},
	{"with a line far over", "title-adrift", "has 20 px", func(p *made) {
		titled(p, 20, 40)
		between(func(y float64) { p.el(0, "div", at{100, y - 90, 600, 10}, styled{"n": []float64{1, 0, 1, 0}}) })
	}},
	{"with a line right under", "title-adrift", "", func(p *made) {
		titled(p, 20, 40)
		between(func(y float64) { p.el(0, "div", at{100, y + 68, 600, 4}, styled{"n": []float64{1, 0, 1, 0}}) })
	}},
	{"with a label", "title-adrift", "", func(p *made) {
		titled(p, 80, 40)
		for i := range 2 {
			b := at{100, 1000*float64(i) + 150, 80, 20}
			p.text(p.el(0, "p", b), "Service", b)
		}
	}},
	{"with a label, and near what is before", "title-adrift", "above", func(p *made) {
		titled(p, 34, 60)
		for i := range 2 {
			b := at{100, 1000*float64(i) + 106, 80, 20}
			p.text(p.el(0, "p", b), "Service", b)
		}
	}},
	{"under a title", "title-adrift", "", func(p *made) {
		titled(p, 10, 40)
		p.els[1].(is)["t"], p.els[4].(is)["t"] = "h1", "h2"
	}},
	{"beside another column", "title-adrift", "", func(p *made) {
		titled(p, 60, 40)
		for i := range 2 {
			b := at{800, 1000*float64(i) + 100, 300, 55}
			p.text(p.el(0, "p", b), sentence, b)
		}
	}},
}

// Titles, boxes and rows as many as are looked at: each is set against all.
func TestSpacesTakeNoTime(t *testing.T) {
	p := newPage()
	for i := range 1500 {
		b := at{0, 60 * float64(i), 600, 40}
		in := p.el(0, "section", b, styled{"b": grey(200), "x": "auto"})
		p.text(p.el(in, "h2", b, styled{"n": []float64{1, 0, 1, 0}}), sentence, b)
		p.el(in, "article", at{0, 60 * float64(i), 1300, 40}, styled{"b": grey(100)})
	}
	data := p.data(t)
	takesNoTime(t, "titles in boxes", func() {
		if r, err := Check(data, Options{}); err != nil || said(r, "box-padding") == nil {
			t.Error(r, err)
		}
	})
}
