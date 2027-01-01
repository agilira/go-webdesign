// check_read.go: rules on how a text is read
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"fmt"
	"math"
	"strconv"
)

const (
	smallFont  = 12 // px, of more than a label
	smallLabel = 10 // px, of anything
	aLabel     = 20 // letters
	aNumber    = 3  // letters: on a ground of its own, a dot that counts

	longLine = 100 // letters: past 80 the next line is hard to find
	longWide = 55  // of a script whose letters are as wide as tall

	tightLines = 1.2 // times the font: closer, lines touch
	titleFont  = 24  // px: titles are read at a glance, and set closer
	boldTitle  = 20  // px, of one in bold
	someLines  = 3
	aSentence  = 30 // letters of a line: shorter ones are an address, a list

	manyCapitals = 100 // letters

	phone     = 500 // px: a window as wide is that of a phone
	fieldFont = 16  // px: under it a phone draws nearer to a field, and stays there
)

// px is a size as it is told: never as large as a limit it is under.
func px(v float64) string { return strconv.FormatFloat(math.Floor(v*10)/10, 'f', -1, 64) }

// whole is how many letters a text has, with those it is one with.
func (t text) whole() int { return max(t.Letters, t.Together) }

// size is how large the letters of a text are seen, in e.
func (t text) size(e element) float64 { return e.look.Font * max(1, t.Grown) }

// prose gives judge the texts one reads.
func (j *judge) prose(judge func(t text, e element)) {
	for _, t := range j.Texts {
		if e := j.Els[t.El]; t.Read && !t.Field && !e.unseen() {
			judge(t, e)
		}
	}
}

func (j *judge) textSmall(r rule) {
	j.prose(func(t text, e element) {
		font := t.size(e)
		if (font < smallLabel || font < smallFont && t.whole() > aLabel) && !j.beside(t.El) && !(t.Letters <= aNumber && e.look.Ground[3] > 0.9) {
			j.found(r, hit{el: t.El, words: t.Words, what: "is written at " + px(font) + " px"})
		}
	})
}

// beside says whether a text goes with a larger one: a note, or how a word
// is read.
func (p *page) beside(el int) bool {
	for x := range p.up(el) {
		e := p.Els[x]
		switch e.Tag {
		case "rt", "rp", "sup", "sub":
			return true
		}
		if e.look.Raised {
			return true
		}
		if !inline(e.look.Display) {
			break
		}
	}
	return false
}

func (j *judge) lineLong(r rule) {
	j.prose(func(t text, _ element) {
		most := longLine
		if t.Wide {
			most = longWide
		}
		if (t.Rows >= someLines || t.Stacked) && t.Longest > most {
			j.found(r, hit{el: t.El, words: t.Words, what: fmt.Sprintf("has lines of %d letters", t.Longest)})
		}
	})
}

func (j *judge) linesTight(r rule) {
	j.prose(func(t text, e element) {
		font := e.look.Font
		if t.Rows < someLines || t.Longest < aSentence || font >= titleFont || font >= boldTitle && e.look.Weight >= 600 || j.titled(t.El) {
			return
		}
		if by, apart := j.apart(t); apart > 0 && apart < tightLines*font-0.05 {
			j.found(r, hit{el: by, words: t.Words, what: "has lines " + px(apart) + " px apart, in letters of " + px(font)})
		}
	})
}

// titled says whether a text is in a title, or is shown only in part: neither
// is read line after line.
func (p *page) titled(el int) bool {
	for x := range p.up(el) {
		switch e := &p.Els[x]; e.Tag {
		case "h1", "h2", "h3", "h4", "h5", "h6":
			return true
		default:
			if e.look.Dots {
				return true
			}
		}
	}
	return false
}

// apart is how far a line of a text is from the next, and what holds it there:
// the most of what is said by all that is in the line. It is 0 when one of
// them leaves it to its font.
func (p *page) apart(t text) (by int, most float64) {
	for x := range p.up(t.El) {
		s := p.Els[x].look
		if s.LineHeight == 0 {
			return x, 0
		}
		if s.LineHeight >= most {
			by, most = x, s.LineHeight
		}
		if x == t.Block || t.Block == 0 && !inline(s.Display) {
			break
		}
	}
	return by, most
}

func (j *judge) textCapitals(r rule) {
	j.prose(func(t text, _ element) {
		if t.Capitals > manyCapitals && 2*t.Capitals > t.whole() {
			j.found(r, hit{el: t.El, words: t.Words, what: fmt.Sprintf("has %d letters all in capitals", t.Capitals)})
		}
	})
}

// fieldSmall is for fields a phone draws nearer to when one writes in them.
func (j *judge) fieldSmall(r rule) {
	if j.Width > phone {
		return
	}
	for i, e := range j.Els {
		if e.Writes && !e.Off && e.faded > 0.05 && e.look.Font < fieldFont && !j.tucked(i) {
			j.found(r, hit{el: i, words: e.Words, what: "is written at " + px(e.look.Font) + " px: a phone draws nearer when one writes in it, and does not go back"})
		}
	}
}

// tucked says whether an element is where nobody finds it: in a box closed on
// it, or far left of the page, or above it. One just past its side slides in,
// and one above may be in a box that is scrolled.
func (p *page) tucked(el int) bool {
	e := &p.Els[el]
	if min(e.box[2], e.box[3]) < 3 || e.box.right() < -p.Width {
		return true
	}
	above := e.box.bottom() < -p.Height
	for x := range p.up(el) {
		if p.Els[x].look.Shut {
			return true
		}
	}
	for in := range p.laidIn(e.Parent, e.look.Place) {
		if in.shuts() {
			return true
		}
		above = above && !in.rolls()
	}
	return above
}

// shuts says whether a box has no room and cuts what comes out of it. What the
// body cuts, the window does.
func (e *element) shuts() bool {
	if e.Tag == "body" || e.Tag == "html" || inline(e.look.Display) {
		return false
	}
	return e.box[2] < 3 && e.look.FlowX != "visible" || e.box[3] < 3 && e.look.FlowY != "visible"
}
