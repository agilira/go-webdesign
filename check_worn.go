// check_worn.go: the colours and the fonts most pages have
//
// The ideas of its rules begin from those of Impeccable (Copyright Paul
// Bakaus, Apache License 2.0) and of Hallmark (MIT), written anew and
// changed: see NOTICE.
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"fmt"
	"math"
	"slices"
)

const (
	wornWide  = 40  // px
	wornTall  = 24  // px
	halfSeen  = 0.5 // of opaque
	aHue      = 8   // degrees between two colours that have each its name
	wornShare = 0.3 // of the letters of a page
	largeText = 28  // px, of a title

	creamDark = 209 // of 255, its least channel
	creamLow  = 6   // of 255, between red and blue
)

// arc is a stretch of the wheel of colours, in degrees.
type arc [2]float64

var (
	violets   = arc{248, 315}
	nextTo    = arc{170, 345} // to violet: from the sea to the pink
	clays     = arc{8, 32}
	claysFrom = 90.0  // of 255, between the channels
	claysMost = 235.0 // of 255, of the strongest: past it, it is an orange
)

// has says whether a colour, and no grey, is of an arc.
func (a arc) has(c []float64) bool {
	return hue(c) >= vivid && fits(a[0], a[1], turn(c))
}

// turn is where a colour is on the wheel, in degrees.
func turn(c []float64) float64 {
	r, g, b, by := c[0], c[1], c[2], hue(c)
	at := 0.0
	switch max(r, g, b) {
	case r:
		at = (g - b) / by
	case g:
		at = 2 + (b-r)/by
	default:
		at = 4 + (r-g)/by
	}
	return math.Mod(60*at+360, 360)
}

// wornViolets are those a page is given when nobody chose one, as buttons.
var wornViolets = [][]float64{
	{99, 102, 241}, {97, 95, 255}, {79, 70, 229}, {79, 57, 246}, // indigo
	{139, 92, 246}, {142, 81, 255}, {124, 58, 237}, {127, 34, 254}, // violet
	{168, 85, 247}, {173, 70, 255}, {147, 51, 234}, {152, 16, 250}, // purple
}

// oneColour says whether two colours are one.
func oneColour(a, b []float64) bool {
	return max(math.Abs(a[0]-b[0]), math.Abs(a[1]-b[1]), math.Abs(a[2]-b[2])) <= sameColour
}

// chosen says whether a colour is of the system of the page.
func (k kit) chosen(c []float64) bool {
	return slices.ContainsFunc(k.colours, func(x []float64) bool { return oneColour(x, c) })
}

// coloursWorn is for the shade from violet to blue, or to pink, and for the
// buttons of the same violet as those of most pages.
func (j *judge) coloursWorn(r rule) {
	j.tellSame(r, 1, func(i int, e element) string {
		if !e.met() || e.State || j.in(i, "figure") {
			return ""
		}
		if j.violets(e.look.Laid, e.box, e.faded) || slices.ContainsFunc(e.Extras, func(x extra) bool { return j.violets(x.Laid, x.box, x.Opacity*e.faded) }) {
			return "goes from violet to another colour next to it, as most pages made by a machine do"
		}
		if e.Control && wornLarge(e.box) && j.wornViolet(e.look.Ground) {
			return "is of the violet of most pages made by a machine"
		}
		return ""
	})
}

func wornLarge(b box) bool { return b[2] >= wornWide && b[3] >= wornTall }

func (j *judge) wornViolet(ground []float64) bool {
	return ground[3] >= halfSeen && !j.kit.chosen(ground) && slices.ContainsFunc(wornViolets, func(c []float64) bool { return oneColour(c, ground) })
}

// violets says whether a box is painted from violet to what is next to it.
func (j *judge) violets(laid int, b box, faded float64) bool {
	return wornLarge(b) && slices.ContainsFunc(j.painted(laid), func(g gradient) bool { return j.violet(g, faded) })
}

// violet says whether a gradient goes from a violet nobody chose to what is
// next to it, and to nothing else.
func (j *judge) violet(g gradient, faded float64) bool {
	var seen [][]float64
	for _, c := range g.Colours {
		if c[3]*faded >= halfSeen && hue(c) >= vivid {
			seen = append(seen, c)
		}
	}
	is := slices.ContainsFunc(seen, func(c []float64) bool { return violets.has(c) && !j.kit.chosen(c) })
	return is && !slices.ContainsFunc(seen, func(c []float64) bool { return !nextTo.has(c) }) &&
		slices.ContainsFunc(seen, func(c []float64) bool { return math.Abs(turn(c)-turn(seen[0])) >= aHue })
}

// paletteCream is for three things together, each of which may well be: a
// cream ground, a title with serifs, and a colour of clay.
func (j *judge) paletteCream(r rule) {
	at := j.paper()
	if at < 0 || !isCream(j.Els[at].look.Ground) || j.kit.chosen(j.Els[at].look.Ground) || !j.serifTitle() || !j.clay() {
		return
	}
	j.found(r, hit{el: at, what: "has a cream ground, serifs in the title and a colour of clay: together, they are the look a machine gives to a page that is to seem refined"})
}

func (j *judge) serifTitle() bool {
	return slices.ContainsFunc(j.titles(), func(t text) bool {
		e := j.Els[t.El]
		return t.size(e) >= largeText && e.look.serif()
	})
}

// clay says whether a button is of that colour, or some words.
func (j *judge) clay() bool {
	return slices.ContainsFunc(j.Els, func(e element) bool { return e.Control && isClay(e.look.Ground) && e.met() }) ||
		slices.ContainsFunc(j.Texts, func(t text) bool { return isClay(j.Els[t.El].look.Ink) && j.Els[t.El].met() })
}

// paper is what gives the page its ground, -1 when nothing does.
func (j *judge) paper() int {
	at, tall := -1, 0.0
	for i, e := range j.Els {
		if j.root(i) {
			tall = max(tall, e.box[3])
		}
		if e.look.Ground[3] > 0.9 && (j.root(i) || j.bleeds(e.box) && e.box[3] >= mostOf*tall && !e.hidden()) {
			at = i
		}
	}
	return at
}

func isCream(c []float64) bool {
	return min(c[0], c[1], c[2]) >= creamDark && c[0] >= c[1] && c[1] >= c[2] && c[0]-c[2] >= creamLow
}

func isClay(c []float64) bool {
	return c[3] >= halfSeen && hue(c) >= claysFrom && max(c[0], c[1], c[2]) <= claysMost && clays.has(c)
}

// serifs are fonts that have them, when a page does not say so by what it
// puts after them.
var serifs = []string{"fraunces", "recoleta", "newsreader", "playfair display", "playfair", "cormorant", "cormorant garamond", "garamond", "eb garamond", "lora", "instrument serif", "dm serif display", "libre baskerville", "crimson pro", "crimson text", "source serif 4", "georgia", "times new roman"}

func (s *look) serif() bool { return s.Serif || slices.Contains(serifs, family(s.Family)) }

// wornFonts are those most pages are written in, and chose: Arial is that of
// a button nobody gave one. It is a matter of years.
var wornFonts = []string{
	"inter", "roboto", "open sans", "lato", "montserrat", "poppins",
	"fraunces", "instrument sans", "instrument serif", "geist", "geist sans", "geist mono", "mona sans", "plus jakarta sans", "space grotesk", "recoleta",
}

// WornFonts are the fonts most pages are written in, in small letters: who
// chooses one for a page may leave them out.
func WornFonts() []string { return slices.Clone(wornFonts) }

// fontWorn is for a page written in one of them, or its titles. One that has
// a system is judged by that.
func (j *judge) fontWorn(r rule) {
	if len(j.kit.fonts) > 0 {
		return
	}
	type share struct{ all, titles int }
	first, by, of := map[string]text{}, map[string]share{}, share{}
	var names []string
	j.prose(func(t text, e element) {
		name := family(e.look.Family)
		if _, met := first[name]; !met {
			first[name] = t
			names = append(names, name)
		}
		x := by[name]
		x.all, of.all = x.all+t.Letters, of.all+t.Letters
		if j.title(t.El) >= 0 {
			x.titles, of.titles = x.titles+t.Letters, of.titles+t.Letters
		}
		by[name] = x
	})
	for _, name := range names {
		most := float64(by[name].all) >= wornShare*float64(of.all) || of.titles > 0 && 2*by[name].titles >= of.titles
		if t := first[name]; most && slices.Contains(wornFonts, name) {
			j.found(r, hit{el: t.El, words: t.Words, what: fmt.Sprintf("is written in %s, as most pages are", quoted(clean(j.Els[t.El].look.Family, maxWords))), each: true})
		}
	}
}
