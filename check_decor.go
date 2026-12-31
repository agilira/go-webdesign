// check_decor.go: what a page is dressed with, and nobody chose
//
// The ideas of its rules begin from those of Impeccable (Copyright Paul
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
	aColour = 30 // of 255, between the channels of a colour: less, it is a grey

	thinLine  = 2   // px
	thickLine = 16  // px: thicker, it is a part of the box
	aStrip    = 12  // px: a wider box down a side is no line
	mostOf    = 0.9 // of a side, for a strip to be all along it
	aBoxWide  = 120 // px
	aBoxTall  = 40  // px

	hardFar = 4  // px
	aThing  = 24 // px: what is smaller is a sign, or drawn by its shadows

	thinEdge  = 1.5 // px
	wideCast  = 32  // px
	someAlike = 3

	vivid      = 60   // of 255, between the channels of a light
	brightness = 100  // of 255, of its strongest channel
	glowFar    = 8    // px
	glowStrong = 0.2  // of opaque
	haloStrong = 0.14 // of opaque
	haloApart  = 1.3  // the contrast of a halo with what it is on
	haloWide   = 240  // px
	haloTall   = 160  // px
	darkGround = 0.1  // of the light of white
	blurred    = 20   // px
	aSpot      = 80   // px

	aHair       = 3    // px, of a line that is drawn again and again
	aTile       = 200  // px
	patternWide = 200  // px
	patternTall = 64   // px: less tall, stripes tell how far a thing has come
	unseenInk   = 0.04 // of opaque

	tornPoints = 10
	samePlace  = 0.5 // of 100
	fewLevels  = 4   // of a side cut in regular teeth

	tileLeast = 32 // px
	tileMost  = 96
	tileOver  = 40 // px from its title

	manyShapes  = 8
	someColours = 3
	fewWords    = 2
	ofOneKind   = 0.75 // of its shapes
)

// the kinds of a gradient
const (
	linear = 1
	radial = 2
)

// hue is how much of a colour there is in one: none in a grey.
func hue(c []float64) float64 { return max(c[0], c[1], c[2]) - min(c[0], c[1], c[2]) }

// tellSame tells of the first element that is so, for all, when they are as
// many as least.
func (j *judge) tellSame(r rule, least int, says func(i int, e element) string) {
	first, all := hit{el: -1}, 0
	for i, e := range j.Els {
		what := says(i, e)
		if what == "" {
			continue
		}
		if all++; all == 1 {
			first = hit{el: i, words: e.Words, what: what}
		}
	}
	if all >= least {
		first.many = all
		j.found(r, first)
	}
}

// sideLine is for a coloured line down one side of a card, however it is
// drawn: a border, a shadow, a box or a ::before of its own.
func (j *judge) sideLine(r rule) {
	texts := map[int]bool{}
	for _, t := range j.Texts {
		texts[t.El] = true
	}
	j.tellSame(r, 1, func(i int, e element) string {
		if !j.framed(i) || j.telling(i) {
			return ""
		}
		side, px := e.lone()
		if px == 0 {
			side, px = e.inset()
		}
		if px == 0 {
			side, px = j.strip(e, texts)
		}
		if px == 0 || side%2 == 0 && e.look.Corner == 0 { // a line on top of a square box parts it from what is over
			return ""
		}
		return fmt.Sprintf("has a line of %.0f px %s, in a colour of its own", px, [...]string{"along its top", "down its right side", "along its bottom", "down its left side"}[side])
	})
}

// framed says whether an element is a card, or a note: a box one sees.
func (j *judge) framed(i int) bool {
	e := j.Els[i]
	seen := e.stands() || e.look.Corner > 0 || len(e.look.casts) > 0
	return seen && e.noted() && j.boxes(i) && !j.bleeds(e.box) && e.met()
}

// noted says whether an element is as large as a note, and no button.
func (e element) noted() bool {
	return e.box[2] >= aBoxWide && e.box[3] >= aBoxTall && !(e.Control && e.box[3] <= aControl)
}

// telling says whether the colour of an element has something to say: that
// one is there, that all went well, that a line of code was taken away.
func (j *judge) telling(i int) bool {
	for x := range j.up(i) {
		if e := j.Els[x]; e.State || e.Tag == "pre" || e.Tag == "code" {
			return true
		}
	}
	return false
}

// lone is the side of an element with a border of a colour, much thicker than
// the others, 0 px for none.
func (e element) lone() (side int, px float64) {
	all := e.look.Border
	px = slices.Max(all)
	side = slices.Index(all, px)
	for i, x := range all {
		if i != side && x > 1 && px < 2*x {
			return 0, 0
		}
	}
	if px < thinLine || px > thickLine || hue(e.look.Strong) < aColour {
		return 0, 0
	}
	return side, px
}

// inset is the side of an element with a line drawn by a shadow inside it.
func (e element) inset() (side int, px float64) {
	for _, c := range e.look.casts {
		x, y := c.At[0], c.At[1]
		if !c.sharp() || !c.Inside || (x == 0) == (y == 0) || hue(c.Colour) < aColour || !fits(thinLine, aStrip, math.Abs(x+y)) {
			continue
		}
		// a shadow inside goes in from the side it is moved from
		side = slices.IndexFunc([]bool{y > 0, x < 0, y < 0, x > 0}, func(is bool) bool { return is })
		return side, math.Abs(x + y)
	}
	return 0, 0
}

// sharp says whether a shadow is as large as its box, and not soft.
func (c cast) sharp() bool { return c.At[2] == 0 && c.At[3] == 0 }

// strip is the side of an element with a thin box all along it, empty and of
// a colour.
func (j *judge) strip(e element, texts map[int]bool) (side int, px float64) {
	var thin []box
	for _, x := range e.Extras {
		if x.Paints > 0 && tinted(x.shades) {
			thin = append(thin, x.box)
		}
	}
	for _, k := range e.kids {
		if in := j.Els[k]; !texts[k] && in.plain() {
			thin = append(thin, in.box)
		}
	}
	for _, b := range thin {
		if side, px = along(b, e.box); px > 0 {
			return side, px
		}
	}
	return 0, 0
}

// plain says whether an element has nothing in it but a colour.
func (e element) plain() bool {
	return len(e.kids) == 0 && !e.Control && !e.State && !e.hidden() && !e.look.Clipped && e.tinted()
}

func tinted(all shades) bool {
	return slices.ContainsFunc(all, func(one [][]float64) bool {
		return slices.ContainsFunc(one, func(c []float64) bool { return c[3] > 0.1 && hue(c) >= aColour })
	})
}

// along is the side of a box that a thin one is all along.
func along(b, in box) (side int, px float64) {
	const off = 2
	near := func(a, b float64) bool { return math.Abs(a-b) <= off }
	if b[3] >= mostOf*in[3] && fits(thinLine, aStrip, b[2]) {
		if near(b[0], in[0]) {
			return 3, b[2]
		}
		if near(b.right(), in.right()) {
			return 1, b[2]
		}
	}
	if b[2] >= mostOf*in[2] && fits(thinLine, aStrip, b[3]) {
		if near(b[1], in[1]) {
			return 0, b[3]
		}
		if near(b.bottom(), in.bottom()) {
			return 2, b[3]
		}
	}
	return 0, 0
}

// shadowHard is for a shadow with a sharp side, as of cut paper.
func (j *judge) shadowHard(r rule) {
	j.tellSame(r, 1, func(_ int, e element) string {
		if !e.met() || min(e.box[2], e.box[3]) < aThing || oneOf(e.Tag, "td", "th", "tr") {
			return ""
		}
		for _, c := range e.look.casts {
			if x := math.Abs(c.At[0]); c.hard(e.faded) && !(x == 0 && e.Control) { // but for the side of a key, that goes down when pressed
				return fmt.Sprintf("casts a hard shadow, %.0f px to the side and %.0f %s", x, math.Abs(c.At[1]), upOrDown(c.At[1]))
			}
		}
		return ""
	})
}

// hard says whether a shadow has a sharp side, one sees it and it goes far.
func (c cast) hard(faded float64) bool {
	return !c.Inside && c.At[2] == 0 && c.At[3] >= 0 && max(math.Abs(c.At[0]), math.Abs(c.At[1])) >= hardFar && c.Colour[3]*faded > 0.1
}

func upOrDown(y float64) string {
	if y < 0 {
		return "up"
	}
	return "down"
}

// edgeTwice is for cards that each have a thin line around and a wide soft
// shadow too. One alone may well have both, as a menu does.
func (j *judge) edgeTwice(r rule) {
	j.tellSame(r, someAlike, func(i int, e element) string {
		if !j.framed(i) || e.Layer > 0 || !e.thinEdged() {
			return ""
		}
		for _, c := range e.look.casts {
			if soft := c.At[2] + min(c.At[3], 0); !c.Inside && soft >= wideCast {
				return fmt.Sprintf("has a thin line around it and a shadow %.0f px wide too, as those by it", c.At[2])
			}
		}
		return ""
	})
}

// thinEdged says whether an element has a thin line around it: its border, or
// a shadow that is one.
func (e element) thinEdged() bool {
	return e.outlined() && slices.Max(e.look.Border) <= thinEdge || slices.ContainsFunc(e.look.casts, func(c cast) bool {
		return !c.Inside && c.At[0] == 0 && c.At[1] == 0 && c.At[2] == 0 && c.At[3] > 0 && c.At[3] <= thinEdge
	})
}

// colourGlow is for light of a colour with nothing it comes from: around a
// box or its letters, or behind a text.
func (j *judge) colourGlow(r rule) {
	j.tellSame(r, 1, func(i int, e element) string {
		switch {
		case !e.met() || e.Writes:
			return ""
		case e.glows():
			return "glows with a colour of its own"
		case j.halo(i, e):
			return "has a halo of colour behind its words"
		case j.spot(i, e):
			return "is a blurred spot of colour"
		}
		return ""
	})
}

func (e element) glows() bool {
	lit := func(c cast) bool { return c.lit(e.faded) && (c.At[0] == 0 && c.At[1] == 0 || e.onDark()) }
	return min(e.box[2], e.box[3]) >= aThing && slices.ContainsFunc(e.look.casts, lit) || slices.ContainsFunc(e.look.letters, lit)
}

// lit says whether a shadow is light, of a colour, and one sees it.
func (c cast) lit(faded float64) bool {
	return !c.Inside && c.At[2] > 0 && c.At[2]+c.At[3] >= glowFar && c.Colour[3]*faded >= glowStrong && bright(c.Colour)
}

func bright(c []float64) bool { return hue(c) >= vivid && max(c[0], c[1], c[2]) >= brightness }

// onDark says whether an element is known to be on a dark ground.
func (e element) onDark() bool {
	return e.base != nil && !e.base.Image && light(e.base.Ground) < darkGround
}

// halo says whether a colour spreads behind a text and fades to nothing, by
// e or by its extras.
func (j *judge) halo(i int, e element) bool {
	if e.behind && !e.look.Photo && e.halo(j.painted(e.look.Laid), e.box, e.faded) {
		return true
	}
	return slices.ContainsFunc(e.Extras, func(x extra) bool {
		return e.halo(j.painted(x.Laid), x.box, x.Opacity*e.faded) && j.words(i, x.box)
	})
}

// words says whether a text of an element is in a place.
func (j *judge) words(el int, in box) bool {
	all, e := j.lines(), &j.Els[el]
	from, _ := slices.BinarySearchFunc(all, e.order, func(l line, order int) int { return cmp.Compare(l.order, order) })
	for _, l := range all[from:] {
		if l.order > e.last {
			break
		}
		if in.has(l.x, l.y) {
			return true
		}
	}
	return false
}

// line is where the middle of a line of text is, and the order of what it is
// in.
type line struct {
	order int
	x, y  float64
}

// allLines are those of all texts, as their elements are in the file.
func (p *page) allLines() (all []line) {
	for i := range p.Texts {
		t := &p.Texts[i]
		for _, b := range t.boxes {
			all = append(all, line{p.Els[t.El].order, b.midX(), b.midY()})
		}
	}
	slices.SortStableFunc(all, func(a, b line) int { return cmp.Compare(a.order, b.order) })
	return all
}

func (e element) halo(all []gradient, b box, faded float64) bool {
	ground := e.ground()
	return b[2] >= haloWide && b[3] >= haloTall && slices.ContainsFunc(all, func(g gradient) bool {
		return g.fades() && slices.ContainsFunc(g.Colours, func(c []float64) bool {
			seen := []float64{c[0], c[1], c[2], c[3] * faded}
			return seen[3] >= haloStrong && hue(c) >= vivid && contrast(over(seen, ground), ground) >= haloApart
		})
	})
}

// ground is the first colour behind an element, white when none is known.
func (e element) ground() []float64 {
	if e.look.Ground[3] > 0.9 {
		return e.look.Ground
	}
	if e.base != nil && !e.base.Image {
		return e.base.Ground
	}
	return []float64{255, 255, 255, 1}
}

// fades says whether a gradient goes from a point to nothing.
func (g gradient) fades() bool {
	return g.Kind == radial && !g.Again && g.Tile == nil && g.Colours[len(g.Colours)-1][3] <= 0.05
}

// spot says whether an element, or one of its extras, is a patch of colour with
// no side. One that holds words is them, blurred.
func (j *judge) spot(i int, e element) bool {
	large := func(b box) bool { return min(b[2], b[3]) >= aSpot }
	if e.look.Blur >= blurred && len(e.kids) == 0 && large(e.box) && e.tinted() && !j.words(i, e.box) {
		return true
	}
	return slices.ContainsFunc(e.Extras, func(x extra) bool { return x.spot() && large(x.box) })
}

func (x extra) spot() bool {
	return x.Blur >= blurred && x.Opacity > 0.1 && x.Ground != nil && tinted(shades{{x.Ground}})
}

// tinted says whether an element has a ground of a colour, or a shade.
func (e element) tinted() bool {
	return tinted(append(slices.Clone(e.look.Shades), [][]float64{e.look.Ground}))
}

// painted are the gradients at a place of those of the page, from 1.
func (p *page) painted(at int) []gradient {
	if at == 0 {
		return nil
	}
	return p.Laid[at-1]
}

// groundPattern is for squares, dots and stripes drawn behind what one reads.
func (j *judge) groundPattern(r rule) {
	j.tellSame(r, 1, func(i int, e element) string {
		if !e.met() || e.State || e.Off || j.in(i, "figure") {
			return ""
		}
		drawn := pattern(j.painted(e.look.Laid), e.box, e.faded)
		for _, x := range e.Extras {
			if drawn == "" {
				drawn = pattern(j.painted(x.Laid), x.box, x.Opacity*e.faded)
			}
		}
		if drawn == "" {
			return ""
		}
		return "is drawn with " + drawn + " that mean nothing"
	})
}

// pattern is what some gradients draw in a box, "" for nothing.
func pattern(all []gradient, b box, faded float64) string {
	if b[2] < patternWide || b[3] < patternTall {
		return ""
	}
	lines := 0
	for _, g := range all {
		if !g.seen(faded) {
			continue
		}
		switch g.draws() {
		case "lines":
			lines++
		case "":
		default:
			return g.draws()
		}
	}
	if lines > 1 {
		return "squares"
	}
	return ""
}

// draws is what a gradient draws by being laid again and again.
func (g gradient) draws() string {
	switch {
	case g.Again && fits(1, aTile, g.End):
		return "stripes"
	case g.Kind == radial && g.tiles():
		return "dots"
	case g.Kind == linear && g.tiles():
		return "lines"
	}
	return ""
}

// seen says whether one tells the colours of a gradient apart.
func (g gradient) seen(faded float64) bool {
	first := g.Colours[0]
	return slices.ContainsFunc(g.Colours, func(c []float64) bool { return c[3]*faded >= unseenInk }) &&
		slices.ContainsFunc(g.Colours, func(c []float64) bool { return math.Abs(c[3]-first[3])*faded >= unseenInk || apart(c, first) })
}

// tiles says whether a gradient is a thin line, or a dot, laid again and
// again both ways.
func (g gradient) tiles() bool {
	return !g.Again && g.Tile != nil && min(g.Tile[0], g.Tile[1]) > 0 && max(g.Tile[0], g.Tile[1]) <= aTile && g.Hair > 0 && g.Hair <= aHair
}

// shapeTorn is for a box cut along many points to look torn, or drawn by
// hand: a star, steps and the teeth of a ticket are of a rule.
func (j *judge) shapeTorn(r rule) {
	j.tellSame(r, 1, func(_ int, e element) string {
		if len(e.Outline) < tornPoints || e.State || e.hidden() || mirrored(e.Outline) || stepped(e.Outline) || levels(e.Outline, 0) <= fewLevels || levels(e.Outline, 1) <= fewLevels {
			return ""
		}
		return fmt.Sprintf("is cut along %d points, to look torn or drawn by hand", len(e.Outline))
	})
}

func same(a, b float64) bool { return math.Abs(a-b) <= samePlace }

// mirrored says whether a shape is the same on its two sides, or over and
// under.
func mirrored(all [][]float64) bool {
	is := func(across int) bool {
		return !slices.ContainsFunc(all, func(a []float64) bool {
			return !slices.ContainsFunc(all, func(b []float64) bool {
				return math.Abs(a[across]+b[across]-100) <= 2*samePlace && same(a[1-across], b[1-across])
			})
		})
	}
	return is(0) || is(1)
}

// stepped says whether each side of a shape goes straight across, or down.
func stepped(all [][]float64) bool {
	slants := 0
	for i, a := range all {
		if b := all[(i+1)%len(all)]; !same(a[0], b[0]) && !same(a[1], b[1]) {
			slants++
		}
	}
	return slants <= 1 // that it closes by
}

// levels is how many places the points of a shape are at, one way.
func levels(all [][]float64, way int) int {
	var at []float64
	for _, a := range all {
		at = append(at, a[way])
	}
	slices.Sort(at)
	return len(slices.CompactFunc(at, same))
}

// iconTiles is for a row of icons, each in a tile of its own over a title.
func (j *judge) iconTiles(r rule) {
	titles := j.titles()
	j.tellSame(r, someAlike, func(i int, e element) string {
		if !e.tile() || !e.met() || !j.holdsDrawing(e) || j.in(i, "nav") {
			return ""
		}
		if !slices.ContainsFunc(titles, func(t text) bool {
			b := around(t.boxes)
			return shares(b, e.box) && fits(-2, tileOver, b[1]-e.box.bottom())
		}) {
			return ""
		}
		return "is an icon in a tile over a title, as those by it"
	})
}

// tile says whether an element is a square one sees, as large as an icon asks.
func (e element) tile() bool {
	return fits(tileLeast, tileMost, e.box[2], e.box[3]) && math.Abs(e.box[2]-e.box[3]) <= 2 && e.stands()
}

// holdsDrawing says whether there is an svg in an element, and nothing else.
func (j *judge) holdsDrawing(e element) bool {
	for len(e.kids) == 1 {
		e = j.Els[e.kids[0]]
	}
	return e.Tag == "svg"
}

// drawingShapes is for a scene put together from circles and boxes. One with
// words in it is a chart, and so is one nearly all of one kind of shape: of
// bars, of seats, of days.
func (j *judge) drawingShapes(r rule) {
	j.tellSame(r, 1, func(i int, e element) string {
		if e.Drawing == nil || !e.met() || j.in(i, "figure") {
			return ""
		}
		simple, all, colours, words, alike := e.Drawing[0], e.Drawing[1], e.Drawing[2], e.Drawing[3], e.Drawing[4]
		if simple < manyShapes || 2*simple < all || colours < someColours || words > fewWords || alike >= ofOneKind*simple {
			return ""
		}
		return fmt.Sprintf("is a drawing put together from %.0f simple shapes", simple)
	})
}

func oneOf(tag string, all ...string) bool { return slices.Contains(all, tag) }
