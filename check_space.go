// check_space.go: rules on the room things have around them
//
// The measures begin from those of Impeccable (Copyright Paul Bakaus, Apache
// License 2.0), written anew and changed: see NOTICE.
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

const (
	lowLabel    = 30  // px: a box no taller is a label
	narrowLabel = 100 // px: and so is one no wider
	mostAcross  = 16  // px: enough beside letters of any size
	mostDown    = 10  // px: and over them
	cellAcross  = 3   // px, in a table: many are set close
	cellDown    = 2.5 // px
	scrollBar   = 18  // px

	aLine    = 40 // letters: shorter, a text at the side is a mark or a menu
	sideRoom = 11 // px from the side of the window: 12, as letters are measured

	cardWide = 80 // px
	cardTall = 60 // px: lower ones are tabs
	cardRoom = 4  // px from the side
	cardGap  = 4  // px: nearer ones are cells

	aLabelLong = 80  // letters
	aLabelTall = 28  // px from a title: further, a text is not its label
	apartMost  = 160 // px: further, a text is not what a title is of
	adrift     = 12  // px
)

// bleeds says whether a box goes from side to side of the window, or to the
// bar that scrolls it, which some browsers put in it.
func (p *page) bleeds(b box) bool { return b[0] <= 2 && b.right() >= p.Width-scrollBar }

// frame is the box one sees around a text, -1 when there is none, when the
// text is laid by itself in it, or when it is moved by scrolling. A legend
// is on the line of its box, whatever room there is, and a box in a title
// marks its words.
func (p *page) frame(el int) int {
	for x := range p.up(el) {
		e := &p.Els[x]
		switch {
		case p.root(x), e.look.Moved, e.Tag == "legend", e.Tag == "mark":
			return -1
		case e.look.Display != "inline" && (e.stands() || e.look.Border[1]+e.look.Border[3] > 0):
			if p.title(e.Parent) >= 0 {
				return -1
			}
			return x
		case e.over(), scrolls(e.look.FlowX), scrolls(e.look.FlowY):
			return -1
		}
	}
	return -1
}

// over says whether an element is laid over the page, not with it.
func (e *element) over() bool { return e.look.Place == "absolute" || e.look.Place == "fixed" }

// lack is a side of a box on which a text has too little room.
type lack struct {
	room  float64
	words string
}

var sides = [4]string{"above", "on its right", "below", "on its left"} // as those of a border

// boxPadding is for boxes whose words touch their sides: buttons have a rule
// of their own.
func (j *judge) boxPadding(r rule) {
	lacks := map[int]lack{}
	j.prose(func(t text, e element) {
		if in := j.frame(t.El); in >= 0 && t.long(aLabel) && j.Els[in].boxed() {
			if l, ok := j.lack(t, e, j.Els[in]); ok && (lacks[in].words == "" || l.room < lacks[in].room) {
				lacks[in] = l
			}
		}
	})
	for i, e := range j.Els {
		if l, ok := lacks[i]; ok {
			j.found(r, hit{el: i, words: e.Words, what: l.words})
		}
	}
}

// long says whether a text has more letters than so many, or than half of
// them when each is as wide as two.
func (t text) long(most int) bool {
	n := max(t.Letters, t.Together)
	return n > most || t.Wide && 2*n > most
}

func (e element) boxed() bool {
	return e.box[2] > narrowLabel && e.box[3] > lowLabel && !(e.Control && e.box[3] <= tallButton)
}

func (j *judge) lack(t text, e, in element) (worst lack, ok bool) {
	b, font, least := around(t.boxes), e.look.Font, in.least(e.look.Font)
	spare := max(0, t.boxes[0][3]-font) / 2 // a browser measures a line as tall as its font says, each in its way
	rooms := [4]float64{b[1] - in.box[1] + spare, in.box.right() - b.right(), in.box.bottom() - b.bottom() + spare, b[0] - in.box[0]}
	for side, room := range rooms {
		room -= in.look.Border[side]
		if room >= least[side%2] || room < -noRoom || ok && room >= worst.room || !j.drawn(in, side) {
			continue
		}
		ok, worst = true, lack{room, fmt.Sprintf("has %.0f px %s between its words and its side", math.Floor(max(room, 0)), sides[side])}
	}
	return worst, ok
}

// least is the room letters of a size want in a box, over and under them and
// beside them.
func (e element) least(font float64) [2]float64 {
	if e.Tag == "td" || e.Tag == "th" {
		return [2]float64{cellDown, cellAcross}
	}
	return [2]float64{min(max(4.5, 0.35*font), mostDown), min(max(8, font/2), mostAcross)}
}

// drawn says whether one sees where a box ends on a side: a band ends where
// the window does, what scrolls goes on past its end, and two boxes of the
// same ground are seen as one.
func (j *judge) drawn(e element, side int) bool {
	if side%2 == 1 && j.bleeds(e.box) || j.scrolledOn(e, side) {
		return false
	}
	return e.look.Border[side] > 0 || e.grounded() && !j.goesOn(e, side)
}

func (j *judge) scrolledOn(e element, side int) bool {
	if side == 2 {
		return scrolls(e.look.FlowY)
	}
	return scrolls(e.look.FlowX) && (side == 1 || side == 3 && j.Leftward)
}

// goesOn says whether another box of the same ground begins where one ends
// on a side, along half of it or more.
func (j *judge) goesOn(e element, side int) bool {
	for i := range j.Els {
		if k := &j.Els[i]; k.order != e.order && meets(e.box, k.box, side) && sameGround(k.look, e.look) {
			return true
		}
	}
	return false
}

func meets(a, b box, side int) bool {
	gap := [4]float64{b.bottom() - a[1], b[0] - a.right(), b[1] - a.bottom(), b.right() - a[0]}[side]
	along := side % 2 // the side goes from left to right, or down
	shared := min(a[along]+a[along+2], b[along]+b[along+2]) - max(a[along], b[along])
	return math.Abs(gap) < 1 && 2*shared >= a[along+2]
}

func sameGround(a, b *look) bool {
	return !a.Image && !b.Image && a.Ground[3] == b.Ground[3] && !apart(a.Ground, b.Ground)
}

// textAtEdge is for what one reads right at the side of the window.
func (j *judge) textAtEdge(r rule) {
	j.prose(func(t text, e element) {
		if !t.long(aLine) || e.floats || !j.onPage(t.El) {
			return
		}
		b := around(t.boxes)
		if j.shutOut(t.El, b) {
			return
		}
		left, right := b[0], j.Width-b.right()
		room, how := left, "begins"
		if right < left {
			room, how = right, "ends"
		}
		if room >= -noRoom && room < sideRoom {
			j.found(r, hit{el: t.El, words: t.Words, what: fmt.Sprintf("%s %.0f px from the side of the window", how, math.Floor(max(room, 0)))})
		}
	})
}

// onPage says whether a text is on the page itself, or on a band of it: not
// in a card, nor in what scrolls or is laid by itself.
func (p *page) onPage(el int) bool {
	for x := range p.up(el) {
		e := &p.Els[x]
		if p.root(x) {
			break
		}
		if scrolls(e.look.FlowX) || e.look.Moved || e.over() || e.stands() && !p.bleeds(e.box) {
			return false
		}
	}
	return true
}

// shutOut says whether a text of el is all outside of what hides what comes
// out of it, like that of a slide not shown yet.
func (p *page) shutOut(el int, text box) bool {
	for x := range p.up(el) {
		if e := &p.Els[x]; !p.root(x) && hides(e.look.FlowX) && !shares(e.box, text) {
			return true
		}
	}
	return false
}

// cardsAtEdge is for rows that scroll sideways, whose first card touches the
// side it begins at.
func (j *judge) cardsAtEdge(r rule) {
	strips := j.strips()
	for i := range j.Els {
		if el, room := j.firstCard(i, strips[i]); el >= 0 && room < cardRoom && room >= -noRoom {
			j.found(r, hit{el: el, words: j.Els[el].Words, what: fmt.Sprintf("is the first card of a row that scrolls, %.0f px from the side", math.Floor(max(room, 0)))})
		}
	}
}

// strips are the cards of what scrolls sideways, by what scrolls.
func (j *judge) strips() map[int][]int {
	in, strips := make([]int, len(j.Els)), map[int][]int{} // in is what scrolls each
	for i, e := range j.Els {
		in[i] = -1
		if e.Parent < 0 || j.root(i) || e.over() || e.look.Place == "sticky" {
			continue
		}
		if in[i] = in[e.Parent]; in[i] >= 0 && j.isCard(e) {
			strips[in[i]] = append(strips[in[i]], i)
		}
		if scrolls(e.look.FlowX) {
			in[i] = i
		}
	}
	return strips
}

func (j *judge) isCard(e element) bool {
	switch e.Tag {
	case "td", "th", "tr", "thead", "tbody", "tfoot":
		return false
	case "img", "video":
	default:
		if !e.stands() {
			return false
		}
	}
	return e.box[2] >= cardWide && e.box[3] >= cardTall && e.box[2] < 0.9*j.Width && !e.unseen()
}

// firstCard is the card a row begins with, and its room from the side, -1
// when it is no row of cards or when all of it is seen. A row one does not
// see the box of ends where the window does.
func (j *judge) firstCard(row int, cards []int) (el int, room float64) {
	if len(cards) < 2 {
		return -1, 0
	}
	from, to := 0.0, j.Width
	if e := j.Els[row]; e.stands() {
		from, to = e.box[0]+e.look.Border[3], e.box.right()-e.look.Border[1]
	}
	first := slices.MinFunc(cards, func(a, b int) int { return cmp.Compare(j.Els[a].box[0], j.Els[b].box[0]) })
	last := slices.MaxFunc(cards, func(a, b int) int { return cmp.Compare(j.Els[a].box.right(), j.Els[b].box.right()) })
	left, right := j.Els[first].box[0]-from, to-j.Els[last].box.right()
	switch {
	case !j.Leftward && right < 0 && j.nextTo(first, cards):
		return first, left
	case j.Leftward && left < 0 && j.nextTo(last, cards):
		return last, right
	}
	return -1, 0
}

// nextTo says whether the card right beside one is as large, and apart from
// it: cells touch.
func (j *judge) nextTo(el int, cards []int) bool {
	a, near, alike := j.Els[el].box, math.Inf(1), false
	for _, i := range cards {
		b := j.Els[i].box
		gap := max(b[0]-a.right(), a[0]-b.right())
		if gap > -1 && gap < near && math.Abs(a[1]-b[1]) < 2 {
			near, alike = gap, math.Abs(a[2]-b[2]) <= 0.2*a[2] && math.Abs(a[3]-b[3]) <= 0.2*a[3]
		}
	}
	return alike && near >= cardGap
}

// piece is what one sees in its place on the page: a text, a title, or what
// is not words.
type piece struct {
	el    int // the title, of a title
	box   box
	title bool
	label bool // short, and on one line
	words string
}

// titleAdrift is for titles nearer to what is before them than to what they
// are of. One alone may be so on purpose.
func (j *judge) titleAdrift(r rule) {
	all := append(j.written(), j.drawings()...)
	var hits []hit
	for _, t := range all {
		if !t.title || j.Els[t.el].Tag == "h1" {
			continue
		}
		if over, under, ok := j.adrift(t, all); ok {
			hits = append(hits, hit{el: t.el, words: t.words, what: fmt.Sprintf("has %.0f px above and %.0f below: it seems to be of what is before it", over, under)})
		}
	}
	if len(hits) > 1 {
		for _, h := range hits {
			j.found(r, h)
		}
	}
}

// written are the texts of the page, a title of many being one.
func (j *judge) written() (all []piece) {
	titles := map[int]int{}
	for _, t := range j.Texts {
		if j.Els[t.El].unseen() || !j.flows(t.El) {
			continue
		}
		b, el := around(t.boxes), j.title(t.El)
		if at, there := titles[el]; there {
			all[at].box = around([]box{all[at].box, b})
			continue
		}
		x := piece{el: t.El, box: b, label: t.Letters <= aLabelLong && t.Rows <= 1 && !j.in(t.El, "li"), words: t.Words}
		if el >= 0 {
			titles[el] = len(all)
			x.el, x.title = el, true
		}
		all = append(all, x)
	}
	return all
}

// drawings are the boxes and the lines one sees, and what is no text.
func (j *judge) drawings() (all []piece) {
	for i, e := range j.Els {
		if j.root(i) || e.look.Clipped || !j.flows(i) {
			continue
		}
		for _, b := range e.seen() {
			all = append(all, piece{el: i, box: b})
		}
	}
	return all
}

// seen is what one sees of an element beside its words: its box, or the
// lines over and under it.
func (e element) seen() (all []box) {
	if e.look.Display == "inline" && !shownAs(e.Tag) { // it marks words
		return nil
	}
	if e.stands() || e.look.Image || shownAs(e.Tag) {
		return []box{e.box}
	}
	if e.look.Border[0] > 0 {
		all = append(all, box{e.box[0], e.box[1], e.box[2], 0})
	}
	if e.look.Border[2] > 0 {
		all = append(all, box{e.box[0], e.box.bottom(), e.box[2], 0})
	}
	return all
}

// shownAs says whether a tag shows something without a word in it.
func shownAs(tag string) bool {
	switch tag {
	case "img", "svg", "video", "audio", "canvas", "iframe", "object", "embed", "hr", "input", "textarea", "select", "progress", "meter":
		return true
	}
	return false
}

// flows says whether an element is laid with the page, not over it.
func (p *page) flows(el int) bool {
	for x := range p.up(el) {
		if e := &p.Els[x]; e.over() || e.moving {
			return false
		}
	}
	return true
}

// title is the title el is in, -1 for none, or for one that begins a
// paragraph.
func (p *page) title(el int) int {
	for x := range p.up(el) {
		switch p.Els[x].Tag {
		case "h1", "h2", "h3", "h4", "h5", "h6":
			if inline(p.Els[x].look.Display) {
				return -1
			}
			return x
		}
	}
	return -1
}

// adrift is the room above and below a title, and whether it is adrift. A
// label over it goes with it: it is adrift when the label is too. A title
// that ends its block is of what is before it.
func (j *judge) adrift(t piece, all []piece) (over, under float64, ok bool) {
	next, under := j.below(t, all)
	if under > apartMost {
		return 0, 0, false
	}
	for top, n := t, 0; n < 3; n++ {
		up := j.above(top, all)
		over = max(top.box[1]-up.box.bottom(), 0)
		if over >= 0.75*under || under-over < adrift || !j.parts(up, t, next) {
			break
		}
		if !up.label || over > aLabelTall {
			return over, under, true
		}
		top = up
	}
	return 0, 0, false
}

// in says whether an element is in a tag, or is one.
func (p *page) in(el int, tag string) bool {
	for x := range p.up(el) {
		if p.Els[x].Tag == tag {
			return true
		}
	}
	return false
}

// parts says whether a title parts what is over it, a text, from what is
// under it, all of them in one block. After a quote comes who said it.
func (j *judge) parts(up, title piece, under int) bool {
	return !up.title && up.words != "" && !j.in(up.el, "blockquote") && j.within(under, j.common(up.el, title.el))
}

// common is the first element both are in.
func (p *page) common(a, b int) int {
	for x := range p.up(a) {
		if p.within(b, x) {
			return x
		}
	}
	return a
}

// shares says whether two boxes share a part of the width of the page.
func shares(a, b box) bool { return a[0] < b.right() && b[0] < a.right() }

// above is what one sees first over a piece: the end of a box, or a line,
// has no words.
func (j *judge) above(t piece, all []piece) (up piece) {
	up.box[1] = math.Inf(-1)
	for _, x := range all {
		if x.words != "" && x.el == t.el || !shares(t.box, x.box) {
			continue
		}
		end := x.box.bottom()
		if x.words == "" && end > t.box[1]+2 { // it is in it: the box begins over it
			x.box[3], end = 0, x.box[1]
		}
		if end <= t.box[1]+2 && end >= up.box.bottom() {
			up = x
		}
	}
	return up
}

// below is what one sees first under a piece, and how far the block it is in
// is: the room in a block is its own.
func (j *judge) below(t piece, all []piece) (el int, by float64) {
	by = math.Inf(1)
	for _, x := range all {
		if room := x.box[1] - t.box.bottom(); shares(t.box, x.box) && room >= -2 && room < by {
			el, by = x.el, room
		}
	}
	for x := range j.up(el) {
		if j.within(t.el, x) {
			break
		}
		by = min(by, j.Els[x].box[1]-t.box.bottom())
	}
	return el, max(by, 0)
}
