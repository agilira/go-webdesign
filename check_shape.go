// check_shape.go: rules on how a page is put together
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
	"strings"
	"unicode"
)

const (
	shortest  = 4  // letters of a text told to be said again
	longest   = 48 // and of the longest
	manyTimes = 3

	someRows = 3

	aMenuWord = 20  // letters
	aButton   = 30  // letters: longer, a button may well take two lines
	oblong    = 1.2 // times as wide as tall: under it, a control is a tile, or an icon

	uneven   = 4    // px
	lower    = 0.75 // of the height of a field: under it, a button is for something else
	besideIt = 24   // px between a field and its button

	emptyWide = 160 // px
	emptyTall = 120 // px
	aLineTall = 8   // px
	aLineFar  = 40  // px
	plainGrey = 16  // of 255, between the channels of a grey
	darkGrey  = 100
	paleGrey  = 246 // paler, it is a white card

	emptyFor = 1.5 // times the window

	thinBar  = 24  // px: thinner, it tells how far one has read
	aBar     = 200 // px: taller, it is no bar
	barsOver = 12  // px: a menu tucks under the bar it comes from
)

// titleSkipped is for titles a level or more under the one before. The first
// two of a footer may be: its call, and the names of its columns.
func (j *judge) titleSkipped(r rule) {
	if j.Left > 0 {
		return // one of them may be among those not looked at
	}
	was, foot, opens := 0, -1, false // opens is for the first title of a footer
	for _, t := range j.outline() {
		in := j.inside(t.el, "footer")
		into := in >= 0 && (in != foot || opens)
		if was > 0 && t.level > was+1 && !into && t.words != "" {
			j.found(r, hit{el: t.el, words: t.words, what: fmt.Sprintf("is an h%d right after an h%d", t.level, was), fix: fmt.Sprintf("make it an h%d, and keep how it looks with font-size.", was+1)})
		}
		was, foot, opens = t.level, in, in != foot
	}
}

type heading struct {
	el, level int
	words     string
}

// outline is the titles, in the order of the file: those with no words too, a
// picture or not shown yet. A dialog has its own, as what stays over the page.
func (j *judge) outline() (all []heading) {
	words := map[int]string{}
	for _, t := range j.Texts {
		if el := j.title(t.El); el >= 0 {
			words[el] = cmp.Or(words[el], t.Words)
		}
	}
	for i, e := range j.Els {
		if e.titles() && !e.look.Unshown && !j.in(i, "dialog") && !j.stays(i) {
			all = append(all, heading{i, int(e.Tag[1] - '0'), words[i]})
		}
	}
	slices.SortFunc(all, func(a, b heading) int { return cmp.Compare(j.Els[a.el].order, j.Els[b.el].order) })
	return all
}

// titles says whether an element is a title by its tag.
func (e element) titles() bool {
	return len(e.Tag) == 2 && e.Tag[0] == 'h' && fits('1', '6', float64(e.Tag[1]))
}

// stays says whether an element is in what stays where it is.
func (p *page) stays(i int) bool {
	for x := range p.up(i) {
		if p.Els[x].look.Place == "fixed" {
			return true
		}
	}
	return false
}

// inside is the nearest element of a tag that el is in, -1 for none.
func (p *page) inside(el int, tag string) int {
	for x := range p.up(el) {
		if p.Els[x].Tag == tag {
			return x
		}
	}
	return -1
}

// isPanel says whether an element is a card: a box one sees, with a line all
// around or a ground, not as wide as the page and not a control.
func (j *judge) isPanel(i int) bool {
	e := j.Els[i]
	return j.boxes(i) && !j.spans(e.box) && !e.Control && e.box[3] > tallButton && e.stands()
}

// boxes says whether an element is of those that may be a card: in its place,
// and no part of a table, of a form or of a text.
func (j *judge) boxes(i int) bool {
	e := &j.Els[i]
	switch e.Tag {
	case "table", "tbody", "thead", "tr", "td", "th", "pre", "code", "figure", "img", "svg", "input", "select", "textarea", "button", "dialog", "fieldset", "label", "ul", "ol", "blockquote":
		return false
	}
	return !j.root(i) && !e.over() && !inline(e.look.Display)
}

// spans says whether a box is as wide as the page, or nearly: on a phone all
// cards are.
func (j *judge) spans(b box) bool {
	return j.bleeds(b) || j.Width > phone && b[2] >= 0.9*j.Width
}

// outlined says whether a line goes all around an element.
func (e element) outlined() bool { return slices.Min(e.look.Border) > 0 }

// cardsNested is for a card with an outline in another, apart from its sides
// and alone: cards alike are a choice, or a list. A box with one text is a
// label, or a note.
func (j *judge) cardsNested(r rule) {
	in := j.panels()
	texts := j.textsIn(in)
	for i, e := range j.Els {
		if in[i] != i || e.Parent < 0 {
			continue
		}
		if out := in[e.Parent]; out >= 0 && min(texts[i]-1, texts[out]) > 0 && j.Els[out].holdsCard(e) && !j.oneOfMany(i) {
			j.found(r, hit{el: i, words: e.Words, what: "is a card in a card"})
		}
	}
}

// textsIn is how many texts are right in each panel. One around rows, code, a
// table or a chart only frames that.
func (j *judge) textsIn(panels []int) map[int]int {
	texts, frames := map[int]int{}, map[int]bool{}
	for i, e := range j.Els {
		if in := panels[i]; in >= 0 && (in == i && j.listed(e) || j.Els[in].framesOne(e)) {
			frames[in] = true
		}
	}
	for _, t := range j.Texts {
		if in := panels[t.El]; t.Read && !frames[in] {
			texts[in]++
		}
	}
	return texts
}

// listed says whether an element holds rows alone.
func (j *judge) listed(e element) bool {
	return len(e.kids) >= someRows && !slices.ContainsFunc(e.kids, func(k int) bool { return j.Els[k].Tag != "div" })
}

// framesOne says whether an element is around another for that alone.
func (e element) framesOne(in element) bool {
	return in.Tag == "table" || in.Tag == "pre" || (in.Tag == "svg" || in.Tag == "canvas") && in.box[2] >= e.box[2]/2
}

// oneOfMany says whether another card beside an element is as wide as it: the
// one taken may be drawn in its own way.
func (j *judge) oneOfMany(i int) bool {
	e := &j.Els[i]
	return slices.ContainsFunc(j.Els[e.Parent].kids, func(k int) bool {
		return k != i && j.Els[k].outlined() && math.Abs(j.Els[k].box[2]-e.box[2]) < e.box[2]/10
	})
}

// panels are, for each element, the panel it is in, or is, -1 for none.
func (j *judge) panels() []int {
	in := make([]int, len(j.Els))
	for i, e := range j.Els {
		in[i] = -1
		if e.Parent >= 0 {
			in[i] = in[e.Parent]
		}
		if j.isPanel(i) {
			in[i] = i
		}
	}
	return in
}

// holdsCard says whether an element and one in it are cards, each with an
// outline, away from its sides.
func (e element) holdsCard(in element) bool {
	return in.outlined() && !in.look.Dashed && e.outlined() && apartFrom(in.box, e.box)
}

// apartFrom says whether a box is away from every side of the one it is in.
func apartFrom(b, in box) bool {
	return min(b[0]-in[0], b[1]-in[1], in.right()-b.right(), in.bottom()-b.bottom()) > 2
}

// textRepeated is for a card that says one thing three times, each in its
// own way: the rows of a list are drawn alike. A sum, or a date, may well be
// said again, and what is clicked names what it is for.
func (j *judge) textRepeated(r rule) {
	type said struct {
		card  int
		words string
	}
	in := j.panels()
	ways := map[said][]string{} // the tags and the looks of those that say it
	for _, t := range j.Texts {
		if !j.sayable(t) {
			continue
		}
		card, way := in[t.El], fmt.Sprintf("%s.%d", j.Els[t.El].Tag, j.Els[t.El].Style)
		x := said{card, t.Words}
		if card < 0 || len(ways[x]) == manyTimes || slices.Contains(ways[x], way) {
			continue
		}
		if ways[x] = append(ways[x], way); len(ways[x]) == manyTimes {
			j.found(r, hit{el: t.El, words: t.Words, what: "is said three times in one card"})
		}
	}
}

// sayable says whether a text is one to say once: a few words, which are seen
// and name nothing.
func (j *judge) sayable(t text) bool {
	return fits(shortest, longest, float64(t.Letters)) && worded(t.Words) && !j.names(t.El) && !j.tucked(t.El)
}

// worded says whether a text is of words alone, with no figure in it.
func worded(s string) bool {
	return strings.ContainsFunc(s, unicode.IsLetter) && !strings.ContainsFunc(s, unicode.IsDigit)
}

// names says whether a text tells what something is for: what is clicked, a
// place of a menu, a column.
func (p *page) names(el int) bool {
	for x := range p.up(el) {
		if e := &p.Els[x]; e.Control || e.Tag == "nav" || e.Tag == "table" {
			return true
		}
	}
	return false
}

// buttonWraps is for a button, or a word of a menu, on two lines it was not
// written on.
func (j *judge) buttonWraps(r rule) {
	for _, t := range j.Texts {
		el := j.button(t.El)
		if el >= 0 && j.wraps(t, el) && t.whole() <= j.onOneLine(el) {
			j.found(r, hit{el: el, words: t.Words, what: fmt.Sprintf("goes on %d lines", t.Rows)})
		}
	}
}

// wraps says whether the words of a control, which are seen, go on a second
// line by themselves.
func (j *judge) wraps(t text, el int) bool {
	e := &j.Els[el]
	return t.Read && t.Rows > 1 && !e.Lines && e.box[3] <= tallButton && !j.tucked(el) && !j.tucked(t.El)
}

// onOneLine is how many letters of a control are to be on one line.
func (j *judge) onOneLine(el int) int {
	e := &j.Els[el]
	switch {
	case e.stands() && e.oblong():
		return aButton
	case !e.stands() && j.inRow(el):
		return aMenuWord
	}
	return 0
}

// inRow says whether an element is in a menu laid across the window: one down
// its side, or of a phone, has less room.
func (j *judge) inRow(el int) bool {
	nav := j.inside(el, "nav")
	if nav < 0 || j.in(el, "footer") || j.Width <= phone || j.running(el) {
		return false
	}
	return j.Els[nav].box[2] > 4*j.Els[nav].box[3]
}

// running says whether a link is one of many in a line of text.
func (p *page) running(el int) bool {
	e := &p.Els[el]
	if !inline(e.look.Display) || e.Parent < 0 {
		return false
	}
	in := &p.Els[e.Parent]
	return in.Tag == "nav" || len(in.kids) > 1 || inline(in.look.Display)
}

// oblong says whether a control is wider than tall: a tile holds an icon, or
// a day.
func (e element) oblong() bool { return e.box[2] >= oblong*e.box[3] }

// barsOverlap is for two bars that stay at the top, one over the other. On a
// phone, what one has to answer covers the bar on purpose.
func (j *judge) barsOverlap(r rule) {
	if j.Width <= phone {
		return
	}
	var bars []int
	for i := range j.Els {
		if j.isBar(i) {
			bars = append(bars, i)
		}
	}
	for n, a := range bars {
		for _, b := range bars[:n] {
			x, y := j.Els[a].box, j.Els[b].box
			if by := min(x.bottom(), y.bottom()) - max(x[1], y[1]); by > barsOver && !j.within(a, b) && !j.within(b, a) {
				j.found(r, hit{el: a, words: j.Els[a].Words, what: fmt.Sprintf("is a bar that stays, over another that stays, by %.0f px", by)})
				break
			}
		}
	}
}

// isBar says whether an element is a bar one sees, that stays at the top.
func (j *judge) isBar(i int) bool {
	e := &j.Els[i]
	atTop := e.look.Place == "fixed" && e.box[1] < j.Height/4 && j.bleeds(e.box)
	return atTop && e.box[3] >= thinBar && e.box[3] <= aBar && e.faded > 0.05 && !e.look.Clipped && e.stands()
}

// fieldUneven is for a field and the one button beside it, one taller.
func (j *judge) fieldUneven(r rule) {
	fields, buttons := j.fields()
	for _, f := range fields {
		x, at := j.Els[f].box, -1
		for _, b := range buttons {
			if sideBySide(x, j.Els[b].box) {
				at = b
				break
			}
		}
		if at < 0 || math.Abs(x[3]-j.Els[at].box[3]) < uneven || j.Els[at].box[3] < lower*x[3] || j.inGroup(at, buttons) {
			continue
		}
		j.found(r, hit{el: at, words: j.Els[at].Words, what: fmt.Sprintf("is %.0f px tall, the field beside it %.0f", j.Els[at].box[3], x[3])})
	}
}

// inGroup says whether another button is right beside one: they choose
// something, and do not send the field.
func (j *judge) inGroup(b int, buttons []int) bool {
	return slices.ContainsFunc(buttons, func(k int) bool { return k != b && sideBySide(j.Els[b].box, j.Els[k].box) })
}

// fields are the fields of a line with an outline, and the buttons with words.
func (j *judge) fields() (fields, buttons []int) {
	for i, e := range j.Els {
		if e.unseen() || !e.stands() || e.box[3] > tallButton {
			continue
		}
		switch {
		case e.Writes && e.outlined() && e.Tag != "textarea":
			fields = append(fields, i)
		case e.sends():
			buttons = append(buttons, i)
		}
	}
	return fields, buttons
}

// sends says whether an element is a button with words.
func (e element) sends() bool {
	return e.Control && !e.Writes && (e.Tag == "button" || e.Tag == "input") && e.oblong() && worded(e.Words)
}

// sideBySide says whether two boxes are on a row, near and not one in the
// other.
func sideBySide(a, b box) bool {
	gap := max(b[0]-a.right(), a[0]-b.right())
	return gap >= -1 && gap <= besideIt && min(a.bottom(), b.bottom())-max(a[1], b[1]) > min(a[3], b[3])/2
}

// boxEmpty is for a grey box with nothing in it, where a picture was to be.
func (j *judge) boxEmpty(r rule) {
	all := j.bare()
	for _, i := range all.blanks {
		if e := &j.Els[i]; e.pictureSized() && !j.bleeds(e.box) && j.flows(i) && !j.amid(i, all) && !j.under(i, all.shown) {
			j.found(r, hit{el: i, words: e.Words, what: fmt.Sprintf("is a grey box of %.0f x %.0f px with nothing in it", e.box[2], e.box[3])})
		}
	}
}

// bare are the elements with nothing in them but a ground, the blanks of a
// grey, and those that show something.
type bare struct{ grounds, blanks, shown []int }

func (j *judge) bare() (all bare) {
	texts := map[int]bool{}
	for _, t := range j.Texts {
		texts[t.El] = true
	}
	for i, e := range j.Els {
		if e.shows() {
			all.shown = append(all.shown, i)
			continue
		}
		if len(e.kids) > 0 || texts[i] || !e.grounded() {
			continue
		}
		all.grounds = append(all.grounds, i)
		if e.blank() {
			all.blanks = append(all.blanks, i)
		}
	}
	return all
}

func (e element) pictureSized() bool { return e.box[2] >= emptyWide && e.box[3] >= emptyTall }

// amid says whether a box is one of many: with lower ones by it, the lines of
// what is to come, or as large as those of other colours, to choose from.
func (j *judge) amid(i int, all bare) bool {
	b, around := j.Els[i].box, j.near(i)
	return slices.ContainsFunc(all.blanks, func(k int) bool {
		x := j.Els[k].box
		return x[2] > cardWide/2 && x[3] >= aLineTall && x[3] < emptyTall/2 && x[1]-b.bottom() < aLineFar && b[1]-x.bottom() < aLineFar && j.within(k, around)
	}) || slices.ContainsFunc(all.grounds, func(k int) bool {
		x := j.Els[k].box
		return math.Abs(x[2]-b[2]) < 2 && math.Abs(x[3]-b[3]) < 2 && apart(j.Els[k].look.Ground, j.Els[i].look.Ground)
	})
}

// near is what is around an element and those by it: two boxes out, but not
// the page. It is -1 for what is in nothing.
func (j *judge) near(i int) int {
	in := j.Els[i].Parent
	if in < 0 {
		return in
	}
	if out := j.Els[in].Parent; out >= 0 && !j.root(out) {
		return out
	}
	return in
}

// under says whether something is over a box, not around it.
func (j *judge) under(i int, shown []int) bool {
	b := j.Els[i].box
	return slices.ContainsFunc(shown, func(k int) bool {
		x := j.Els[k].box
		return !j.within(i, k) && shares(b, x) && x[1] < b.bottom() && b[1] < x.bottom()
	})
}

// blank says whether an element is a box of a plain grey, one of a kind.
func (e element) blank() bool {
	c := e.look.Ground
	low, high := min(c[0], c[1], c[2]), max(c[0], c[1], c[2])
	return high-low <= plainGrey && low > darkGrey && high <= paleGrey && e.faded > 0.3 && e.stands() && e.grounded()
}

// own says whether a tag is of the page's own, and what is in it is not told.
func (e element) own() bool { return len(e.kids) == 0 && strings.Contains(e.Tag, "-") }

// shows says whether something is seen in an element, or may be.
func (e element) shows() bool {
	return shownAs(e.Tag) || e.own() || e.Control || e.Writes || e.behind || e.look.Clipped || len(e.Extras) > 0 || e.look.Image
}

// pageGap is for a stretch of the page, taller than the window, with nothing
// in it.
func (j *judge) pageGap(r rule) {
	if j.Left > 0 || j.Unseen > 0 || j.Hidden > 0 || slices.ContainsFunc(j.Els, j.scene) {
		return
	}
	all := j.filled()
	if len(all) == 0 {
		return
	}
	slices.SortStableFunc(all, func(a, b piece) int { return cmp.Compare(a.box[1], b.box[1]) })
	last, down := all[0].el, max(0, all[0].box.bottom()) // where all so far end: what is above the page is only heard
	say := func(el int, to float64, how string) {
		if gap := to - down; gap >= emptyFor*j.Height {
			j.found(r, hit{el: el, words: j.Els[el].Words, what: fmt.Sprintf("%s %.0f px of the page with nothing in them", how, gap)})
		}
	}
	for _, x := range all {
		say(x.el, x.box[1], "comes after")
		last, down = x.el, max(down, x.box.bottom())
	}
	say(last, j.end(), "is followed by")
}

// end is where the page ends.
func (j *judge) end() (y float64) {
	for i, e := range j.Els {
		if j.root(i) {
			y = max(y, e.box.bottom())
		}
	}
	return y
}

// filled are the places of the page with something in them.
func (j *judge) filled() (all []piece) {
	led := j.led()
	for i, e := range j.Els {
		if j.fills(e) {
			all = append(all, piece{el: i, box: e.box})
		}
		if e.Parent >= 0 && e.sticks() && (e.box[3] >= j.Height/2 || led[i]) { // a scene: it goes along all of it
			all = append(all, piece{el: e.Parent, box: j.Els[e.Parent].box})
		}
		for _, x := range e.Extras {
			all = append(all, piece{el: i, box: x.box})
		}
	}
	for _, t := range j.Texts {
		all = append(all, piece{el: t.El, box: around(t.boxes)})
	}
	return all
}

// led are the elements around a title, no further than a header.
func (j *judge) led() map[int]bool {
	led := map[int]bool{}
	for i, e := range j.Els {
		if !e.titles() {
			continue
		}
		for x := range j.up(i) {
			if led[x] || j.Els[x].Tag == "header" {
				break
			}
			led[x] = true
		}
	}
	return led
}

// scene says whether an element stays, as large as the window: the page moves
// it, and is as tall as that takes.
func (j *judge) scene(e element) bool {
	return e.look.Place == "fixed" && !e.unseen() && j.bleeds(e.box) && e.box[3] >= 0.9*j.Height
}

// fills says whether something is seen all over an element, or may be. One
// with others in it is as full as they are.
func (j *judge) fills(e element) bool {
	if shownAs(e.Tag) || e.look.Image && e.Tag != "body" && e.Tag != "html" {
		return true
	}
	return len(e.kids) == 0 && (e.apart() || e.own() || e.stands() && !j.bleeds(e.box))
}

// apart says whether an element is not laid where the page puts it.
func (e element) apart() bool {
	return e.over() || e.moving || e.look.Moved || e.sticks()
}

func (e element) sticks() bool { return e.look.Place == "sticky" }
