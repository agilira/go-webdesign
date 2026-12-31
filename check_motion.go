// check_motion.go: how a page moves
//
// The ideas of its rules are those of the skills of Emil Kowalski (MIT) and
// of Hallmark (MIT): see NOTICE.
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

const marquee = "marquee" // the old tag of what goes by

const (
	answerIn  = 300 // ms: what takes longer to answer seems not to
	aControl  = 80  // px: a taller one is a card
	lateStart = 0.4 // of the way, at half of the time
	travels   = 48  // px: what goes less far floats in its place
	aSpinner  = 136 // px, of one of 96 half turned
	pastEnd   = 0.1 // of the way
	aDot      = 14  // px
	aCursor   = 80  // px tall
)

// moved is what an element does, none when it is not there to be seen.
func (j *judge) moved(e element) motion {
	if e.Motion == 0 || e.look.Unshown || e.unseen() {
		return motion{}
	}
	return j.Motions[e.Motion-1]
}

// answers are the ways a button has to answer, each to something.
func (j *judge) answers(e element) (all []ease) {
	if !e.Control || e.Off || e.Writes || e.box[3] > aControl {
		return nil
	}
	for _, x := range j.moved(e).Eases {
		if len(x.Answers) > 0 {
			all = append(all, x)
		}
	}
	return all
}

// tellOnce tells of the first element that is so, for all: the same style is
// on most of them.
func (j *judge) tellOnce(r rule, says func(element) string) {
	j.tellSame(r, 1, func(_ int, e element) string { return says(e) })
}

func (j *judge) movesSlow(r rule) {
	j.tellOnce(r, func(e element) string {
		all := j.answers(e)
		if len(all) == 0 {
			return ""
		}
		first := slices.MinFunc(all, func(a, b ease) int { return cmp.Compare(a.Takes, b.Takes) })
		if first.Takes <= answerIn {
			return ""
		}
		return fmt.Sprintf("takes %.0f ms to answer who points at it", first.Takes)
	})
}

// movesLate is for what answers, or comes in, with a slow start. What goes
// away may well have one.
func (j *judge) movesLate(r rule) {
	j.tellOnce(r, func(e element) string {
		late := slices.ContainsFunc(j.answers(e), func(x ease) bool { return startsLate(x.Curve) }) ||
			slices.ContainsFunc(j.moved(e).Plays, func(x course) bool { return x.Comes && x.Times > 0 && x.Takes > 0 && startsLate(x.Curve) })
		if !late {
			return ""
		}
		return "begins slowly and ends fast: it seems to come late"
	})
}

func startsLate(curve []float64) bool { return len(curve) == 4 && halfWay(curve) < lateStart }

// halfWay is how far a cubic-bezier is at half of its time, of 1.
func halfWay(c []float64) float64 {
	along := func(a, b, t float64) float64 {
		return 3*a*t*(1-t)*(1-t) + 3*b*t*t*(1-t) + t*t*t
	}
	low, high := 0.0, 1.0
	for range 30 {
		if mid := (low + high) / 2; along(c[0], c[2], mid) < 0.5 {
			low = mid
		} else {
			high = mid
		}
	}
	return along(c[1], c[3], low)
}

func (j *judge) movesAll(r rule) {
	j.tellOnce(r, func(e element) string {
		if !slices.ContainsFunc(j.moved(e).Eases, func(x ease) bool { return x.Of == "all" }) {
			return ""
		}
		return "has a transition on all: whatever changes in it moves, even what was not to"
	})
}

// laysOut are the names of what has the page laid out again at each step.
var laysOut = []string{"width", "height", "min-width", "min-height", "margin", "padding", "top", "right", "bottom", "left", "font-size", "letter-spacing", "border"}

// shifts is which of them a property is, "" for none.
func shifts(property string) string {
	i := slices.IndexFunc(laysOut, func(name string) bool {
		if name == "border" {
			return strings.HasPrefix(property, "border") && strings.HasSuffix(property, "width")
		}
		return property == name || strings.HasPrefix(property, name+"-")
	})
	if i < 0 {
		return ""
	}
	return laysOut[i]
}

func (j *judge) movesLayout(r rule) {
	j.tellOnce(r, func(e element) string {
		if of := j.shifted(e); of != "" {
			return fmt.Sprintf("changes its %s as it moves: the page is laid out again at each step", of)
		}
		return ""
	})
}

func isSide(name string) bool {
	return slices.Contains([]string{"top", "right", "bottom", "left"}, name)
}

// shifted is what an element moves by that has to be laid out again: a button
// as it answers, a drawer by its side, or what plays by itself. A box that
// opens, or a bar that fills, has no other way than its height or its width.
func (j *judge) shifted(e element) string {
	for _, x := range j.answers(e) {
		for _, a := range x.Answers {
			if of := shifts(a); of != "" && !(e.over() && isSide(of)) { // laid over the page, it moves nothing
				return of
			}
		}
	}
	m := j.moved(e)
	if i := slices.IndexFunc(m.Eases, func(x ease) bool { return isSide(shifts(x.Of)) }); i >= 0 && e.over() && !e.Control {
		return shifts(m.Eases[i].Of)
	}
	return m.played()
}

// played is what the animations of an element have laid out again.
func (m motion) played() string {
	for _, x := range m.Plays {
		for _, a := range x.Of {
			if of := shifts(a); of != "" && !strings.HasSuffix(of, "height") && !strings.HasSuffix(of, "width") {
				return of
			}
		}
	}
	return ""
}

// goes says whether an animation moves something, not only its colours.
func (x course) goes() bool {
	return slices.ContainsFunc(x.Of, func(of string) bool {
		return slices.Contains([]string{"transform", "translate", "rotate", "scale", "offset-distance"}, of) || shifts(of) != ""
	})
}

// movesAlways is for a page that moves the same for who asked the computer
// for less of it. What turns while one waits is small.
func (j *judge) movesAlways(r rule) {
	if j.Calm || j.Sealed || j.Vague {
		return
	}
	j.tellOnce(r, func(e element) string {
		waits := func(x course) bool { return x.Times == 0 && max(e.box[2], e.box[3]) <= aSpinner }
		if !slices.ContainsFunc(j.moved(e).Plays, func(x course) bool { return x.goes() && !waits(x) }) {
			return ""
		}
		return "moves also for who asked the computer for less movement, whom it may make sick"
	})
}

// movesEndless is for words and pictures that go by without end, with
// nothing that stops them.
func (j *judge) movesEndless(r rule) {
	if j.Sealed || j.Vague {
		return
	}
	for i, e := range j.Els {
		if j.passes(e) && j.saysIn(i) && !j.stopped(i) {
			j.found(r, hit{el: i, words: j.wordsIn(i), what: "goes by and never stops: who looks slowly loses it"})
			return
		}
	}
}

// passes says whether an element goes far, again and again.
func (j *judge) passes(e element) bool {
	return slices.ContainsFunc(j.moved(e).Plays, func(x course) bool {
		return x.Times == 0 && x.Takes > 0 && x.Far >= travels && !x.Stops
	})
}

// saysIn says whether there are words in an element, or pictures: one alone
// may well move a little.
func (j *judge) saysIn(el int) bool {
	pictures := 0
	for _, x := range j.Pictures {
		if x.Ground == "" && !j.Els[x.El].Ornament && j.within(x.El, el) {
			pictures++
		}
	}
	return pictures > 1 || slices.ContainsFunc(j.Texts, func(t text) bool { return j.within(t.El, el) })
}

// stopped says whether a control is near something, and out of it: it may be
// there to stop it.
func (j *judge) stopped(el int) bool {
	near, steps := el, 0
	for i := range j.up(j.Els[el].Parent) {
		if steps++; steps > 3 || j.root(i) {
			break
		}
		near = i
	}
	for i, e := range j.Els {
		if e.used() && j.within(i, near) && !j.within(i, el) {
			return true
		}
	}
	return false
}

func (e element) used() bool { return e.Control && !e.Sentence || e.Tag == "input" }

// movesBouncing is for what goes past where it is to stop, or begins by going
// back.
func (j *judge) movesBouncing(r rule) {
	j.tellOnce(r, func(e element) string {
		m := j.moved(e)
		if !slices.ContainsFunc(m.Eases, func(x ease) bool { return bounces(x.Curve) }) && !slices.ContainsFunc(m.Plays, func(x course) bool { return bounces(x.Curve) }) {
			return ""
		}
		return "goes past where it is to stop, and comes back"
	})
}

func bounces(curve []float64) bool {
	return len(curve) == 4 && !fits(-pastEnd, 1+pastEnd, curve[1], curve[3])
}

// movesIdle is for a dot that pulses, or a cursor where nobody writes. Three
// or more are what one looks at while waiting, and one in a control, or in what
// says how things are, has its use.
func (j *judge) movesIdle(r rule) {
	by := map[int]int{}
	for _, e := range j.Els {
		if j.pulses(e) {
			by[e.Parent]++
		}
	}
	j.tellSame(r, 1, func(i int, e element) string {
		if by[e.Parent] >= someAlike || !j.pulses(e) || j.pressed(i) >= 0 || j.telling(i) {
			return ""
		}
		return "goes on moving, and says nothing"
	})
}

// pulses says whether an element is a dot, or a thin line, that moves with no
// end. As it moves it may be drawn at any size, and as opaque.
func (j *judge) pulses(e element) bool {
	drawn := e.look.Ground[3] > 0.1 || e.tinted()
	if e.Motion == 0 || e.look.Unshown || !e.isDot() || !drawn {
		return false
	}
	return slices.ContainsFunc(j.Motions[e.Motion-1].Plays, func(x course) bool {
		return x.Times == 0 && x.Takes > 0 && (!e.hidden() || slices.Contains(x.Of, "opacity"))
	})
}

// isDot says whether an element is laid as a dot, or as a cursor.
func (e element) isDot() bool {
	wide, tall := e.box[2], e.box[3]
	if e.Size != nil {
		wide, tall = e.Size[0], e.Size[1]
	}
	return fits(1, aDot, wide) && (fits(1, aDot, tall) || wide < tall/2 && tall <= aCursor)
}
