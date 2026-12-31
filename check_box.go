// check_box.go: rules on pictures, buttons and icons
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
	smallPicture = 12 // px: under it a rounded size is no shape
	plainPicture = 16 // px: up to it, it is a colour or a texture
)

// imageWrong says what is wrong with a picture, if so, and what to do when
// it is put behind by a style, "" for the same.
type imageWrong func(picture, element) (what, behind string)

func images(wrong imageWrong) func(*judge, rule) {
	return func(j *judge, r rule) {
		for _, p := range j.Pictures {
			what, fix := wrong(p, j.Els[p.El])
			if p.Ground == "" {
				fix = ""
			}
			if what != "" {
				j.found(r, hit{el: p.El, words: cmp.Or(p.Name, j.Els[p.El].Words), what: what, fix: fix})
			}
		}
	}
}

func imageMissing(p picture, _ element) (what, behind string) {
	if p.State != 1 {
		return "", ""
	}
	return "is a picture that does not show: its file is not there, or is not a picture", ""
}

// shape is how much wider the box of a picture is than the picture, 1 when
// they have the same shape, 0 when there is none to compare.
func shape(p picture) float64 {
	if p.State != 0 || p.Vector || min(p.Width, p.Height) <= plainPicture || min(p.BoxW, p.BoxH) < smallPicture {
		return 0
	}
	return (p.BoxW / p.BoxH) / (p.Width / p.Height)
}

func imageDistorted(p picture, _ element) (what, behind string) {
	by := shape(p)
	off := 0.03 + 1.5/min(p.BoxW, p.BoxH) // sizes are rounded
	if p.fit != "fill" || by == 0 || (by > 1-off && by < 1+off) {
		return "", ""
	}
	return fmt.Sprintf("is stretched: the picture is %.0f x %.0f, its box %.0f x %.0f", p.Width, p.Height, p.BoxW, p.BoxH), unstretched
}

func imageCropped(p picture, e element) (what, behind string) {
	by := shape(p)
	if p.fit != "cover" || e.behind || e.look.Clipped || by == 0 { // or cut on purpose
		return "", ""
	}
	seen := min(by, 1/by)
	if seen >= 0.45 {
		return "", ""
	}
	return fmt.Sprintf("shows only %.0f%% of the picture: it is %.0f x %.0f, its box %.0f x %.0f", seen*100, p.Width, p.Height, p.BoxW, p.BoxH), reshaped
}

// within says whether el is in another, or is it. All are in -1, the page.
func (p *page) within(el, in int) bool {
	return in < 0 || p.Els[el].order >= p.Els[in].order && p.Els[el].order <= p.Els[in].last
}

// stands says whether an element has a box one can see: an outline, or a
// ground that is not the one it is on.
func (e element) stands() bool {
	return !e.look.Unshown && (e.look.Border[1] > 0 && e.look.Border[3] > 0 || e.grounded())
}

// grounded says whether one tells the ground of an element from the one it
// is on: the page is white when it does not say.
func (e element) grounded() bool {
	s := e.look
	if s.Image && !s.Part && !s.OwnInk {
		return true
	}
	if s.Ground[3] <= 0.1 {
		return false
	}
	if e.base == nil {
		return apart(s.Ground, []float64{255, 255, 255, 1})
	}
	return e.base.Image || apart(s.Ground, e.base.Ground)
}

func apart(a, b []float64) bool {
	return math.Abs(a[0]-b[0])+math.Abs(a[1]-b[1])+math.Abs(a[2]-b[2]) > 12
}

const (
	tallButton = 90  // px: past it, a control is a card
	noRoom     = 2.5 // px from its words to its side
)

// buttonPadding is for buttons whose words touch their sides.
func (j *judge) buttonPadding(r rule) {
	rooms := j.rooms()
	for i, e := range j.Els {
		room, has := rooms[i]
		if !has || e.box[3] > tallButton || !e.stands() {
			continue
		}
		if left, right := room[0], room[1]; min(left, right) >= -noRoom && min(left, right) < noRoom {
			j.found(r, hit{el: i, words: e.Words, what: fmt.Sprintf("has %.0f px on its left and %.0f on its right between its words and its side", max(left, 0), max(right, 0))})
		}
	}
}

// rooms is, by button with words, the room there is on its left and on its
// right of them. A picture may well touch its side.
func (j *judge) rooms() map[int][2]float64 {
	in, worded := map[int][]box{}, map[int]bool{}
	for _, t := range j.Texts {
		el := j.button(t.El)
		if el < 0 || j.aside(t.El, el) {
			continue
		}
		in[el] = append(in[el], t.boxes...)
		worded[el] = worded[el] || t.Read && t.Letters > 1
	}
	rooms := map[int][2]float64{}
	for el, has := range worded {
		if has {
			rooms[el] = room(j.Els[el].box, in[el])
		}
	}
	return rooms
}

// aside says whether el is laid by itself in a button, or is only heard.
func (p *page) aside(el, in int) bool {
	for x := range p.up(el) {
		if x == in {
			break
		}
		if e := p.Els[x]; e.look.Place == "absolute" || e.unseen() {
			return true
		}
	}
	return false
}

func room(b box, in []box) [2]float64 {
	left, right := math.Inf(1), math.Inf(1)
	for _, x := range in {
		left, right = min(left, x[0]-b[0]), min(right, b.right()-x.right())
	}
	return [2]float64{left, right}
}

// button is the control el is in, -1 for none, or for a link in a sentence
// or a field, whose room is the browser's.
func (j *judge) button(el int) int {
	for el := range j.up(el) {
		if e := j.Els[el]; e.Control {
			if e.Sentence || e.Tag == "select" || e.Tag == "input" || e.Tag == "textarea" {
				return -1
			}
			return el
		}
	}
	return -1
}

const largeIconBox = 96 // px: past it, it is a picture in a panel

// iconOffCentre is for an icon alone in a round or square box. Where it is
// drawn and where it weighs have both to be off, on the same side: a
// triangle set right by eye is off by its drawing, an arrow by its weight.
func (j *judge) iconOffCentre(r rule) {
	for _, x := range j.Icons {
		host := j.Els[x.Host]
		b, drawn := host.box, box(x.Drawn)
		if !holdsIcon(b) || !host.stands() {
			continue
		}
		most := max(1.5, 0.04*min(b[2], b[3]))
		across := together(drawn.midX()-b.midX(), x.Middle[0]-b.midX(), most)
		down := together(drawn.midY()-b.midY(), x.Middle[1]-b.midY(), most)
		if across == 0 && down == 0 {
			continue
		}
		off, to := across, [2]string{"to the left", "to the right"}
		if math.Abs(down) > math.Abs(across) {
			off, to = down, [2]string{"too high", "too low"}
		}
		where := to[0]
		if off > 0 {
			where = to[1]
		}
		j.found(r, hit{el: x.Host, words: host.Words, what: fmt.Sprintf("has its icon off its centre, %.1f px %s", math.Abs(off), where)})
	}
}

// holdsIcon is for a box as wide as it is tall, of a button's size.
func holdsIcon(b box) bool {
	low, high := min(b[2], b[3]), max(b[2], b[3])
	return low >= 16 && high <= largeIconBox && high <= 1.25*low
}

// together is the smaller of two distances past most, on the same side.
func together(a, b, most float64) float64 {
	switch {
	case min(a, b) > most:
		return min(a, b)
	case max(a, b) < -most:
		return max(a, b)
	}
	return 0
}

const (
	target = 24 // px, WCAG 2.2, 2.5.8
	spaced = 20 // px between middles: rows of links are a little more
)

// targetSmall is for controls too small to be hit, with another as near.
func (j *judge) targetSmall(r rule) {
	var controls []int
	for i, e := range j.Els {
		if e.clicked() {
			controls = append(controls, i)
		}
	}
	for _, i := range controls {
		e := j.Els[i]
		beside := func(k int) bool { return !j.within(k, i) && !j.within(i, k) && near(e.box, j.Els[k].box) }
		if small(e.box) && slices.ContainsFunc(controls, beside) {
			j.found(r, hit{el: i, words: e.Words, what: fmt.Sprintf("is %.0f x %.0f px to click, with another right beside it", e.box[2], e.box[3])})
		}
	}
}

func (e element) clicked() bool {
	return e.Control && !e.Sentence && !e.Off && e.faded > 0.05 && !e.look.Clipped && min(e.box[2], e.box[3]) >= 3
}

func small(b box) bool { return min(b[2], b[3]) < target-0.5 }

// near says whether the circle a finger needs in the middle of a meets b,
// or the circle of b when it is small too.
func near(a, b box) bool {
	x, y := a.midX(), a.midY()
	dx, dy := x-min(max(x, b[0]), b.right()), y-min(max(y, b[1]), b.bottom())
	if math.Hypot(dx, dy) < spaced/2 {
		return true
	}
	return small(b) && math.Hypot(x-b.midX(), y-b.midY()) < spaced
}
