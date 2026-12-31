// check_use.go: what of a page is in the way of who uses it
//
// The ideas of its rules are those of the skills of Emil Kowalski (MIT):
// see NOTICE.
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	enoughZoom = 2   // times a page has to grow, WCAG 2.2, 1.4.4
	aRound     = 128 // px: a larger oval is one on purpose
	squashed   = 0.04
	aLongRound = 1.5 // times as long as wide: past it, it is no circle that gave way
	aPicture   = 80  // px: what is smaller moves little when it comes
)

// scale is what a page says of how much it may be made larger.
var scale = regexp.MustCompile(`(?i)(user-scalable|maximum-scale)\s*=\s*([^\s,;]+)`)

// zoomBarred is for a page that a phone is told not to make larger.
func (j *judge) zoomBarred(r rule) {
	if j.Width > phone {
		return
	}
	says := map[string]string{} // the last is that which counts
	for _, m := range scale.FindAllStringSubmatch(j.Port.Says, -1) {
		says[strings.ToLower(m[1])] = strings.ToLower(m[2])
	}
	fingers := says["user-scalable"]
	most, err := strconv.ParseFloat(says["maximum-scale"], 64)
	if fingers == "no" || fingers == "0" || err == nil && most >= 0 && most < enoughZoom {
		j.found(r, hit{el: -1, in: &element{Tag: "meta", At: j.Port.At}, what: "the page cannot be made larger with two fingers by who does not see well"})
	}
}

// controlUnseen is for controls with no colour left that are still there: a
// finger hits them, and a key goes through them. It is told once for all
// that one thing keeps from being seen.
func (j *judge) controlUnseen(r rule) {
	if j.Sealed || j.Vague {
		return // it may say when they show
	}
	by := make([][]int, len(j.Els)) // the controls each keeps from being seen
	for i, e := range j.Els {
		if at := j.fadedBy(i); at >= 0 && e.lurks() {
			by[at] = append(by[at], i)
		}
	}
	for el, all := range by {
		if len(all) == 0 {
			continue
		}
		what := "is not seen, and a finger or the Tab key finds it all the same"
		if len(all) > 1 {
			what += fmt.Sprintf(", and %d more with it", len(all)-1)
		}
		j.found(r, hit{el: el, words: j.Els[all[0]].Words, what: what})
	}
}

// lurks says whether a control is there and not seen. A field may be so over
// the drawing that stands for it.
func (e element) lurks() bool {
	return e.Control && e.Reached && !slices.Contains([]string{"input", "select", "textarea"}, e.Tag) && !e.Off && !e.moving && !e.look.Unshown && !e.unseen()
}

// fadedBy is what keeps a control from being seen by its opacity, -1 when it
// shows once it is pointed at, is laid over a card to be clicked for it, or no
// one thing does.
func (j *judge) fadedBy(el int) int {
	by := -1
	if e := j.Els[el]; !e.Reached || e.look.Opacity < 0.05 && j.laidOver(e) {
		return by
	}
	for i := range j.up(el) {
		if e := j.Els[i]; e.look.Opacity < 0.05 {
			if e.Answers {
				return -1
			}
			by = i
		}
	}
	return by
}

// laidOver is for a link over all of what it is in, so that a click anywhere
// on that is one on it.
func (j *judge) laidOver(e element) bool {
	return e.over() && e.Parent >= 0 && covers(e.box, j.Els[e.Parent].box)
}

// roundSquashed is for a photo, or some letters, that were to be in a circle.
func (j *judge) roundSquashed(r rule) {
	for i, e := range j.Els {
		if !e.gaveWay() || e.unseen() || e.moving {
			continue
		}
		if words, holds := j.inRound(i); holds {
			j.found(r, hit{el: i, words: words, what: fmt.Sprintf("is round, and %.0f x %.0f px: an oval, not a circle", e.box[2], e.box[3])})
		}
	}
}

// gaveWay is for a round box nearly as wide as it is tall.
func (e element) gaveWay() bool {
	low, high := min(e.box[2], e.box[3]), max(e.box[2], e.box[3])
	return low >= 16 && high <= aRound && high <= aLongRound*low && high-low >= max(2, squashed*low) && e.roundAs(high)
}

// roundAs says whether an element was to be a circle. In px, that is only so
// of a photo: of anything else it makes a pill. What is not a photo may be an
// oval on purpose, unless its style says it is as wide as tall.
func (e element) roundAs(long float64) bool {
	if e.Tag != "img" {
		return e.look.Oval && e.Square
	}
	return e.look.Oval || e.look.Corner != wholeCorner && e.look.Corner*2 >= long
}

// wholeCorner is what is told of a corner that is a part of its box.
const wholeCorner = 1e4

// inRound is what is in a round box, and whether there is something: with
// nothing in it, an oval is a shadow, or an ornament.
func (j *judge) inRound(el int) (words string, holds bool) {
	e := j.Els[el]
	if e.Tag == "img" {
		return e.Words, true
	}
	in := func(x int) bool { return j.within(x, el) }
	if i := slices.IndexFunc(j.Texts, func(t text) bool { return in(t.El) }); i >= 0 {
		return cmp.Or(e.Words, j.Texts[i].Words), e.stands()
	}
	if i := slices.IndexFunc(j.Pictures, func(x picture) bool { return in(x.El) }); i >= 0 {
		return cmp.Or(e.Words, j.Els[j.Pictures[i].El].Words), hides(e.look.FlowX) || e.look.Photo
	}
	return e.Words, slices.ContainsFunc(j.Icons, func(x icon) bool { return x.Host == el }) && e.stands()
}

// imageUnsized is for a picture that takes no room until it comes: what is
// under it is moved while one reads.
func (j *judge) imageUnsized(r rule) {
	for _, x := range j.Pictures {
		if x.Unsized > 0 && x.State == 0 && x.Ground == "" && min(x.BoxW, x.BoxH) >= aPicture && min(x.Width, x.Height) >= 1 && j.pushes(j.Els[x.El].box, x.Unsized-1) {
			j.found(r, hit{el: x.El, words: j.Els[x.El].Words, what: "says nothing of its shape: what is under it jumps when it comes",
				fix: fmt.Sprintf(`width="%.0f" height="%.0f" on the tag, and height: auto in its style.`, x.Width, x.Height)})
		}
	}
}

// pushes says whether a text is under a box, in the same thing, and goes down
// with it.
func (j *judge) pushes(b box, in int) bool {
	return slices.ContainsFunc(j.Texts, func(t text) bool {
		x := t.boxes[0]
		return j.within(t.El, in) && !j.Els[t.El].floats && x[1] >= b.bottom()-1 && x[0] < b.right() && x.right() > b[0]
	})
}
