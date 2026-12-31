// check_type.go: rules on how the letters of a text are set
//
// The measures begin from those of Impeccable (Copyright Paul Bakaus, Apache
// License 2.0), written anew and changed: see NOTICE.
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"fmt"
	"maps"
	"math"
	"slices"
)

const (
	aName      = 40 // letters: a label, or a mark, may be set as one likes
	toBeRead   = 80 // and on one line
	lettersFar = 0.05
	lettersIn  = 0.07 // times the font, by which letters are drawn nearer
	displayIn  = 0.09
	display    = 40 // px: a title as large is drawn nearer, and holds

	stretchedLines = 2
	shortLine      = 45 // letters: with fewer, a line has few spaces to stretch

	aStep    = 1.25 // times the size of the text
	bolder   = 150  // of weight
	aMark    = 1.5  // times the letters beside it: smaller, a picture is an icon
	fainter  = 0.2  // of 1, between how opaque two are
	otherInk = 150  // of 765, between the channels of two colours

	longTitle = 40  // letters
	halfOfIt  = 0.5 // of the window
)

// scripts a text is written in, told when its letters are set in another way
const (
	joined   = 1 // each to the next, as in Arabic
	unspaced = 2 // with no space between words, as in Chinese, or in Thai
)

// lettersApart is for a text to be read whose letters are drawn apart, and for
// letters that are to be joined.
func (j *judge) lettersApart(r rule) {
	j.prose(func(t text, e element) {
		by := e.spaced()
		if by <= 0 || t.Script == unspaced || j.coded(t.El) {
			return
		}
		if t.Script == joined {
			j.found(r, hit{el: t.El, words: t.Words, what: "has room between letters that are to be joined", fix: "letter-spacing: 0."})
		} else if by > lettersFar && t.size(e) < titleFont && t.runs() && !j.titled(t.El) {
			j.found(r, hit{el: t.El, words: t.Words, what: fmt.Sprintf("has its letters %.2fem apart", by)})
		}
	})
}

// coded says whether an element is in what is written for a computer, or by it.
func (p *page) coded(el int) bool {
	for x := range p.up(el) {
		switch p.Els[x].Tag {
		case "pre", "code", "samp", "kbd":
			return true
		}
	}
	return false
}

// runs says whether a text is one to be read, not a label or a few capitals.
func (t text) runs() bool {
	return t.whole() > aName && (t.Rows >= someLines || t.whole() > toBeRead) && t.Capitals == 0 && !t.Tall
}

// spaced is the room put between letters, as many times the font.
func (e element) spaced() float64 {
	if e.look.Font < 1 {
		return 0
	}
	return e.look.Spaced / e.look.Font
}

// lettersClose is for letters drawn so near that they touch.
func (j *judge) lettersClose(r rule) {
	j.prose(func(t text, e element) {
		most := lettersIn
		if e.look.Font >= display {
			most = displayIn
		}
		if by := -e.spaced(); by > most && t.Script != unspaced && t.whole() > aLabel {
			j.found(r, hit{el: t.El, words: t.Words, what: fmt.Sprintf("has its letters %.2fem nearer than its font sets them", by)})
		}
	})
}

// textJustified is for lines made as wide as their column by their spaces,
// where they have few.
func (j *judge) textJustified(r rule) {
	j.prose(func(t text, _ element) {
		if t.Written > 0 && t.Longest > 0 && t.Rows-t.Written >= stretchedLines && t.Longest <= shortLine && t.Script == 0 {
			j.found(r, hit{el: t.El, words: t.Words, what: fmt.Sprintf("is justified in lines of %d letters: its spaces are stretched", t.Longest)})
		}
	})
}

// titleTooLarge is for a long title that takes most of the first window.
func (j *judge) titleTooLarge(r rule) {
	type title struct {
		text    text // the first
		font    float64
		letters int
		box     box
	}
	all := map[int]title{}
	j.prose(func(t text, e element) {
		el, b := j.inside(t.El, "h1"), j.shown(t)
		if el < 0 || t.size(e) < display || b[3] <= 0 {
			return
		}
		x, ok := all[el]
		if !ok {
			x = title{text: t, font: t.size(e), box: b}
		}
		x.letters += t.Letters
		x.box = around([]box{x.box, b})
		all[el] = x
	})
	for _, el := range slices.Sorted(maps.Keys(all)) {
		x := all[el]
		if part := (min(x.box.bottom(), j.Height) - max(x.box[1], 0)) / j.Height; x.letters >= longTitle && part > halfOfIt {
			j.found(r, hit{el: el, words: x.text.Words, what: fmt.Sprintf("is a title of %d letters at %s px: it takes %.0f%% of the height of the window", x.letters, px(x.font), 100*part)})
		}
	}
}

// shown is where a text is seen: what is around it may hide some of its lines.
func (p *page) shown(t text) box {
	b := around(t.boxes)
	for x := range p.up(t.El) {
		if e := &p.Els[x]; !p.root(x) && hides(e.look.FlowY) {
			bottom := min(b.bottom(), e.box.bottom())
			b[1] = max(b[1], e.box[1])
			b[3] = bottom - b[1]
		}
	}
	return b
}

// sizesFlat is for a page whose titles, those of the first two levels, are
// nearly as small as its text, and are not told from it by anything else. An
// h1 smaller than the text is a label, and says nothing of the others.
func (j *judge) sizesFlat(r rule) {
	of := j.sizes()
	first, second, text := of["h1"], of["h2"], of[theText]
	if min(first.letters, second.letters, text.letters) == 0 || first.font < text.font || j.standsOut(aStep*text.font) {
		return
	}
	if j.toldApart(first, text) || j.toldApart(second, text) {
		return
	}
	j.found(r, hit{el: first.el, words: first.words, what: fmt.Sprintf("is written at %s px, and the text at %s: no title stands out", px(first.font), px(text.font))})
}

// toldApart says whether a title is, by its weight, its capitals, its colour,
// a box of its own, or a picture in it.
func (j *judge) toldApart(title, text sized) bool {
	if title.weight >= text.weight+bolder || title.capitals || farther(title.ink, text.ink) {
		return true
	}
	in := j.title(title.el)
	if j.Els[title.el].look.OwnInk || j.Els[in].stands() {
		return true
	}
	return slices.ContainsFunc(j.Els, func(e element) bool {
		return shownAs(e.Tag) && e.box[3] > aMark*title.font && e.order >= j.Els[in].order && e.order <= j.Els[in].last
	})
}

// farther says whether two inks are told from each other at once, by their
// colour or by how much is seen through them.
func farther(a, b [4]float64) bool {
	return math.Abs(a[0]-b[0])+math.Abs(a[1]-b[1])+math.Abs(a[2]-b[2]) > otherInk || math.Abs(a[3]-b[3]) > fainter
}

// standsOut says whether some words are as large as a size: a title, a number
// or a name may be what one sees first.
func (j *judge) standsOut(font float64) (is bool) {
	j.prose(func(t text, e element) { is = is || t.size(e) >= font-0.05 && t.Letters >= aNumber })
	return is
}

// theText is what is not a title, among the sizes.
const theText = "p"

// letterform is how the letters of a text are.
type letterform struct {
	font, weight float64
	ink          [4]float64
	capitals     bool
}

// sized is how most letters of some texts are drawn.
type sized struct {
	letterform
	el      int // the first
	words   string
	letters int
}

// sizes are those of the titles, by their tag, and that of the text.
func (j *judge) sizes() map[string]sized {
	type one struct {
		tag string
		letterform
	}
	all, order := map[one]sized{}, []one{}
	j.prose(func(t text, e element) {
		ink := [4]float64(e.look.Ink)
		ink[3] *= e.faded
		x := one{theText, letterform{t.size(e), e.look.Weight, ink, t.Capitals > 0}}
		if el := j.title(t.El); el >= 0 {
			x.tag = j.Els[el].Tag
		}
		was, ok := all[x]
		if !ok {
			was, order = sized{x.letterform, t.El, t.Words, 0}, append(order, x)
		}
		was.letters += t.Letters
		all[x] = was
	})
	most := map[string]sized{}
	for _, x := range order {
		s := all[x]
		if was := most[x.tag]; s.letters > was.letters || s.letters == was.letters && s.el < was.el {
			most[x.tag] = s
		}
	}
	return most
}
