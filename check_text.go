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
	if t.Field || !t.Read || p.root(holds) || p.Els[holds].unseen() || p.Els[holds].Tag == marquee {
		return "", -1
	}
	font := p.Els[t.El].look.Font
	if why := p.leaves(t, holds, font); why != "" {
		return why, holds
	}
	return p.cutAround(t, holds, font)
}

// unseen is for what only who listens to the page meets.
func (e *element) unseen() bool { return min(e.box[2], e.box[3]) < 3 || e.look.Clipped }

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
	for x := range p.up(el) {
		if el = x; !inline(p.Els[x].look.Display) {
			break
		}
	}
	return el
}

func inline(display string) bool { return display == "contents" || display == "inline" }

func (p *page) root(el int) bool { return p.Els[el].Tag == "body" || p.Els[el].Tag == "html" }

// edge is how far right a text of el goes before it is seen to come out: to
// the side of the first box one can see, or of the window.
func (p *page) edge(el int) float64 {
	for el := range p.up(el) {
		if p.root(el) {
			break
		}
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
	tries := 8      // no page has more boxes that cut it, one in the other
	for el := range p.up(holds) {
		if p.closes(el) || tries == 0 {
			break
		}
		e := &p.Els[el]
		why := p.crosses(&t, e, font)
		if el != holds && p.counts(why, holds, el, placed) {
			return why, el
		}
		if why == isCut {
			tries--
		}
		placed = placed || e.look.Place == "absolute"
		if e.rolls() {
			break
		}
	}
	return "", -1
}

func (p *page) closes(el int) bool { return p.root(el) || p.Els[el].slides() }

// counts says whether a text that crosses el was not meant to.
func (p *page) counts(why string, holds, el int, placed bool) bool {
	return why == isCut && !p.peeks(holds, el) || why == comesOut && !placed && p.Els[el].stands()
}

func (e *element) rolls() bool { return scrolls(e.look.FlowX) || scrolls(e.look.FlowY) }

func (p *page) crosses(t *text, e *element, font float64) string {
	if e.unseen() {
		return ""
	}
	if !hides(e.look.FlowX) && !hides(e.look.FlowY) && t.bottom <= e.box.bottom()+font/3 {
		return "" // nothing cuts it, and it is all in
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
	for i := range p.up(holds) {
		if i == el {
			break
		}
		e := p.Els[i]
		if e.box.right() <= side || !rows(p.Els[e.Parent].look.Display) {
			continue
		}
		if slices.ContainsFunc(p.Els[e.Parent].kids, func(k int) bool {
			x := p.Els[k].box
			return math.Abs(x[2]-e.box[2]) < 2 && x.right() <= e.box[0]+1 || x[0] >= side
		}) {
			return true
		}
	}
	return false
}

func rows(display string) bool {
	return strings.Contains(display, "flex") || strings.Contains(display, "grid")
}

func (e *element) slides() bool {
	return e.look.Place == "fixed" || e.look.Place == "sticky" || e.look.Moved || e.Moving
}

// on says whether something e paints by itself is at a point.
func (e *element) on(x, y float64) bool {
	return slices.ContainsFunc(e.Extras, func(o extra) bool { return o.Paints != 0 && o.box.has(x, y) })
}

func throughLetters(b box, e *element, half float64) bool {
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

// names are those of what is often over a text.
var names = strings.Fields("a article aside blockquote body button canvas dd details dialog div dl dt embed fieldset figcaption figure footer form h1 h2 h3 h4 h5 h6 header iframe img input label li main nav object ol p picture pre section select span summary svg table tbody td textarea th thead tr ul video")

// known is an element by its name, when it is not one the page made up: that
// may be a word to who reads it.
func known(tag string) string {
	if !slices.Contains(names, tag) {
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
	b := &p.Els[by]
	if b.Parent < 0 {
		return false
	}
	// those of one parent are in order: the last that begins before el
	cards := p.Els[b.Parent].kids
	i, _ := slices.BinarySearchFunc(cards, p.Els[el].order+1, func(k, order int) int { return cmp.Compare(p.Els[k].order, order) })
	return i > 0 && p.within(el, cards[i-1]) && p.Els[cards[i-1]].piled(b)
}

// piled says whether two elements are laid one on the other, of one size.
func (e *element) piled(by *element) bool {
	return e.look.Place == "absolute" && by.look.Place == "absolute" && math.Abs(e.box[2]-by.box[2]) < 2 && math.Abs(e.box[3]-by.box[3]) < 2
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
		if dark, pale, known := j.ground(t); known {
			j.readable(r, t, dark, pale)
		} else {
			j.unread(t)
		}
	}
}

// readable is for a text on what is between two colours, or is one: it is
// wrong when it cannot be read on either.
func (j *judge) readable(r rule, t text, dark, pale []float64) {
	e, takes, how := j.Els[t.El], j.takes(t), "is"
	ink := slices.Clone(e.look.Ink)
	ink[3] *= e.faded
	most, ground := contrast(over(ink, dark), dark), dark
	if x := contrast(over(ink, pale), pale); x > most {
		most, ground = x, pale
	}
	if light(dark) != light(pale) {
		how = "is at most"
	}
	if most < takes-0.05 {
		j.found(r, hit{el: t.El, words: t.Words, minor: most > takes*0.93, fix: easier(e, ground, takes), what: fmt.Sprintf("is hard to read on what is behind it: its contrast %s %.1f, it takes %.1f", how, most, takes)})
	} else if !legible(over(ink, ground), dark, pale, takes) {
		j.unread(t) // it is read here, and may not be there
	}
}

// unread is for a text that has to be looked at: where it is, and the picture
// it is on.
func (j *judge) unread(t text) {
	j.report.Unread++
	if len(j.report.Look) == maxLook {
		return
	}
	var f Finding
	j.locate(&f, j.Els[t.El])
	f.count(j.source)
	at := Place{Words: clean(t.Words, maxWords), Line: f.Line, Tag: f.Tag, Box: around(t.boxes)}
	under := t.Under[0][slices.Index(t.Under[0], t.El):]
	if i := slices.IndexFunc(under, func(x int) bool { return j.Els[x].pictured() }); i >= 0 {
		at.On = j.pictureName(under[i])
	}
	j.report.Look = append(j.report.Look, at)
}

func (j *judge) pictureName(el int) string {
	name := j.Els[el].Words
	if i := slices.IndexFunc(j.Pictures, func(p picture) bool { return p.El == el && p.Name != "" }); i >= 0 {
		name = j.Pictures[i].Name
	}
	return cmp.Or(clean(name, maxWords), "a picture with no name")
}

// around is the box that holds all of some.
func around(boxes []box) box {
	all := boxes[0]
	for _, b := range boxes[1:] {
		right, bottom := max(all.right(), b.right()), max(all.bottom(), b.bottom())
		all[0], all[1] = min(all[0], b[0]), min(all[1], b[1])
		all[2], all[3] = right-all[0], bottom-all[1]
	}
	return all
}

// legible says whether an ink is read on all there is between two colours.
func legible(ink, dark, pale []float64, takes float64) bool {
	l := light(ink)
	between := l > light(dark) && l < light(pale)
	return !between && min(contrast(ink, dark), contrast(ink, pale)) >= takes-0.05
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

// ground is the darkest and the palest colour there may be under a text;
// not known when something is there that was not told.
func (j *judge) ground(t text) (dark, pale []float64, known bool) {
	if s := j.Els[t.El].look; s.OwnInk || s.Ink[3] < 0.1 { // seen through, to a shade cut in its shape
		return nil, nil, false
	}
	layers, bottom, known := j.layers(t)
	if !known {
		return nil, nil, false
	}
	dark, pale = bottom[0], bottom[1]
	for _, one := range slices.Backward(layers) {
		var all [][]float64
		for _, c := range one {
			all = append(all, over(c, dark), over(c, pale))
		}
		lighter := func(a, b []float64) int { return cmp.Compare(light(a), light(b)) }
		dark, pale = slices.MinFunc(all, lighter), slices.MaxFunc(all, lighter)
	}
	return dark, pale, true
}

// layers is what lies under a text, in front first, down to what nothing is
// seen through.
func (j *judge) layers(t text) (all shades, bottom [2][]float64, known bool) {
	at, white := t.boxes[0], []float64{255, 255, 255, 1}
	bottom = [2][]float64{white, white}
	under := t.Under[0][slices.Index(t.Under[0], t.El):]
	for i, x := range under {
		e := j.Els[x]
		mine, told := e.layers(at)
		if !told {
			return nil, bottom, false
		}
		all = append(all, mine...)
		if e.pictured() {
			veils, told := j.veils(under[i+1:], at)
			if !told || !t.Tones.of(x) || e.faded < 0.99 {
				return nil, bottom, false
			}
			return append(all, veils...), [2][]float64(t.Tones.Colours), true
		}
		if e.ends() {
			return all, bottom, true
		}
	}
	return all, bottom, !j.Dark && len(t.Under[0]) < maxDeep
}

func (t *tones) of(el int) bool { return t != nil && t.El == el }

// ends says whether nothing past e has to be looked at.
func (e element) ends() bool { return e.look.Glass || e.look.Ground[3]*e.faded > 0.99 }

// untold says whether e has more to it than colours, or colours not known.
func (e element) untold() bool {
	return e.mixed || painted(e.Tag) && e.Tag != "img" || e.look.Image && e.look.Shades == nil
}

func (e element) pictured() bool { return e.Tag == "img" || e.look.Photo }

// veils are those of what holds a picture: they may be over it, or under.
func (j *judge) veils(holds []int, at box) (all shades, told bool) {
	for _, x := range holds {
		veil, told := j.Els[x].veils(at)
		if !told {
			return nil, false
		}
		all = append(all, veil...)
	}
	return all, true
}

// layers is what e paints at a text; not told when it has more to it than
// colours.
func (e element) layers(at box) (all shades, told bool) {
	if e.untold() {
		return nil, false
	}
	all, told = e.veils(at)
	mine := slices.Clone(e.look.Shades)
	if !e.pictured() { // or its ground is behind the picture
		mine = append(mine, [][]float64{e.look.Ground})
	}
	for _, one := range mine {
		var faded [][]float64
		for _, c := range one {
			faded = append(faded, []float64{c[0], c[1], c[2], c[3] * e.faded})
		}
		all = append(all, faded)
	}
	if e.look.Glass { // whatever is behind is between these
		all = append(all, [][]float64{{0, 0, 0, 1}, {255, 255, 255, 1}})
	}
	return all, told
}

// veils is what the ::before and the ::after of e paint at a text. They may
// be in front of what holds it or behind, so that each may as well not be.
func (e element) veils(at box) (all shades, told bool) {
	for _, x := range e.Extras {
		if x.Paints == 0 || !x.box.has(at.midX(), at.midY()) {
			continue
		}
		if len(x.shades) == 0 {
			return nil, false
		}
		for _, one := range x.shades {
			all = append(all, append(slices.Clone(one), []float64{0, 0, 0, 0}))
		}
	}
	return all, true
}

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
