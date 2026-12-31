// check_page.go: what of a page is cut, veiled, or left beside a hole
//
// The measures of its rules begin from those of Impeccable (Copyright Paul
// Bakaus, Apache License 2.0), written anew and changed: see NOTICE.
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
	menuPast   = 4    // px of a menu past what cuts it: less is a line, or a shadow
	farAway    = 40   // px: a layer further from what cuts it waits there
	faint      = 0.15 // of 1: a picture as opaque is as good as not there
	veiled     = 0.9  // of 1: under what is as opaque, one sees no picture
	seenPhoto  = 80   // px: a smaller picture is an icon, or a mark
	columnTall = 1.4  // windows: a column as tall leaves a hole beside a short one
)

// aDialog is a layer that may be put aside until it is called; any other
// opens where it is.
const aDialog = 2

// menuCut is for a menu, a list or a note that opens over the page and is
// cut by what it is in. One that is closed is where it will open.
func (j *judge) menuCut(r rule) {
	for i, e := range j.Els {
		if e.Layer == 0 || !e.over() || e.unseen() {
			continue
		}
		if by, much := j.cutter(i); by >= 0 && !j.putAside(i, by) {
			j.found(r, hit{el: i, words: j.wordsIn(i), what: fmt.Sprintf("is cut by what it is in, %s: %.0f px of it do not show", known(j.Els[by].Tag), much)})
		}
	}
}

// cutter is the nearest element that cuts one laid over the page, and by how
// much, -1 for none: what is absolute is cut only by what it is placed in,
// and by what that is in.
func (j *judge) cutter(el int) (by int, much float64) {
	place := j.Els[el].look.Place
	for i := range j.up(j.Els[el].Parent) {
		in := &j.Els[i]
		if j.root(i) {
			break
		}
		if !in.places(place) || inline(in.look.Display) {
			continue
		}
		if in.rolls() || in.unseen() {
			break // one scrolls to it, or it is shut with what holds it
		}
		if much := pastSides(j.Els[el].box, in); much > menuPast {
			return i, much
		}
		place = in.look.Place
	}
	return -1, 0
}

// places says whether what is so placed is laid in an element, and cut by it.
func (e *element) places(place string) bool {
	switch place {
	case "fixed":
		return e.look.Frames > 0
	case "absolute":
		return e.look.Frames > 0 || e.look.Place != "static"
	}
	return true
}

// pastSides is how far a box goes past the sides of an element that cut.
func pastSides(b box, in *element) (much float64) {
	if hides(in.look.FlowX) {
		much = max(in.box[0]-b[0], b.right()-in.box.right())
	}
	if hides(in.look.FlowY) {
		much = max(much, in.box[1]-b[1], b.bottom()-in.box.bottom())
	}
	return much
}

// putAside says whether a layer is where it is to wait, or is on its way
// from there, and will come in when it is called. One right under what cuts
// it, or right over, would open there.
func (j *judge) putAside(el, by int) bool {
	e, in := j.Els[el], j.Els[by]
	if e.hidden() && j.movedIn(el, by) {
		return true
	}
	b, c := e.box, in.box
	beside := max(b[0]-c.right(), c[0]-b.right())
	if beside >= 0 && (e.hidden() || b[2] >= 0.9*c[2]) { // or it takes the place of what is there
		return true
	}
	away := max(beside, b[1]-c.bottom(), c[1]-b.bottom())
	return away > farAway || away >= 0 && (e.Layer == aDialog || j.spans(c))
}

// movedIn says whether a style moves an element, or what it is in before by.
func (j *judge) movedIn(el, by int) bool {
	for x := range j.up(el) {
		if x == by {
			break
		}
		if j.Els[x].look.Moved {
			return true
		}
	}
	return false
}

func (e element) hidden() bool { return e.look.Unshown || e.faded < 0.05 }

// wordsIn are the first words written in an element.
func (j *judge) wordsIn(el int) string {
	if i := slices.IndexFunc(j.Texts, func(t text) bool { return j.within(t.El, el) }); i >= 0 {
		return j.Texts[i].Words
	}
	return j.Els[el].Words
}

// photoFaint is for a picture one was given and does not see: nearly
// transparent, or under a colour that is nearly not.
func (j *judge) photoFaint(r rule) {
	for _, x := range j.Pictures {
		if !x.shot() || j.Els[x.El].moving {
			continue
		}
		if what, fix := j.unseenPhoto(x); what != "" {
			j.found(r, hit{el: x.El, words: cmp.Or(x.Name, j.Els[x.El].Words), what: "is a picture one does not see: " + what, fix: fix})
		}
	}
}

// shot says whether a picture is there, and large enough to be looked at.
func (x picture) shot() bool {
	return x.State == 0 && !x.Vector && min(x.BoxW, x.BoxH) >= seenPhoto && min(x.Width, x.Height) > plainPicture
}

// unseenPhoto says why one does not see a picture, "" when one does. An
// ornament is faint on purpose, and so is what a style puts behind.
func (j *judge) unseenPhoto(x picture) (why, fix string) {
	e := j.Els[x.El]
	if e.faded < faint && !e.hidden() && !e.Ornament && x.Ground == "" && !j.slide(x) {
		return fmt.Sprintf("its opacity is %.2g", e.faded), ""
	}
	if by := j.veil(x); by >= veiled {
		return fmt.Sprintf("what is over it hides %.0f%% of it", by*100), "make what is over the picture more transparent, or take the picture away."
	}
	return "", ""
}

// slide says whether a picture waits for its turn: another as large is seen.
func (j *judge) slide(x picture) bool {
	return slices.ContainsFunc(j.Pictures, func(o picture) bool {
		return math.Abs(o.BoxW-x.BoxW) <= 2 && math.Abs(o.BoxH-x.BoxH) <= 2 && j.Els[o.El].faded >= faint
	})
}

// veil is how much of a picture is hidden by what lies all over it, of 1:
// the shades of its own style, or a layer that lets something through.
func (j *judge) veil(x picture) float64 {
	e := j.Els[x.El]
	if x.Ground != "" && e.look.Photo {
		through := 1.0
		for _, shade := range e.look.Shades {
			through *= 1 - thinnest(shade)
		}
		return 1 - through
	}
	return j.layerOver(x.El)
}

// thinnest is how opaque a shade is where it is least so.
func thinnest(shade [][]float64) float64 {
	return slices.MinFunc(shade, func(a, b []float64) int { return int(math.Copysign(1, a[3]-b[3])) })[3]
}

// layerOver is how opaque the layer over all of an element is, as far as the
// texts tell what is in front of what.
func (j *judge) layerOver(el int) float64 {
	if j.hazed == nil {
		j.hazed = map[int]float64{}
		for _, t := range j.Texts {
			for _, under := range t.Under {
				j.haze(under)
			}
		}
	}
	return j.hazed[el]
}

// haze keeps in mind what is under the first veil of some elements, the
// one in front first.
func (j *judge) haze(under []int) {
	at := slices.IndexFunc(under, func(i int) bool { return j.Els[i].hazes() })
	if at < 0 {
		return
	}
	over := j.Els[under[at]]
	for _, i := range under[at+1:] {
		if covers(over.box, j.Els[i].box) {
			j.hazed[i] = over.look.Ground[3] * over.faded
		}
	}
}

// hazes says whether an element hides nearly all of what is under it. One
// that lets nothing through is no veil: it is a card, or the next picture. One
// that stays as the page scrolls is over the picture for a while.
func (e element) hazes() bool {
	by := e.look.Ground[3] * e.faded
	return by >= veiled && by < 0.995 && !e.mixed && !e.look.Clipped && !e.moving && !e.floats
}

func covers(a, b box) bool {
	return a[0] <= b[0]+2 && a[1] <= b[1]+2 && a.right() >= b.right()-2 && a.bottom() >= b.bottom()-2
}

// column is what stands beside others at the top of a page.
type column struct {
	el           int
	box          box // of what is seen in it
	title, stays bool
}

// columnShort is for a page that opens on a title beside a column much
// taller: past the window, there is nothing under the title.
func (j *judge) columnShort(r rule) {
	if j.Width <= phone {
		return
	}
	var all []piece // once, and only if asked for
	for _, e := range j.Els {
		if !j.opens(e) {
			continue
		}
		if all == nil {
			all = j.filled()
		}
		short, tall := j.uneven(j.columns(e, all))
		if short.box[3] > 0 {
			j.found(r, hit{el: short.el, words: j.wordsIn(short.el), what: fmt.Sprintf("ends after %.0f px, and what is beside it goes on for %.0f: under the title the page is empty", short.box[3], tall.box[3])})
			return
		}
	}
}

// opens says whether an element is a row the page opens with, that goes on
// past the window.
func (j *judge) opens(e element) bool {
	return rows(e.look.Display) && len(e.kids) > 1 && e.box[2] >= j.Width/2 && e.box[1] < 0.9*j.Height && e.box.bottom() > j.Height
}

// columns are those right in a row, by what is seen in each.
func (j *judge) columns(row element, all []piece) (cols []column) {
	for _, k := range row.kids {
		e := &j.Els[k]
		if share := e.box[2] / row.box[2]; e.over() || share < 0.25 || share > 0.9 {
			continue
		}
		c := j.column(k, all)
		c.box[3] = max(0, min(c.box.bottom(), row.box.bottom())-c.box[1]) // past it, it is cut, or scrolls
		if c.box[3] > 0 {
			cols = append(cols, c)
		}
	}
	return cols
}

func (j *judge) column(el int, all []piece) column {
	c, in := column{el: el}, []box{}
	for _, p := range all {
		if j.within(p.el, el) && p.el != el {
			in = append(in, p.box)
		}
	}
	for x := el; x < len(j.Els); x++ {
		if j.within(x, el) {
			c.title = c.title || j.Els[x].Tag == "h1"
			c.stays = c.stays || j.Els[x].pinned()
			in = append(in, j.Els[x].coloured()...)
		}
	}
	if len(in) > 0 {
		c.box = around(in)
	}
	return c
}

// pinned says whether an element stays in sight as the page scrolls,
// or may: a script moves it.
func (e element) pinned() bool { return e.sticks() || e.look.Place == "fixed" || e.look.Moved }

// coloured are the places an element fills by its ground, by a line down
// its side, or by its extras.
func (e element) coloured() (all []box) {
	if e.stands() || e.look.Image || max(e.look.Border[1], e.look.Border[3]) > 0 {
		all = append(all, e.box)
	}
	for _, x := range e.Extras {
		all = append(all, x.box)
	}
	return all
}

// holed says whether a column so tall leaves a hole beside one so taller.
func (j *judge) holed(short, tall float64) bool {
	return short <= j.Height && tall > columnTall*j.Height && tall-short > j.Height
}

// uneven are a short column with the title of the page and a tall one that
// begins beside it, none when there are not both.
func (j *judge) uneven(cols []column) (short, tall column) {
	for _, a := range cols {
		for _, b := range cols {
			beside := !shares(a.box, b.box) && math.Abs(a.box[1]-b.box[1]) <= j.Height/4
			if a.title && !a.stays && beside && j.holed(a.box[3], b.box[3]) {
				return a, b
			}
		}
	}
	return column{}, column{}
}
