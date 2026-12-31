// check_system.go: the values of a page that are not those it is to be made of
//
// The idea of the rule is that of Impeccable (Copyright Paul Bakaus, Apache
// License 2.0), written anew and changed: see NOTICE.
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"encoding/hex"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/agilira/go-errors"
)

// System is what a page is to be made of. What is left out is not looked at.
type System struct {
	Fonts   []string  // families, by name; of a list, the first
	Colors  []string  // #rrggbb
	Sizes   []float64 // of letters, in px, as they are in the window the page was measured in
	Corners []float64 // how round, in px: circles and pills always may be
}

const (
	sameColour = 6   // of 255: two colours no further apart are one
	nearColour = 48  // of 255: past it, the nearest is another colour
	sameSize   = 0.5 // px
)

// kit is a System ready to be compared with.
type kit struct {
	System
	fonts   []string
	colours [][]float64
}

func wrongSystem(what string, at int) error {
	return errors.New(ErrInvalidSystem, "the design system is not written as it is to be").
		WithContext("what", what).WithContext("at", at).
		WithUserMessage("The design system cannot be read: a font needs a name, a colour is #rrggbb, sizes and corners are in px.")
}

func (s System) kit() (kit, error) {
	k := kit{System: s}
	for i, f := range s.Fonts {
		if family(f) == "" || clean(f, maxWords) == "" {
			return k, wrongSystem("font", i)
		}
		k.fonts = append(k.fonts, family(f))
	}
	for i, c := range s.Colors {
		rgb, ok := written(c)
		if !ok {
			return k, wrongSystem("colour", i)
		}
		k.colours = append(k.colours, rgb)
	}
	if i := slices.IndexFunc(s.Sizes, func(px float64) bool { return !fits(1, maxNumber, px) }); i >= 0 {
		return k, wrongSystem("size", i)
	}
	if i := slices.IndexFunc(s.Corners, func(px float64) bool { return !fits(0, maxNumber, px) }); i >= 0 {
		return k, wrongSystem("corner", i)
	}
	return k, nil
}

// written is a colour written as #rrggbb.
func written(c string) (rgb []float64, ok bool) {
	digits, ok := strings.CutPrefix(c, "#")
	x, err := hex.DecodeString(digits)
	if !ok || err != nil || len(x) != 3 {
		return nil, false
	}
	return []float64{float64(x[0]), float64(x[1]), float64(x[2])}, true
}

// builders give a font a name of their own: __Inter_a1b2c3, Inter Variable
var builders = regexp.MustCompile(`^__|_[0-9a-f]{6}$| var(iable)?$`)

// family is the name of a font as two are compared: the first of a list, and
// one for all the names of that of the computer.
func family(name string) string {
	name, _, _ = strings.Cut(name, ",")
	name = strings.ToLower(strings.Join(strings.Fields(strings.Trim(name, `"' `)), " "))
	if strings.HasPrefix(name, "__") {
		name = strings.ReplaceAll(builders.ReplaceAllString(name, ""), "_", " ")
	}
	switch name = builders.ReplaceAllString(name, ""); name {
	case "-apple-system", "blinkmacsystemfont", "ui-sans-serif":
		return "system-ui"
	case "ui-monospace":
		return "monospace"
	}
	return name
}

// offSystem tells once each value that is not of the system, where it is met
// first.
func (j *judge) offSystem(r rule) {
	told := map[string]bool{}
	tell := func(el int, words string, all ...odd) {
		for _, x := range all {
			if x.what != "" && !told[x.what] {
				told[x.what] = true
				j.found(r, hit{el: el, words: words, what: x.what, fix: x.fix, each: true})
			}
		}
	}
	for _, t := range j.Texts {
		if e := j.Els[t.El]; e.met() {
			tell(t.El, t.Words, j.kit.font(e.look.Family), j.kit.size(e.look))
			if !j.coded(t.El) { // its colours are those of a language
				tell(t.El, t.Words, j.kit.ink(e.look))
			}
		}
	}
	for i, e := range j.Els {
		if e.met() {
			tell(i, e.Words, j.kit.colour("its ground is", e.look.Ground), j.kit.colour("its border is", e.look.Edge), j.corner(i))
		}
	}
}

// met says whether an element is seen.
func (e element) met() bool { return !e.hidden() && !e.unseen() }

// odd is a value that is not of the system, and what to do; none is empty.
type odd struct{ what, fix string }

func (k kit) ink(s *look) odd {
	if s.OwnInk {
		return odd{}
	}
	return k.colour("its letters are", s.Ink)
}

// untold says whether a font is one no system tells of: of icons, or that of
// code when none is chosen.
func untold(family string) bool {
	return family == "monospace" || strings.Contains(family, "icon") || strings.Contains(family, "symbol") || strings.Contains(family, "awesome")
}

func (k kit) font(name string) odd {
	if len(k.fonts) == 0 || name == "" || slices.Contains(k.fonts, family(name)) || untold(family(name)) {
		return odd{}
	}
	return odd{fmt.Sprintf("is written in %s, which is not of the design system", clean(name, maxWords)), "font-family: " + clean(strings.Join(k.Fonts, ", or "), maxError) + "."}
}

// size is not for a note beside larger letters, nor for the code a browser
// sets by itself.
func (k kit) size(s *look) odd {
	if s.Raised || family(s.Family) == "monospace" {
		return odd{}
	}
	return offScale("has letters of", "font-size", s.Font, k.Sizes)
}

// corner is not for a circle, nor for a pill: they are as round as can be.
// One in another is as much less round as it is far from its side.
func (j *judge) corner(el int) odd {
	e := j.Els[el]
	r := e.look.Corner
	if r == 0 || r >= min(e.box[2], e.box[3])/2-1 {
		return odd{}
	}
	for x := range j.up(e.Parent) {
		in := j.Els[x]
		if gap := gapIn(e.box, in.box); in.look.Corner > 0 && math.Abs(in.look.Corner-gap-r) <= 1 {
			return odd{}
		}
	}
	return offScale("has corners of", "border-radius", r, j.kit.Corners)
}

// gapIn is how far a box is from the nearest side of the one it is in.
func gapIn(b, in box) float64 {
	return min(b[0]-in[0], b[1]-in[1], in.right()-b.right(), in.bottom()-b.bottom())
}

func offScale(has, style string, px float64, scale []float64) odd {
	if len(scale) == 0 {
		return odd{}
	}
	near := slices.MinFunc(scale, func(a, b float64) int { return int(math.Copysign(1, math.Abs(a-px)-math.Abs(b-px))) })
	if math.Abs(near-px) <= sameSize {
		return odd{}
	}
	return odd{fmt.Sprintf("%s %.4g px, which are not of the design system", has, px), fmt.Sprintf("%s: %.4gpx, the nearest there is.", style, near)}
}

// colour is for one of which something is seen: how opaque it is, is no
// matter.
func (k kit) colour(what string, c []float64) odd {
	if len(k.colours) == 0 || len(c) < 4 || c[3] < 0.05 {
		return odd{}
	}
	near, by := 0, math.Inf(1)
	for i, x := range k.colours {
		if d := max(math.Abs(x[0]-c[0]), math.Abs(x[1]-c[1]), math.Abs(x[2]-c[2])); d < by {
			near, by = i, d
		}
	}
	if by <= sameColour {
		return odd{}
	}
	fix := "use one of its colours: " + strings.Join(k.Colors[:min(len(k.Colors), 8)], ", ") + "."
	if by <= nearColour {
		fix = "use " + k.Colors[near] + ", the nearest there is."
	}
	return odd{fmt.Sprintf("has a colour that is not of the design system: %s #%02x%02x%02x", what, int(c[0]), int(c[1]), int(c[2])), fix}
}
