// type_test.go: how the letters of a text are set, limit by limit
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import "testing"

// headline is a title so tall, of so many letters.
func headline(p *made, tall, letters float64, how ...any) {
	e := p.el(0, "h1", at{100, 0, 900, tall}, append([]any{styled{"f": 96, "l": 100}}, how...)...)
	p.text(e, "Everything your whole team needs", at{100, 0, 900, tall}, is{"n": letters, "r": 4})
}

// ladder is a page with an h1, an h2 and a text of these sizes.
func ladder(p *made, h1, h2, text float64, how ...any) {
	for i, x := range []struct {
		tag  string
		font float64
	}{{"h1", h1}, {"h2", h2}, {"p", text}} {
		b := at{100, 100 + 40*float64(i), 600, 20}
		look := []any{styled{"f": x.font}}
		if x.tag != "p" {
			look = append(look, how...)
		}
		p.text(p.el(0, x.tag, b, look...), sentence, b)
	}
}

var types = []edge{
	{"how far letters are", "letters-apart", []float64{0.9, 3}, []float64{0.8, 0, -1}, func(p *made, v float64) { prose(p, styled{"ls": v}, is{"n": 200}) }},
	{"how many far letters there are", "letters-apart", []float64{81, 200}, []float64{80, 5}, func(p *made, v float64) { prose(p, styled{"ls": 2}, is{"n": v, "r": 0}) }},
	{"on how many lines far letters are", "letters-apart", []float64{3, 5}, []float64{0, 2}, func(p *made, v float64) { prose(p, styled{"ls": 2}, is{"n": 41, "r": v}) }},
	{"how many far letters there are on some lines", "letters-apart", []float64{41}, []float64{40}, func(p *made, v float64) { prose(p, styled{"ls": 2}, is{"n": v, "r": 3}) }},
	{"how far joined letters are", "letters-apart", []float64{0.1, 2}, []float64{0, -0.1}, func(p *made, v float64) { prose(p, styled{"ls": v}, is{"n": 5, "c": 1}) }},
	{"how near letters are", "letters-close", []float64{-1.2, -3}, []float64{-1.1, 0, 2}, func(p *made, v float64) { prose(p, styled{"ls": v}, is{}) }},
	{"how near large letters are", "letters-close", []float64{-3.7, -9}, []float64{-3.5, 0}, func(p *made, v float64) { prose(p, styled{"ls": v, "f": 40}, is{}) }},
	{"how many near letters there are", "letters-close", []float64{21, 200}, []float64{20, 5}, func(p *made, v float64) { prose(p, styled{"ls": -2}, is{"n": v}) }},
	{"how many lines end as written", "text-justified", []float64{1, 3}, []float64{0, 4, 9}, func(p *made, v float64) { prose(p, styled{}, is{"j": v, "m": 30, "r": 5}) }},
	{"letters of a justified line", "text-justified", []float64{45, 20}, []float64{46, 80}, func(p *made, v float64) { prose(p, styled{}, is{"j": 1, "m": v}) }},
	{"how many justified lines there are", "text-justified", []float64{3, 9}, []float64{2, 1}, func(p *made, v float64) { prose(p, styled{}, is{"j": 1, "m": 30, "r": v}) }},
	{"how tall a title is", "title-too-large", []float64{361, 700}, []float64{360, 200}, func(p *made, v float64) { headline(p, v, 70) }},
	{"letters of a large title", "title-too-large", []float64{40, 90}, []float64{39, 10}, func(p *made, v float64) { headline(p, 500, v) }},
	{"how large a large title is", "title-too-large", []float64{40, 96}, []float64{39}, func(p *made, v float64) { headline(p, 500, 70, styled{"f": v}) }},
	{"how large an h1 is", "sizes-flat", []float64{18, 19.9}, []float64{19.96, 20, 40, 14}, func(p *made, v float64) { ladder(p, v, 17, 16) }},
	{"how large an h2 is", "sizes-flat", []float64{17, 19.9}, []float64{20, 30}, func(p *made, v float64) { ladder(p, 19, v, 16) }},
	{"how bold titles are", "sizes-flat", []float64{400, 549}, []float64{550, 700}, func(p *made, v float64) { ladder(p, 18, 17, 16, styled{"w": v}) }},
}

var typeCases = []oneCase{
	{"says how far", "letters-apart", "has its letters 0.12em apart", func(p *made) { prose(p, styled{"ls": 2}, is{"n": 200}) }},
	{"cut in words", "letters-apart", "has its letters", func(p *made) { prose(p, styled{"ls": 2}, is{"n": 5, "a": 200, "r": 0}) }},
	{"capitals", "letters-apart", "", func(p *made) { prose(p, styled{"ls": 2}, is{"n": 90, "v": true}) }},
	{"made capitals", "letters-apart", "", func(p *made) { prose(p, styled{"ls": 2}, is{"n": 60, "k": 50}) }},
	{"a title", "letters-apart", "", func(p *made) {
		p.text(p.el(0, "h2", at{0, 0, 600, 80}, styled{"ls": 2}), sentence, at{0, 0, 600, 80}, is{"n": 90, "r": 2})
	}},
	{"code", "letters-apart", "", func(p *made) {
		p.text(p.el(0, "code", at{0, 0, 600, 80}, styled{"ls": 2}), sentence, at{0, 0, 600, 80}, is{"n": 90, "r": 5})
	}},
	{"a large text", "letters-apart", "", func(p *made) { prose(p, styled{"ls": 3, "f": 26}, is{"n": 54}) }},
	{"of no size", "letters-apart", "", func(p *made) { prose(p, styled{"ls": 2, "f": 0}, is{"c": 1}) }},
	{"Chinese", "letters-apart", "", func(p *made) { prose(p, styled{"ls": 2}, is{"n": 200, "c": 2}) }},
	{"Arabic", "letters-apart", "letter-spacing: 0.", func(p *made) { prose(p, styled{"ls": 1}, is{"n": 200, "c": 1}) }},
	{"says how near", "letters-close", "has its letters 0.12em nearer", func(p *made) { prose(p, styled{"ls": -2}, is{}) }},
	{"Chinese", "letters-close", "", func(p *made) { prose(p, styled{"ls": -2}, is{"c": 2}) }},
	{"says of how many letters", "text-justified", "in lines of 30 letters", func(p *made) { prose(p, styled{}, is{"j": 1, "m": 30}) }},
	{"Chinese", "text-justified", "", func(p *made) { prose(p, styled{}, is{"j": 1, "m": 30, "c": 2}) }},
	{"Arabic", "text-justified", "", func(p *made) { prose(p, styled{}, is{"j": 1, "m": 30, "c": 1}) }},
	{"says how tall", "title-too-large", "is a title of 70 letters at 96 px: it takes 69% of the height of the window", func(p *made) { headline(p, 500, 70) }},
	{"in pieces", "title-too-large", "is a title of 60 letters", func(p *made) {
		e := p.el(0, "h1", at{100, 0, 900, 500}, styled{"f": 96})
		for i := range 2 {
			b := at{100, 250 * float64(i), 900, 200}
			p.text(p.el(e, "span", b, styled{"f": 96, "d": "block"}), "Everything your team needs", b, is{"n": 30})
		}
	}},
	{"with words that take turns", "title-too-large", "", func(p *made) {
		in := p.el(p.el(0, "h1", at{100, 0, 900, 200}, styled{"f": 96}), "span", at{100, 0, 900, 100}, styled{"y": "hidden"})
		for i := range 5 {
			b := at{100, 100 * float64(i), 900, 100}
			p.text(p.el(in, "span", b, styled{"f": 96}), "everyone", b, is{"n": 20})
		}
	}},
	{"for a part in the window", "title-too-large", "", func(p *made) {
		b := at{100, 500, 900, 500}
		p.text(p.el(0, "h1", b, styled{"f": 96}), "Everything your team needs", b, is{"n": 70})
	}},
	{"made larger", "title-too-large", "at 80 px", func(p *made) {
		b := at{100, 0, 900, 500}
		p.text(p.el(0, "h1", b, styled{"f": 32}), "Everything your team needs", b, is{"n": 70, "z": 2.5})
	}},
	{"further down", "title-too-large", "", func(p *made) {
		b := at{100, 900, 900, 500}
		p.text(p.el(0, "h1", b, styled{"f": 96}), "Everything your team needs", b, is{"n": 70})
	}},
	{"says both sizes", "sizes-flat", "is written at 18 px, and the text at 16: no title stands out", func(p *made) { ladder(p, 18, 17, 16) }},
	{"with titles of another colour", "sizes-flat", "", func(p *made) { ladder(p, 18, 17, 16, styled{"c": grey(51)}) }},
	{"with titles a little darker", "sizes-flat", "no title stands out", func(p *made) { ladder(p, 18, 17, 16, styled{"c": grey(50)}) }},
	{"with a title above the page", "title-too-large", "", func(p *made) {
		b := at{100, -900, 900, 1000}
		p.text(p.el(0, "h1", b, styled{"f": 96}), "Everything your team needs", b, is{"n": 70})
	}},
	{"over a text seen through", "sizes-flat", "", func(p *made) {
		ladder(p, 18, 17, 16)
		p.styles[3].(styled)["c"] = []float64{0, 0, 0, 0.55}
	}},
	{"over a text a little seen through", "sizes-flat", "no title stands out", func(p *made) {
		ladder(p, 18, 17, 16)
		p.styles[3].(styled)["c"] = []float64{0, 0, 0, 0.85}
	}},
	{"over a text that is faded", "sizes-flat", "", func(p *made) {
		ladder(p, 18, 17, 16)
		p.styles[3].(styled)["o"] = 0.55
		p.styles[0].(styled)["b"], p.styles[0].(styled)["i"] = none, true
	}},
	{"seen through as the text, on black", "sizes-flat", "no title stands out", func(p *made) {
		p.styles[0].(styled)["b"] = black
		ladder(p, 18, 17, 16)
		for _, s := range p.styles[1:] {
			s.(styled)["c"] = []float64{255, 255, 255, 0.7}
		}
	}},
	{"with an ink that is a shade", "sizes-flat", "", func(p *made) { ladder(p, 18, 17, 16, styled{"h": true}) }},
	{"with titles in a box", "sizes-flat", "", func(p *made) { ladder(p, 18, 17, 16, styled{"b": grey(200)}) }},
	{"with titles made larger", "sizes-flat", "", func(p *made) {
		ladder(p, 18, 17, 16)
		p.texts[0].(is)["z"] = 2
	}},
	{"with titles in capitals", "sizes-flat", "", func(p *made) {
		ladder(p, 18, 17, 16)
		p.texts[0].(is)["k"] = 20
	}},
	{"with a mark in the title", "sizes-flat", "", func(p *made) {
		ladder(p, 18, 17, 16)
		p.el(1, "svg", at{100, 60, 400, 40})
	}},
	{"without an h1", "sizes-flat", "", func(p *made) {
		ladder(p, 18, 17, 16)
		p.els[1].(is)["t"] = "h3"
	}},
	{"with small icons by the titles", "sizes-flat", "no title stands out", func(p *made) {
		ladder(p, 18, 17, 16)
		p.el(1, "svg", at{100, 100, 16, 16})
	}},
	{"after a menu of another colour", "sizes-flat", "no title stands out", func(p *made) {
		p.text(p.el(0, "a", at{0, 0, 40, 20}, styled{"c": []float64{200, 30, 30, 1}}), "Home", at{0, 0, 40, 20})
		ladder(p, 18, 17, 16)
	}},
	{"with a word in capitals among the titles", "sizes-flat", "no title stands out", func(p *made) {
		p.text(p.el(0, "h2", at{0, 0, 40, 20}, styled{"f": 17}), "FAQ", at{0, 0, 40, 20}, is{"k": 3})
		ladder(p, 18, 17, 16)
	}},
	{"with one title alone", "sizes-flat", "", func(p *made) {
		ladder(p, 18, 17, 16)
		p.els[2].(is)["t"] = "p"
	}},
	{"with a large number", "sizes-flat", "", func(p *made) {
		ladder(p, 18, 17, 16)
		p.text(p.el(0, "div", at{100, 300, 200, 50}, styled{"f": 48}), "1,240", at{100, 300, 200, 50})
	}},
	{"with a few words of another size", "sizes-flat", "the text at 16", func(p *made) {
		ladder(p, 18, 17, 16)
		p.text(p.el(0, "p", at{100, 300, 200, 20}, styled{"f": 12}), "A small note", at{100, 300, 200, 20})
	}},
}

// Of two ways of writing with as many letters, the first is told, every time.
func TestSizesAreAlwaysTheSame(t *testing.T) {
	p := newPage()
	el := p.el(0, "p", at{0, 0, 600, 40})
	p.text(el, "Bread", at{0, 0, 90, 16})
	p.text(el, "BREAD", at{0, 20, 90, 16}, is{"k": 5})
	is, err := parse(p.data(t))
	if err != nil {
		t.Fatal(err)
	}
	j := &judge{page: is}
	for range 100 {
		if s := j.sizes()[theText]; s.words != "Bread" {
			t.Fatalf("%q is told", s.words)
		}
	}
}
