// settled.go: what is around an element, known before any rule asks
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

// settled is what is asked of an element for every text, or for every two:
// each answer comes down from what the element is in, once, not by a walk.
type settled struct {
	frame, title, section int
	edge                  float64
}

// settled is what is around el, that may be -1 for none.
func (p *page) settled(el int) settled {
	if el < 0 {
		return settled{frame: -1, title: -1, section: -1, edge: p.Width}
	}
	return p.Els[el].set
}

// settle is for el once those it is in are settled.
func (p *page) settle(el int) {
	in, e := p.settled(p.Els[el].Parent), &p.Els[el]
	e.set = settled{frame: p.frameAt(el, in), title: e.titleAt(el, in), section: e.sectionAt(el, in), edge: in.edge}
	switch {
	case p.root(el):
		e.set.edge = p.Width
	case e.stands():
		e.set.edge = e.box.right()
	}
}

func (p *page) frameAt(el int, in settled) int {
	e := &p.Els[el]
	switch {
	case p.root(el), e.look.Moved, e.Tag == "legend", e.Tag == "mark":
		return -1
	case e.look.Display != "inline" && (e.stands() || e.look.Border[1]+e.look.Border[3] > 0):
		if in.title >= 0 {
			return -1
		}
		return el
	case e.over(), scrolls(e.look.FlowX), scrolls(e.look.FlowY):
		return -1
	}
	return in.frame
}

func (e *element) titleAt(el int, in settled) int {
	switch e.Tag {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		if inline(e.look.Display) {
			return -1
		}
		return el
	}
	return in.title
}

// sectionAt is the section or the note an element is in, or is.
func (e *element) sectionAt(el int, in settled) int {
	if oneOf(e.Tag, "section", "article", "header", "footer", "figure", "li", "dl") {
		return el
	}
	return in.section
}
