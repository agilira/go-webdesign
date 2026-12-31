// shape_test.go: the rules on how a page is put together, no browser
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"fmt"
	"strings"
	"testing"
)

var lined = styled{"n": []float64{1, 1, 1, 1}}

// titles are titles one under the other, each in an element.
func titles(p *made, in int, tags ...string) {
	for _, tag := range tags {
		b := at{100, 60 * float64(len(p.els)), 600, 40}
		p.text(p.el(in, tag, b), "Titles "+tag, b)
	}
}

// nested is a card in a card, each with two texts, so far from its sides.
func nested(p *made, far float64, out string, how ...any) (inner int) {
	o := p.el(0, out, at{100, 100, 600, 400}, append([]any{lined}, how...)...)
	p.text(p.el(o, "p", at{120, 110, 300, 20}), sentence, at{120, 110, 300, 20})
	b := at{100 + far, 200, 400, 200}
	inner = p.el(o, "div", b, lined)
	for i := range 2 {
		in := at{b[0] + 20, 220 + 40*float64(i), 300, 20}
		p.text(p.el(inner, "p", in), sentence, in)
	}
	return inner
}

// repeated is a card with a word so many times, drawn in so many ways.
func repeated(p *made, times, ways int, words string) {
	in := p.el(0, "div", at{100, 100, 400, 600}, styled{"b": grey(220)})
	for i := range times {
		b := at{120, 120 + 40*float64(i), 200, 20}
		p.text(p.el(in, []string{"p", "em", "strong", "h3"}[i%ways], b, is{"s": 2 + i%ways}), words, b)
	}
}

// field is a field and a button beside it, so tall and so far.
func field(p *made, tall, far float64, how ...any) {
	p.el(0, "input", at{100, 100, 300, 44}, append([]any{lined, is{"f": true, "k": true}}, how...)...)
	p.el(0, "button", at{400 + far, 100, 120, tall}, styled{"b": black}, is{"k": true, "w": "Subscribe"})
}

// bar is a bar that stays, so far from the top.
func bar(p *made, top float64, how ...any) int {
	return p.el(0, "div", at{0, top, 1280, 60}, append([]any{styled{"b": grey(200), "p": "fixed"}}, how...)...)
}

// lonely is a grey box with nothing in it.
func lonely(p *made, w, h float64, how ...any) int {
	return p.el(0, "div", at{100, 100, w, h}, append([]any{styled{"b": grey(200)}}, how...)...)
}

// far is two texts, one so far under the other.
func far(p *made, by float64) {
	p.text(p.el(0, "p", at{100, 0, 600, 20}), sentence, at{100, 0, 600, 20})
	p.text(p.el(0, "p", at{100, 20 + by, 600, 20}), sentence, at{100, 20 + by, 600, 20})
}

var shapes = []edge{
	{"from h2 to a lower one", "title-skipped", []float64{4, 5, 6}, []float64{1, 2, 3}, func(p *made, v float64) { titles(p, 0, "h1", "h2", fmt.Sprintf("h%.0f", v)) }},
	{"how far in it is", "cards-nested", []float64{3, 30}, []float64{0, 2}, func(p *made, v float64) { nested(p, v, "div") }},
	{"how many times", "text-repeated", []float64{3, 4}, []float64{1, 2}, func(p *made, v float64) { repeated(p, int(v), 4, "On hold") }},
	{"how many ways", "text-repeated", []float64{3, 4}, []float64{1, 2}, func(p *made, v float64) { repeated(p, 8, int(v), "On hold") }},
	{"how long the word is", "text-repeated", []float64{4, 48}, []float64{3, 49}, func(p *made, v float64) { repeated(p, 3, 3, strings.Repeat("a", int(v))) }},
	{"lines of a button", "button-wraps", []float64{2, 3}, []float64{0, 1}, func(p *made, v float64) {
		p.text(button(p), "Book a slot", at{110, 100, 80, 40}, is{"r": v})
	}},
	{"how long its words are", "button-wraps", []float64{30}, []float64{31}, func(p *made, v float64) {
		p.text(button(p), "Book a slot", at{110, 100, 80, 40}, is{"r": 2, "n": v})
	}},
	{"how much taller a button is", "field-uneven", []float64{48, 40, 33}, []float64{47, 44, 41, 32}, func(p *made, v float64) { field(p, v, 8) }},
	{"how far a button is", "field-uneven", []float64{-1, 0, 24}, []float64{-2, 25}, func(p *made, v float64) { field(p, 56, v) }},
	{"how long a word of a menu is", "button-wraps", []float64{20}, []float64{21}, func(p *made, v float64) {
		in := p.el(p.el(0, "nav", at{0, 0, 1280, 60}), "a", at{100, 0, 60, 40}, is{"k": true})
		p.text(in, "About us", at{100, 0, 60, 40}, is{"r": 2, "n": v})
	}},
	{"how tall a bar is", "bars-overlap", []float64{24, 200}, []float64{23, 5, 201, 700}, func(p *made, v float64) {
		bar(p, 0)
		p.el(0, "div", at{0, 0, 1280, v}, styled{"b": grey(200), "p": "fixed"})
	}},
	{"how much bars overlap", "bars-overlap", []float64{0, 47}, []float64{48, 60, 200}, func(p *made, v float64) {
		bar(p, 0)
		bar(p, v)
	}},
	{"how wide a grey box is", "box-empty", []float64{160, 600}, []float64{159}, func(p *made, v float64) { lonely(p, v, 200) }},
	{"how tall a grey box is", "box-empty", []float64{120, 600}, []float64{119}, func(p *made, v float64) { lonely(p, 300, v) }},
	{"how far a line of what is to come is", "box-empty", []float64{40, 300}, []float64{-10, 0, 39}, func(p *made, v float64) {
		lonely(p, 300, 200)
		p.el(0, "div", at{100, 300 + v, 200, 16}, styled{"b": grey(200)})
	}},
	{"how wide a chart is", "cards-nested", []float64{199}, []float64{200, 390}, func(p *made, v float64) {
		p.el(nested(p, 30, "div"), "svg", at{140, 330, v, 60})
	}},
	{"how pale a box is", "box-empty", []float64{246}, []float64{247, 255}, func(p *made, v float64) { lonely(p, 300, 200, styled{"b": grey(v)}) }},
	{"how much wider than tall a button is", "button-wraps", []float64{48}, []float64{47}, func(p *made, v float64) {
		e := p.el(0, "button", at{100, 100, v, 40}, styled{"b": black, "c": white}, is{"k": true})
		p.text(e, "Reserve", at{110, 100, 40, 40}, is{"r": 2})
	}},
	{"how grey a box is", "box-empty", []float64{216, 200}, []float64{217, 255}, func(p *made, v float64) {
		lonely(p, 300, 200, styled{"b": []float64{200, 200, v, 1}})
	}},
	{"a dark box", "box-empty", []float64{101}, []float64{100, 0}, func(p *made, v float64) { lonely(p, 300, 200, styled{"b": grey(v)}) }},
	{"how tall a gap is", "page-gap", []float64{1080, 2000}, []float64{1079, 40}, func(p *made, v float64) { far(p, v) }},
}

var shapeCases = []oneCase{
	{"says both, and what to do", "title-skipped", `"Titles h4" is an h4 right after an h2. Fix: make it an h3`, func(p *made) { titles(p, 0, "h1", "h2", "h4") }},
	{"the first of all", "title-skipped", "", func(p *made) { titles(p, 0, "h3", "h4") }},
	{"back up", "title-skipped", "", func(p *made) { titles(p, 0, "h1", "h2", "h3", "h2") }},
	{"the columns of a footer", "title-skipped", "", func(p *made) {
		titles(p, 0, "h1", "h2")
		titles(p, p.el(0, "footer", at{0, 300, 1280, 300}), "h4", "h4")
	}},
	{"the columns of a footer, after its call", "title-skipped", "", func(p *made) {
		titles(p, 0, "h1", "h2")
		titles(p, p.el(0, "footer", at{0, 300, 1280, 300}), "h2", "h4")
	}},
	{"further in a footer", "title-skipped", "is an h6", func(p *made) {
		titles(p, 0, "h1", "h2")
		titles(p, p.el(0, "footer", at{0, 300, 1280, 300}), "h3", "h4", "h6")
	}},
	{"after a footer", "title-skipped", "is an h5", func(p *made) {
		titles(p, p.el(0, "footer", at{0, 300, 1280, 300}), "h2")
		titles(p, 0, "h5")
	}},
	{"after one that is a picture", "title-skipped", "", func(p *made) {
		titles(p, 0, "h2")
		p.el(0, "h3", at{0, 0, 100, 20})
		titles(p, 0, "h4")
	}},
	{"with no words", "title-skipped", "", func(p *made) {
		titles(p, 0, "h2")
		p.el(0, "h4", at{0, 0, 100, 20})
	}},
	{"after one that does not show", "title-skipped", "is an h4 right after an h2", func(p *made) {
		titles(p, 0, "h2")
		p.el(0, "h3", at{0, 0, 100, 20}, styled{"s": true})
		titles(p, 0, "h4")
	}},
	{"in what stays over the page", "title-skipped", "", func(p *made) {
		titles(p, 0, "h1")
		titles(p, p.el(0, "div", at{0, 300, 600, 300}, styled{"p": "fixed"}), "h3")
	}},
	{"in a dialog", "title-skipped", "", func(p *made) {
		titles(p, 0, "h1")
		titles(p, p.el(0, "dialog", at{0, 300, 600, 300}), "h3")
	}},
	{"of a page not all looked at", "title-skipped", "", func(p *made) {
		p.more["left"] = 1
		titles(p, 0, "h1", "h4")
	}},

	{"on a ground alone", "cards-nested", "", func(p *made) { nested(p, 30, "div", styled{"b": grey(220), "n": []float64{0, 0, 0, 0}}) }},
	{"one of many alike", "cards-nested", "", func(p *made) {
		in := nested(p, 30, "div")
		p.el(1, "div", at{130, 420, 400, 70}, is{"s": in})
	}},
	{"around rows", "cards-nested", "", func(p *made) {
		in := p.el(p.el(0, "div", at{100, 100, 600, 400}, lined), "div", at{130, 200, 400, 200}, lined)
		p.text(1, sentence, at{120, 110, 300, 20})
		for i := range 3 {
			b := at{130, 200 + 60*float64(i), 400, 60}
			p.text(p.el(in, "div", b), sentence, b)
		}
	}},
	{"the one taken of many", "cards-nested", "", func(p *made) {
		nested(p, 30, "div")
		p.el(1, "div", at{130, 420, 400, 70}, lined, styled{"n": []float64{2, 2, 2, 2}})
	}},
	{"around a table", "cards-nested", "", func(p *made) {
		in := nested(p, 30, "div")
		for _, e := range p.els[in+1:] {
			e.(is)["t"] = "table"
		}
	}},
	{"a list with an outline", "cards-nested", "", func(p *made) { p.els[nested(p, 30, "div")].(is)["t"] = "ul" }},
	{"a place to drop a file in", "cards-nested", "", func(p *made) { p.styles[nested(p, 30, "div")].(styled)["dash"] = true }},
	{"one not there to be seen", "cards-nested", "", func(p *made) { p.styles[nested(p, 30, "div")].(styled)["s"] = true }},
	{"on a phone, all but as wide as it", "cards-nested", "is a card in a card", func(p *made) {
		p.more["w"] = 390
		in := nested(p, 30, "div")
		p.els[1].(is)["b"], p.els[in].(is)["b"] = at{16, 100, 358, 400}, at{30, 200, 330, 200}
	}},
	{"in a part as wide as the page", "cards-nested", "", func(p *made) {
		nested(p, 30, "div")
		p.els[1].(is)["b"] = at{0, 100, 1280, 400}
	}},
	{"in a table", "cards-nested", "", func(p *made) { nested(p, 30, "td") }},
	{"with no line around", "cards-nested", "", func(p *made) {
		p.styles[nested(p, 30, "div")].(styled)["n"] = []float64{1, 1, 0, 1}
	}},
	{"with one text", "cards-nested", "", func(p *made) {
		nested(p, 30, "div")
		p.texts = p.texts[:2]
	}},
	{"in a card with nothing else", "cards-nested", "", func(p *made) {
		nested(p, 30, "div")
		p.texts = p.texts[1:]
	}},
	{"laid over", "cards-nested", "", func(p *made) { p.styles[nested(p, 30, "div")].(styled)["p"] = "absolute" }},

	{"on the page itself", "text-repeated", "", func(p *made) {
		repeated(p, 3, 3, "On hold")
		p.styles[1].(styled)["b"] = none
	}},
	{"told once", "text-repeated", "is said three times in one card. Fix", func(p *made) { repeated(p, 4, 4, "On hold") }},
	{"a sum", "text-repeated", "", func(p *made) { repeated(p, 3, 3, "49,00 €") }},
	{"a date", "text-repeated", "", func(p *made) { repeated(p, 3, 3, "12 August") }},
	{"in a table", "text-repeated", "", func(p *made) {
		repeated(p, 3, 3, "On hold")
		p.els[2].(is)["t"] = "table"
	}},
	{"where it is clicked", "text-repeated", "", func(p *made) {
		repeated(p, 3, 3, "On hold")
		p.els[2].(is)["k"] = true
	}},

	{"written on two lines", "button-wraps", "", func(p *made) {
		p.text(button(p, is{"n": true}), "Book a slot", at{110, 100, 80, 40}, is{"r": 2})
	}},
	{"a word of a menu down the side", "button-wraps", "", func(p *made) {
		in := p.el(p.el(0, "nav", at{0, 0, 130, 600}), "a", at{0, 0, 120, 40}, is{"k": true})
		p.text(in, "Network configuring", at{0, 0, 100, 40}, is{"r": 2})
	}},
	{"a word of a menu on a phone", "button-wraps", "", func(p *made) {
		p.more["w"] = 390
		in := p.el(p.el(0, "nav", at{0, 0, 390, 60}), "a", at{0, 0, 80, 40}, is{"k": true})
		p.text(in, "About us", at{0, 0, 60, 40}, is{"r": 2})
	}},
	{"words of a menu one after the other in a line", "button-wraps", "", func(p *made) {
		in := p.el(p.el(0, "nav", at{0, 0, 1280, 60}), "a", at{0, 0, 80, 40}, is{"k": true}, styled{"d": "inline"})
		p.text(in, "About us", at{0, 0, 60, 40}, is{"r": 2})
	}},
	{"a word of a menu", "button-wraps", "goes on 2 lines", func(p *made) {
		in := p.el(p.el(0, "nav", at{0, 0, 1280, 60}), "a", at{100, 0, 60, 40}, is{"k": true, "w": "About us"})
		p.text(in, "About us", at{100, 0, 60, 40}, is{"r": 2})
	}},
	{"a word of a menu at the foot", "button-wraps", "", func(p *made) {
		in := p.el(p.el(p.el(0, "footer", at{0, 0, 1280, 60}), "nav", at{0, 0, 1280, 60}), "a", at{100, 0, 60, 40}, is{"k": true, "w": "About us"})
		p.text(in, "About us", at{100, 0, 60, 40}, is{"r": 2})
	}},
	{"a link that is no button", "button-wraps", "", func(p *made) {
		p.text(p.el(0, "a", at{100, 0, 60, 40}, is{"k": true, "w": "About us"}), "About us", at{100, 0, 60, 40}, is{"r": 2})
	}},
	{"a card that is a link", "button-wraps", "", func(p *made) {
		p.text(p.el(0, "a", at{100, 0, 200, 300}, styled{"b": black, "c": white}, is{"k": true}), "About us", at{100, 0, 60, 40}, is{"r": 2})
	}},

	{"a button that is an input", "field-uneven", "is 56 px tall", func(p *made) {
		field(p, 56, 8)
		p.els[2].(is)["t"] = "input"
	}},
	{"a small button with a sign", "field-uneven", "", func(p *made) {
		field(p, 28, 8)
		p.els[2].(is)["b"] = at{408, 100, 28, 28}
	}},
	{"a button not there to be seen", "field-uneven", "", func(p *made) {
		field(p, 56, 8)
		p.styles[2].(styled)["s"] = true
	}},
	{"a button with no words", "field-uneven", "", func(p *made) {
		field(p, 56, 8)
		p.els[2].(is)["w"] = "+"
	}},
	{"one of many buttons", "field-uneven", "", func(p *made) {
		field(p, 34, 8)
		p.el(0, "button", at{536, 100, 120, 34}, styled{"b": black}, is{"k": true, "w": "Opened"})
	}},
	{"a box one writes much in", "field-uneven", "", func(p *made) {
		field(p, 80, 8)
		p.els[1].(is)["t"] = "textarea"
	}},
	{"a field with no box", "field-uneven", "", func(p *made) { field(p, 30, 8, styled{"n": []float64{0, 0, 1, 0}}) }},
	{"under a field", "field-uneven", "", func(p *made) {
		field(p, 60, 8)
		p.els[2].(is)["b"] = at{100, 160, 120, 60}
	}},
	{"says both", "field-uneven", "is 56 px tall, the field beside it 44", func(p *made) { field(p, 56, 8) }},

	{"one in the other", "bars-overlap", "", func(p *made) {
		p.el(bar(p, 0), "div", at{0, 0, 1280, 60}, styled{"b": grey(100), "p": "fixed"})
	}},
	{"at the foot", "bars-overlap", "", func(p *made) {
		bar(p, 660)
		bar(p, 660)
	}},
	{"one that moves with the page", "bars-overlap", "", func(p *made) {
		bar(p, 0)
		bar(p, 0, styled{"p": "absolute"})
	}},
	{"on a phone", "bars-overlap", "", func(p *made) {
		p.more["w"] = 390
		bar(p, 0)
		bar(p, 0)
	}},
	{"one that does not show", "bars-overlap", "", func(p *made) {
		bar(p, 0)
		bar(p, 0, styled{"s": true})
	}},
	{"one that is not there yet", "bars-overlap", "", func(p *made) {
		bar(p, 0)
		bar(p, 0, styled{"o": 0})
	}},

	{"says how large", "box-empty", "is a grey box of 300 x 200 px", func(p *made) { lonely(p, 300, 200) }},
	{"with a text over it", "box-empty", "", func(p *made) {
		in := lonely(p, 300, 200)
		b := at{110, 110, 100, 20}
		p.text(p.el(0, "p", b), "Hello", b, is{"u": [][]int{{2, in, 0}}})
	}},
	{"a tag of the page's own", "box-empty", "", func(p *made) {
		lonely(p, 300, 200)
		p.els[1].(is)["t"] = "x-map"
	}},
	{"with lines of what is to come", "box-empty", "", func(p *made) {
		lonely(p, 300, 200)
		p.el(0, "div", at{100, 320, 200, 16}, styled{"b": grey(200)})
	}},
	{"with a line under", "box-empty", "is a grey box", func(p *made) {
		lonely(p, 300, 200)
		p.el(0, "div", at{100, 320, 200, 1}, styled{"b": grey(200)})
	}},
	{"a colour to choose from", "box-empty", "", func(p *made) {
		lonely(p, 300, 200)
		p.el(0, "div", at{500, 100, 300, 200}, styled{"b": []float64{200, 30, 30, 1}})
	}},
	{"beside a card with words, as large", "box-empty", "is a grey box", func(p *made) {
		lonely(p, 300, 200)
		p.text(p.el(0, "div", at{500, 100, 300, 200}, styled{"b": []float64{200, 30, 30, 1}}), sentence, at{510, 110, 200, 20})
	}},
	{"with a line far from it", "box-empty", "is a grey box", func(p *made) {
		p.el(p.el(p.el(0, "div", at{100, 100, 300, 200}), "div", at{100, 100, 300, 200}), "div", at{100, 100, 300, 200}, styled{"b": grey(200)})
		p.el(0, "div", at{100, 320, 200, 16}, styled{"b": grey(200)})
	}},
	{"to be written in", "box-empty", "", func(p *made) { lonely(p, 300, 200, is{"f": true}) }},
	{"with a picture over it", "box-empty", "", func(p *made) {
		lonely(p, 300, 200)
		p.el(0, "img", at{120, 120, 200, 100})
	}},
	{"with an ornament", "box-empty", "", func(p *made) { lonely(p, 300, 200, is{"g": []is{{"b": at{100, 100, 20, 20}, "q": -1}}}) }},
	{"with a shade", "box-empty", "", func(p *made) { lonely(p, 300, 200, styled{"i": true}) }},
	{"with something in it", "box-empty", "", func(p *made) { p.el(lonely(p, 300, 200), "i", at{100, 100, 20, 20}) }},
	{"a drawing", "box-empty", "", func(p *made) {
		lonely(p, 300, 200)
		p.els[1].(is)["t"] = "canvas"
	}},
	{"of the ground of the page", "box-empty", "", func(p *made) { lonely(p, 300, 200, styled{"b": white}) }},
	{"laid over the page", "box-empty", "", func(p *made) { lonely(p, 300, 200, styled{"p": "absolute"}) }},

	{"says how much", "page-gap", "comes after 1200 px of the page", func(p *made) { far(p, 1200) }},
	{"at the foot", "page-gap", "is followed by 1980 px of the page", func(p *made) {
		p.els[0].(is)["b"] = at{0, 0, 1280, 2000}
		p.text(p.el(0, "p", at{100, 0, 600, 20}), sentence, at{100, 0, 600, 20})
	}},
	{"in what holds the texts", "page-gap", "comes after 1200 px", func(p *made) {
		in := p.el(0, "main", at{0, 0, 1280, 1300})
		p.text(p.el(in, "p", at{100, 0, 600, 20}), sentence, at{100, 0, 600, 20})
		p.text(p.el(in, "p", at{100, 1220, 600, 20}), sentence, at{100, 1220, 600, 20})
	}},
	{"along which something stays", "page-gap", "", func(p *made) {
		far(p, 2000)
		p.el(p.el(0, "section", at{0, 30, 1280, 1980}), "div", at{0, 30, 1280, 360}, styled{"p": "sticky"})
	}},
	{"along which a title stays", "page-gap", "", func(p *made) {
		far(p, 2000)
		p.el(p.el(p.el(0, "section", at{0, 30, 1280, 1980}), "div", at{0, 30, 1280, 90}, styled{"p": "sticky"}), "h2", at{0, 30, 300, 40})
	}},

	{"under a bar that sticks", "page-gap", "comes after", func(p *made) {
		far(p, 1200)
		p.el(p.el(0, "div", at{0, 0, 1280, 1300}), "header", at{0, 0, 1280, 60}, styled{"p": "sticky"})
	}},
	{"in a sheet with a ground, that moves", "page-gap", "comes after 1200 px", func(p *made) {
		in := p.el(0, "main", at{90, 0, 1000, 1300}, styled{"b": black, "t": true})
		p.text(p.el(in, "p", at{100, 0, 600, 20}), sentence, at{100, 0, 600, 20})
		p.text(p.el(in, "p", at{100, 1220, 600, 20}), sentence, at{100, 1220, 600, 20})
	}},
	{"on a scene that stays", "page-gap", "", func(p *made) {
		far(p, 1200)
		p.el(0, "canvas", at{0, 0, 1280, 720}, styled{"p": "fixed"})
	}},
	{"a tag of the page's own around all", "page-gap", "comes after 1200 px", func(p *made) {
		in := p.el(0, "app-root", at{0, 0, 1280, 1300})
		p.text(p.el(in, "p", at{100, 0, 600, 20}), sentence, at{100, 0, 600, 20})
		p.text(p.el(in, "p", at{100, 1220, 600, 20}), sentence, at{100, 1220, 600, 20})
	}},
	{"a band of a colour", "page-gap", "comes after 1200 px", func(p *made) {
		far(p, 1200)
		p.el(0, "section", at{0, 20, 1280, 1200}, styled{"b": black})
	}},
	{"with a card in it", "page-gap", "", func(p *made) {
		far(p, 1200)
		p.el(0, "div", at{100, 400, 300, 200}, styled{"b": grey(200)})
	}},
	{"with what is laid in it", "page-gap", "", func(p *made) {
		far(p, 1200)
		p.el(0, "div", at{100, 400, 300, 200}, styled{"p": "sticky"})
	}},
	{"with what moves in it", "page-gap", "", func(p *made) {
		far(p, 1200)
		p.el(0, "div", at{100, 400, 300, 200}, is{"a": true})
	}},
	{"with a drawing in it", "page-gap", "", func(p *made) {
		far(p, 1200)
		p.el(0, "svg", at{100, 400, 300, 200})
	}},
	{"with a photo behind, as wide as the page", "page-gap", "", func(p *made) {
		far(p, 1200)
		p.el(0, "div", at{0, 400, 1280, 200}, styled{"i": true})
	}},
	{"with an ornament in it", "page-gap", "", func(p *made) {
		far(p, 1200)
		p.els[1].(is)["g"] = []is{{"b": at{100, 400, 20, 20}, "q": -1}}
	}},
	{"in a column beside a long one", "page-gap", "", func(p *made) {
		far(p, 1200)
		p.text(p.el(0, "p", at{800, 0, 300, 1200}), sentence, at{800, 0, 300, 1200})
	}},
	{"of a page not all looked at", "page-gap", "", func(p *made) {
		p.more["left"] = 1
		far(p, 1200)
	}},
}

// As many as are looked at: each is set against all.
func TestShapesTakeNoTime(t *testing.T) {
	p := newPage()
	for i := range 700 {
		y := 70 * float64(i)
		p.el(0, "input", at{100, y, 300, 44}, lined, is{"f": true, "k": true})
		p.el(0, "button", at{900, y, 120, 60}, styled{"b": black}, is{"k": true})
		bar(p, 0)
	}
	data := p.data(t)
	takesNoTime(t, "fields and bars", func() {
		if _, err := Check(data, Options{}); err != nil {
			t.Error(err)
		}
	})
	p, in := newPage(), 0
	for range 3500 {
		in = p.el(in, "div", at{0, 0, 600, 400}, lined)
	}
	for range 1500 {
		p.text(in, "On hold", at{100, 100, 60, 20}, is{"u": [][]int{{in}}})
	}
	data = p.data(t)
	takesNoTime(t, "boxes in boxes", func() {
		if _, err := Check(data, Options{}); err != nil {
			t.Error(err)
		}
	})
}
