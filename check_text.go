// check_text.go: rules on what is read
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

func hides(flow string) bool   { return flow == "hidden" || flow == "clip" }
func scrolls(flow string) bool { return flow == "auto" || flow == "scroll" }

// textCut names the box to let grow, and says the words that need it.
func (j *judge) textCut(r rule) {
	for _, t := range j.Texts {
		if why, by := j.cut(t); why != "" && !j.twice(t, by) {
			j.found(r, hit{el: by, words: t.Words, what: why})
		}
	}
}

// twice says whether a text is in a box a second time: it rolls in as the
// first goes out.
func (p *page) twice(t text, in int) bool {
	n := 0
	for _, x := range p.Texts {
		if x.Words == t.Words && x.Letters == t.Letters && p.within(x.El, in) {
			n++
		}
	}
	return n > 1
}

const (
	isCut    = "is cut"
	comesOut = "comes out of its box"
)

// cut says how a text is not all in a box, and which.
func (p *page) cut(t text) (why string, by int) {
	holds := p.holder(t.El)
	if t.Field || !t.Read || p.root(holds) || p.Els[holds].unseen() {
		return "", -1
	}
	font := p.Els[t.El].look.Font
	if why := p.leaves(t, holds, font); why != "" {
		return why, holds
	}
	return p.cutAround(t, holds, font)
}

// unseen is for what only who listens to the page meets.
func (e element) unseen() bool { return min(e.box[2], e.box[3]) < 3 || e.look.Clipped }

// leaves says how the lines of a text go past the box that holds them.
func (p *page) leaves(t text, holds int, font float64) string {
	s, b := p.Els[holds].look, p.Els[holds].box
	if s.Dots {
		return ""
	}
	right, bottom := math.Inf(-1), math.Inf(-1)
	for _, l := range t.boxes {
		right, bottom = max(right, l.right()), max(bottom, l.bottom())
	}
	// what comes out is seen by the side it goes past
	across := past(right > b.right()+2, s.FlowX, right > p.edge(holds)+2)
	down := past(bottom > b.bottom()+font/3, s.FlowY, s.Ground[3] > 0)
	if across == isCut || down == isCut {
		return isCut
	}
	return cmp.Or(across, down)
}

func past(it bool, flow string, seen bool) string {
	switch {
	case it && hides(flow):
		return isCut
	case it && flow == "visible" && seen:
		return comesOut
	}
	return ""
}

// holder is the box the lines of an element are in.
func (p *page) holder(el int) int {
	for el > 0 && inline(p.Els[el].look.Display) {
		el = p.Els[el].Parent
	}
	return el
}

func inline(display string) bool { return display == "contents" || display == "inline" }

func (p *page) root(el int) bool { return p.Els[el].Tag == "body" || p.Els[el].Tag == "html" }

// edge is how far right a text of el goes before it is seen to come out: to
// the side of the first box one can see, or of the window.
func (p *page) edge(el int) float64 {
	for ; el >= 0 && !p.root(el); el = p.Els[el].Parent {
		if p.Els[el].stands() {
			return p.Els[el].box.right()
		}
	}
	return p.Width
}

// cutAround says whether the edge of a box around holds goes through the
// letters of a text, or is one they come out of; not of one that slides, or
// closes what it has.
func (p *page) cutAround(t text, holds int, font float64) (why string, by int) {
	placed := false // by itself: where it is may be meant
	for el := holds; el >= 0 && !p.root(el) && !p.Els[el].slides(); el = p.Els[el].Parent {
		e := p.Els[el]
		if why := p.crosses(t, e, font); el != holds && p.counts(why, holds, el, placed) {
			return why, el
		}
		if e.rolls() {
			break
		}
		placed = placed || e.look.Place == "absolute"
	}
	return "", -1
}

// counts says whether a text that crosses el was not meant to.
func (p *page) counts(why string, holds, el int, placed bool) bool {
	return why == isCut && !p.peeks(holds, el) || why == comesOut && !placed && p.Els[el].stands()
}

func (e element) rolls() bool { return scrolls(e.look.FlowX) || scrolls(e.look.FlowY) }

func (p *page) crosses(t text, e element, font float64) string {
	if e.unseen() {
		return ""
	}
	for _, b := range t.boxes {
		if throughLetters(b, e, font*0.35) {
			return isCut
		}
		if e.look.FlowY == "visible" && b.bottom() > e.box.bottom()+font/3 {
			return comesOut
		}
	}
	return ""
}

// peeks says whether what holds a text is in a row of el that goes on past
// its side: with one as wide before that is all in it, or more after.
func (p *page) peeks(holds, el int) bool {
	side := p.Els[el].box.right()
	for i := holds; i > el; i = p.Els[i].Parent {
		e := p.Els[i]
		if e.box.right() <= side || !rows(p.Els[e.Parent].look.Display) {
			continue
		}
		if slices.ContainsFunc(p.Els[e.Parent:], func(x element) bool {
			alike := math.Abs(x.box[2]-e.box[2]) < 2 && x.box.right() <= e.box[0]+1
			return x.Parent == e.Parent && (alike || x.box[0] >= side)
		}) {
			return true
		}
	}
	return false
}

func rows(display string) bool {
	return strings.Contains(display, "flex") || strings.Contains(display, "grid")
}

func (e element) slides() bool {
	return e.look.Place == "fixed" || e.look.Place == "sticky" || e.look.Moved || e.Moving
}

// on says whether something e paints by itself is at a point.
func (e element) on(x, y float64) bool {
	return slices.ContainsFunc(e.paints, func(b box) bool { return x >= b[0] && x <= b.right() && y >= b[1] && y <= b.bottom() })
}

func throughLetters(b box, e element, half float64) bool {
	y, side, edge := b.midY(), e.box.right(), e.box.bottom()
	if hides(e.look.FlowY) && y > edge-half+1 && y < edge+half {
		return !e.on(b.midX(), edge-2) // it fades there
	}
	return hides(e.look.FlowX) && !e.look.Dots && y > e.box[1] && y < edge && b[0] < side-half && b.right() > side+half
}

func painted(tag string) bool {
	return slices.Contains([]string{"img", "canvas", "video", "iframe", "picture", "object", "embed", "svg"}, tag)
}

// opaque says whether nothing is seen through an element.
func (p *page) opaque(el int) bool {
	e := p.Els[el]
	return e.look.Ground[3]*e.faded > 0.8 || painted(e.Tag) && e.Tag != "svg" && e.faded > 0.8
}

// meant is for two texts one over the other on purpose, or for a while:
// stars over stars, a title on its number, a bar the page goes under.
func (p *page) meant(a, b text) bool {
	return !a.Read && !b.Read || p.figure(a) || p.figure(b) || p.Els[a.El].floats != p.Els[b.El].floats
}

func (j *judge) textOverlap(r rule) {
	for _, x := range j.Pairs {
		a, b := j.Texts[x.A], j.Texts[x.B]
		one, two := slices.Index(x.Under, a.El), slices.Index(x.Under, b.El)
		if one < 0 || two < 0 || j.meant(a, b) {
			continue
		}
		between := x.Under[min(one, two):max(one, two)]
		if slices.ContainsFunc(between, func(el int) bool { return painted(j.Els[el].Tag) || j.Els[el].look.Image || j.opaque(el) }) {
			continue // one hides the other
		}
		j.found(r, hit{el: b.El, words: a.Words, other: b.Words, what: "are one over the other"})
	}
}

// textCovered is for a text of which a part is under something else: of one
// that is all under it, a slide waits behind another.
func (j *judge) textCovered(r rule) {
	for _, t := range j.Texts {
		if t.Field || len(t.Under) < 2 {
			continue
		}
		seen, over := 0, -1
		for _, under := range t.Under {
			switch by, there := j.cover(t.El, under); {
			case by >= 0:
				over = by
			case there:
				seen++
			}
		}
		if over >= 0 && seen > 0 {
			j.found(r, hit{el: t.El, words: t.Words, what: "is in part under " + known(j.Els[over].Tag)})
		}
	}
}

// known is an element by its name, when it is no word of the page's own.
func known(tag string) string {
	if len(tag) > 10 || strings.ContainsFunc(tag, func(r rune) bool { return r < '0' || r > 'z' || r > '9' && r < 'a' }) {
		return "another element"
	}
	return "a <" + tag + ">"
}

// cover is what hides el at a point, -1 for nothing; there is false when el
// is not at it at all.
func (j *judge) cover(el int, under []int) (by int, there bool) {
	at := slices.Index(under, el)
	for _, x := range under[:max(at, 0)] {
		// what holds el is in front of it by its own ::before or ::after,
		// of which nothing is known
		if !j.within(x, el) && !j.within(el, x) && j.opaque(x) && !j.Els[x].Ornament && !j.Els[x].floats && !j.deck(el, x) {
			return x, true
		}
	}
	return -1, at >= 0
}

// deck says whether el is in a card of a pile by is another card of.
func (p *page) deck(el, by int) bool {
	b := p.Els[by]
	for ; el >= 0 && p.Els[el].Parent != b.Parent; el = p.Els[el].Parent {
	}
	if el < 0 {
		return false
	}
	a := p.Els[el]
	return a.look.Place == "absolute" && b.look.Place == "absolute" && math.Abs(a.box[2]-b.box[2]) < 2 && math.Abs(a.box[3]-b.box[3]) < 2
}

// figure is for a number drawn large, 01, that is there to be looked at.
func (p *page) figure(t text) bool {
	return t.Letters <= 3 && p.Els[t.El].look.Font >= 40 && strings.Trim(t.Words, "0123456789.") == ""
}

// fading says whether an element is on its way in or out.
func (e element) fading() bool { return e.moving && e.faded < 0.99 }

func (j *judge) lowContrast(r rule) {
	for _, t := range j.Texts {
		if len(t.Under) == 0 || j.Els[t.El].Off || !j.inSight(t.El, t.Under[0]) || j.figure(t) || j.Els[t.El].fading() {
			continue
		}
		ground, known := j.ground(t)
		if !known {
			j.report.Unread++
			continue
		}
		e := j.Els[t.El]
		ink := slices.Clone(e.look.Ink)
		ink[3] *= e.faded
		ratio, takes := contrast(over(ink, ground), ground), j.takes(t)
		if ratio < takes-0.05 {
			j.found(r, hit{el: t.El, words: t.Words, minor: ratio > takes*0.93, fix: easier(e, ground, takes), what: fmt.Sprintf("is hard to read on what is behind it: its contrast is %.1f, it takes %.1f", ratio, takes)})
		}
	}
}

// easier is what makes a text easier to read where it is: a light one stays
// light, when white is enough.
func easier(e element, ground []float64, takes float64) string {
	switch white := contrast([]float64{255, 255, 255}, ground); {
	case e.faded < 0.9:
		return fuller
	case light(e.look.Ink) <= light(ground):
		if white > contrast([]float64{0, 0, 0}, ground) {
			return lighter
		}
		return darker
	case white >= takes:
		return lighter
	}
	return deeper
}

// inSight says whether nothing hides el at a point, not even for a while.
func (j *judge) inSight(el int, under []int) bool {
	at := slices.Index(under, el)
	return at >= 0 && !slices.ContainsFunc(under[:at], func(x int) bool { return !j.within(x, el) && !j.within(el, x) && j.opaque(x) })
}

// takes is the contrast a text needs (WCAG 2.2, 1.4.3 and 1.4.11): a sign is
// seen, not read, and matters only on a button.
func (j *judge) takes(t text) float64 {
	s := j.Els[t.El].look
	switch {
	case !t.Read && j.button(t.El) < 0:
		return 0
	case !t.Read, s.Font >= 24, s.Font >= 18.6 && s.Weight >= 700:
		return 3
	}
	return 4.5
}

func contrast(a, b []float64) float64 {
	x, y := light(a), light(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// ground is the colour under a text, of all that is there; not known when a
// picture or a shade is, or when the page may have one that was not told.
func (j *judge) ground(t text) (colour []float64, known bool) {
	if j.Els[t.El].look.OwnInk {
		return nil, false
	}
	under := t.Under[0]
	at := t.boxes[0]
	colour = []float64{0, 0, 0, 0}
	for _, x := range under[slices.Index(under, t.El):] {
		e := j.Els[x]
		if e.shaded() || e.on(at.midX(), at.midY()) {
			return nil, false
		}
		c := slices.Clone(e.look.Ground)
		c[3] *= e.faded
		if colour = over(colour, c); colour[3] > 0.99 {
			return colour, true
		}
	}
	return over(colour, []float64{255, 255, 255, 1}), !j.Dark && len(under) < maxDeep
}

// shaded says whether an element has more than one colour, or none known.
func (e element) shaded() bool { return painted(e.Tag) || e.look.Image || e.look.Mixed }

// over is the colour of one laid on another.
func over(c, ground []float64) []float64 {
	a := c[3] + ground[3]*(1-c[3])
	out := []float64{0, 0, 0, a}
	for i := range 3 {
		if a > 0 {
			out[i] = (c[i]*c[3] + ground[i]*ground[3]*(1-c[3])) / a
		}
	}
	return out
}

// light is a colour's relative luminance.
func light(c []float64) float64 {
	sum := 0.0
	for i, part := range []float64{0.2126, 0.7152, 0.0722} {
		x := c[i] / 255
		if x <= 0.04045 {
			x /= 12.92
		} else {
			x = math.Pow((x+0.055)/1.055, 2.4)
		}
		sum += part * x
	}
	return sum
}
