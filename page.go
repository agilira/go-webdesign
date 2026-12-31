// page.go: the measures of a page, read as if it were hostile
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"bytes"
	_ "embed"
	"encoding/json"
	stderrors "errors"
	"iter"
	"math"
	"slices"

	"github.com/agilira/go-errors"
)

//go:embed measure.js
var measureJS string

// Script is the JavaScript that measures: an expression, to be run before
// any script of the page, whose value is a function. Called once the page is
// ready, it gives the measures Check reads.
func Script() string { return measureJS }

// MaxMeasures bounds the bytes of measures read. A page of 5000 elements,
// as many as are looked at, takes from a quarter of it to nearly all: what
// thousands have in common, as a shadow, is listed once.
const MaxMeasures = 2 << 20

const (
	maxEls    = 5000
	maxTexts  = 1500
	maxBoxes  = 20 // of a text
	maxNumber = 1e7
	maxSaid   = 1200 // bytes of what is said in one place: measure.js gives fewer
	maxDeep   = 40   // elements told at a point: past it there may be more
)

type box [4]float64 // left, top, width, height, in the page

func (b box) right() float64  { return b[0] + b[2] }
func (b box) bottom() float64 { return b[1] + b[3] }
func (b box) has(x, y float64) bool {
	return x >= b[0] && x <= b.right() && y >= b[1] && y <= b.bottom()
}
func (b box) midX() float64 { return b[0] + b[2]/2 }
func (b box) midY() float64 { return b[1] + b[3]/2 }

type look struct {
	Ink        []float64 `json:"c"`
	Ground     []float64 `json:"b"`
	Opacity    float64   `json:"o"`
	Font       float64   `json:"f"`
	Weight     float64   `json:"w"`
	LineHeight float64   `json:"l"` // px, 0 when it is the font's own
	Display    string    `json:"d"`
	Place      string    `json:"p"`
	FlowX      string    `json:"x"`
	FlowY      string    `json:"y"`
	Fit        string    `json:"j"`
	Border     []float64 `json:"n"`
	Image      bool      `json:"i"`
	Shades     shades    `json:"q"` // its shades, in front first, each by the colours it goes through; nil when not told
	Photo      bool      `json:"u"` // a picture is under them
	Part       bool      `json:"z"` // Image is not on all of it
	Glass      bool      `json:"v"` // what is behind it is seen through, not as it is
	Mixed      bool      `json:"m"`
	Frames     int       `json:"r"` // 1 when what is absolute in it is laid in it, 2 when also cut
	OwnInk     bool      `json:"h"`
	Dots       bool      `json:"e"`
	Clipped    bool      `json:"k"`
	Shut       bool      `json:"g"` // clipped to nothing
	Raised     bool      `json:"a"` // a note, or the like, beside larger letters
	Moved      bool      `json:"t"`
	Unshown    bool      `json:"s"` // by its visibility
	Dashed     bool      `json:"dash"`
	Spaced     float64   `json:"ls"` // px put between letters
	Family     string    `json:"ff"`
	Corner     float64   `json:"rad"` // px, of the roundest
	Edge       []float64 `json:"bc"`  // the colour of its border
	Oval       bool      `json:"ov"`  // round by half of its size, whatever that is
	Strong     []float64 `json:"es"`  // the colour of its thickest border
	Cast       int       `json:"sh"`  // the place in Casts of its shadows, as Laid
	LetterCast int       `json:"ts"`  // of those of its letters
	Serif      bool      `json:"rf"`  // it says its font has serifs
	Italic     bool      `json:"it"`
	Shaded     int       `json:"gt"` // as Laid, of the gradients its letters are filled with
	Blur       float64   `json:"bl"` // px
	Laid       int       `json:"gr"` // the place in Laid of the gradients behind it, from 1, 0 for none

	casts, letters []cast
}

// cast is a shadow.
type cast struct {
	At     []float64 `json:"d"` // px: to the right, down, how soft, how much larger
	Inside bool      `json:"i"`
	Colour []float64 `json:"c"`
}

func (c cast) valid() bool {
	return len(c.At) == 4 && fits(-maxNumber, maxNumber, c.At...) && c.At[2] >= 0 && isColour(c.Colour)
}

// gradient is one as it is written, and laid.
type gradient struct {
	Kind    int         `json:"k"` // 1 along a line, 2 from a point, 3 around it
	Again   bool        `json:"a"` // it goes on by itself
	Colours [][]float64 `json:"q"`
	End     float64     `json:"e"` // px of its farthest colour, 0 when not in px
	Hair    float64     `json:"h"` // px of its nearest
	Tile    []float64   `json:"t"` // px, when it is laid again both ways
}

func (g gradient) valid() bool {
	return len(g.Colours) > 0 && len(g.Colours) <= 10 && !slices.ContainsFunc(g.Colours, func(c []float64) bool { return !isColour(c) }) &&
		fits(0, maxNumber, g.End, g.Hair) && (g.Tile == nil || len(g.Tile) == 2 && fits(0, maxNumber, g.Tile...))
}

type element struct {
	Tag      string      `json:"t"`
	Parent   int         `json:"p"`
	At       int         `json:"r"`
	RawBox   []float64   `json:"b"`
	Style    int         `json:"s"`
	Control  bool        `json:"k"`
	Sentence bool        `json:"i"`
	Writes   bool        `json:"f"` // a field one writes in, or chooses from
	Lines    bool        `json:"n"` // it is written on more lines
	Off      bool        `json:"x"`
	Moving   bool        `json:"a"`
	Extras   list[extra] `json:"g"` // its ::before and ::after
	Ornament bool        `json:"o"`
	Words    string      `json:"w"`
	Layer    int         `json:"y"` // it opens over the page: 1 a menu, 2 a dialog
	Motion   int         `json:"m"` // its place in Motions, from 1, 0 for none
	Reached  bool        `json:"h"` // a control not seen that a key and a finger find
	Answers  bool        `json:"v"` // not seen until it is pointed at, or holds the focus
	Square   bool        `json:"c"` // as wide as tall by its style
	State    bool        `json:"l"` // its colour says how things are: a warning, the page one is on
	Drawing  []float64   `json:"d"` // of a large drawing: its simple shapes, all of them, their colours, its words, those of the kind there is most of
	Size     []float64   `json:"z"` // px, as it is laid, of what moves
	Outline  [][]float64 `json:"u"` // the points it is cut along, when many, in hundredths of its box

	box    box
	look   *look
	mixed  bool    // Mixed, or in what is
	kids   []int   // those right in it
	faded  float64 // its opacity, and that of all it is in
	last   int     // of those in it, once they are in order
	order  int
	floats bool  // stays in its place as the page scrolls, or moves
	moving bool  // or is in what moves
	base   *look // the first ground around it, nil for none
	behind bool  // a text is over it
	set    settled
}

// extra is a ::before or an ::after laid out by itself.
type extra struct {
	RawBox  []float64 `json:"b"`
	Paints  int       `json:"p"` // 1 when it hides what is under it
	Tint    int       `json:"q"` // its colours, in Tints, -1 when not told
	Laid    int       `json:"l"` // the place of its gradients, as that of a look
	Blur    float64   `json:"f"` // px
	Opacity float64   `json:"o"`
	Ground  []float64 `json:"c"` // when it is blurred

	box    box
	shades shades
}

// shades are the colours of what lies one over the other, in front first:
// of each those it goes through.
type shades [][][]float64

func (s shades) valid() bool {
	for _, one := range s {
		if len(one) == 0 || len(one) > 10 || slices.ContainsFunc(one, func(c []float64) bool { return !isColour(c) }) {
			return false
		}
	}
	return len(s) <= 6
}

// tones are the darker and the lighter colour of the picture under a text.
type tones struct {
	El      int         `json:"e"`
	Colours [][]float64 `json:"q"`
}

type text struct {
	El       int             `json:"e"`
	Words    string          `json:"w"`
	Letters  int             `json:"n"`
	Read     bool            `json:"l"` // letters or figures, not a sign
	Field    bool            `json:"f"`
	Capitals int             `json:"k"` // how many, when no letter is small
	Rows     int             `json:"r"` // its lines, 0 for one
	Longest  int             `json:"m"` // letters the longest of them holds
	Wide     bool            `json:"s"` // most letters are as wide as tall
	Script   int             `json:"c"`
	Written  int             `json:"j"` // when justified by its spaces alone, 1 and the lines that end as written; 0 when not
	Tall     bool            `json:"v"` // most of it is capitals and figures
	Grown    float64         `json:"z"` // times as large as written, 0 for as large
	Stacked  bool            `json:"h"` // the first of lines each in a box of its own
	Block    int             `json:"g"` // what holds it and those it is one text with, of which it is the first, 0 for none
	Together int             `json:"a"` // letters of them all
	RawBox   list[[]float64] `json:"b"`
	Under    list[[]int]     `json:"u"` // what is at its middle, and near its ends, the first in front
	Tones    *tones          `json:"o"`

	boxes  []box
	bottom float64 // of the lowest
}

type pair struct {
	A     int   `json:"a"`
	B     int   `json:"b"`
	Under []int `json:"u"`
}

type picture struct {
	El      int     `json:"e"`
	Width   float64 `json:"w"`
	Height  float64 `json:"h"`
	BoxW    float64 `json:"bw"`
	BoxH    float64 `json:"bh"`
	Ground  string  `json:"g"` // for one put behind by a style, how it fills its box
	Name    string  `json:"n"`
	State   int     `json:"q"` // 0 there, 1 missing, 2 on its way
	Vector  bool    `json:"v"`
	Unsized int     `json:"r"` // when it takes no room until it comes, what it moves is in this, from 1; 0 when it does

	fit string
}

type icon struct {
	El     int       `json:"e"`
	Host   int       `json:"h"`
	Drawn  []float64 `json:"d"`
	Middle []float64 `json:"m"` // of its weight
}

// motion is how an element changes, and how it moves by itself.
type motion struct {
	Eases list[ease]   `json:"t"`
	Plays list[course] `json:"a"`
}

// ease is how what a style names changes, when it does.
type ease struct {
	Of      string    `json:"p"`
	Takes   float64   `json:"d"` // ms, its wait too
	Curve   []float64 `json:"e"` // nil for steps, and the like
	Answers []string  `json:"a"` // what changes so when it is pointed at, pressed, or holds the focus
}

// course is an animation.
type course struct {
	Of    []string  `json:"p"` // what it changes
	Takes float64   `json:"d"` // ms, 0 when it goes by the scroll
	Times float64   `json:"n"` // 0 without end
	Curve []float64 `json:"e"`
	Far   float64   `json:"g"` // px it goes
	Comes bool      `json:"c"` // from nothing
	Stops bool      `json:"z"` // when it is pointed at, or holds the focus
}

// port is what a page says of its window, and the tag it says it in.
type port struct {
	At   int    `json:"r"`
	Says string `json:"c"`
}

type page struct {
	Width    float64              `json:"w"`
	Height   float64              `json:"h"`
	Wide     float64              `json:"wide"`
	Side     bool                 `json:"side"`
	Tints    []shades             `json:"tints"` // of the ::before and ::after
	Laid     list[list[gradient]] `json:"laid"`
	Casts    list[list[cast]]     `json:"casts"` // the shadows of boxes, and of letters
	Leftward bool                 `json:"rtl"`   // read from the right, it widens to the left
	Dark     bool                 `json:"dark"`  // what is under all of it is not white
	Left     int                  `json:"left"`
	Unseen   int                  `json:"unseen"`
	Untold   int                  `json:"untold"` // shades and shadows left out, past as many as are listed
	All      int                  `json:"all"`
	Hidden   int                  `json:"hidden"`
	Veil     int                  `json:"veil"`
	Styles   list[look]           `json:"styles"`
	Els      list[element]        `json:"els"`
	Texts    list[text]           `json:"texts"`
	Pairs    list[pair]           `json:"pairs"`
	Pictures list[picture]        `json:"pictures"`
	Icons    list[icon]           `json:"icons"`
	Errors   []string             `json:"errors"`
	Motions  list[motion]         `json:"motions"`
	Port     port                 `json:"port"`
	Calm     bool                 `json:"calm"`   // it moves less for who asked for it
	Sealed   bool                 `json:"sealed"` // a style of it could not be read
	Vague    bool                 `json:"vague"`  // what one of them is for could not be told
}

// list is read one by one, and left at the first past what is looked at of
// a page: "{}," is three bytes, and an element in memory hundreds.
type list[T any] []T

var errTooMany = stderrors.New("too many")

func (l *list[T]) UnmarshalJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	if t, err := d.Token(); err != nil || t != json.Delim('[') {
		return stderrors.New("not a list")
	}
	for d.More() {
		if len(*l) == maxEls {
			return errTooMany
		}
		var x T
		if err := d.Decode(&x); err != nil {
			return err
		}
		*l = append(*l, x)
	}
	return nil
}

func parse(data []byte) (*page, error) {
	if len(data) > MaxMeasures {
		return nil, tooLarge(len(data))
	}
	p := &page{Veil: -1}
	if err := json.Unmarshal(data, p); stderrors.Is(err, errTooMany) {
		return nil, tooLarge(len(data))
	} else if err != nil {
		return nil, errors.Wrap(err, ErrInvalidMeasures, "the measures of the page cannot be read").
			WithUserMessage("The page could not be checked.")
	}
	if len(p.Texts) > maxTexts {
		return nil, tooLarge(len(data))
	}
	p.cutWords()
	for _, check := range []func() error{p.checkWindow, p.checkStyles, p.checkMotions, p.checkEls, p.checkTexts, p.checkPictures} {
		if err := check(); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// cutWords leaves of what the page says as much as measure.js gives: rules may
// read it once for each element.
func (p *page) cutWords() {
	cut := func(all ...*string) {
		for _, s := range all {
			*s = (*s)[:min(len(*s), maxSaid)]
		}
	}
	for i := range p.Styles {
		s := &p.Styles[i]
		cut(&s.Family, &s.Display, &s.Place, &s.FlowX, &s.FlowY, &s.Fit)
	}
	for i := range p.Els {
		cut(&p.Els[i].Tag, &p.Els[i].Words)
	}
	for i := range p.Texts {
		cut(&p.Texts[i].Words)
	}
	for i := range p.Pictures {
		cut(&p.Pictures[i].Name)
	}
	for i := range p.Errors {
		cut(&p.Errors[i])
	}
}

func tooLarge(size int) error {
	return errors.New(ErrTooLarge, "the measures of the page are past what is read").
		WithContext("bytes", size).
		WithUserMessage("The page is too large to be checked.")
}

func fits(low, high float64, all ...float64) bool {
	for _, v := range all {
		if math.IsNaN(v) || v < low || v > high {
			return false
		}
	}
	return true
}

func (p *page) has(el int) bool { return el >= 0 && el < len(p.Els) }

func (p *page) hasAll(els []int) bool {
	for _, el := range els {
		if !p.has(el) {
			return false
		}
	}
	return true
}

func toBox(raw []float64) (b box, ok bool) {
	copy(b[:], raw)
	return b, len(raw) == 4 && fits(-maxNumber, maxNumber, raw...) && raw[2] >= 0 && raw[3] >= 0
}

func toBoxes(raw [][]float64) (all []box, ok bool) {
	for _, r := range raw {
		b, ok := toBox(r)
		if !ok {
			return nil, false
		}
		all = append(all, b)
	}
	return all, true
}

func (p *page) checkWindow() error {
	if !fits(1, maxNumber, p.Width, p.Height) || !fits(0, maxNumber, p.Wide, float64(p.Left), float64(p.Unseen), float64(p.Untold), float64(p.All), float64(p.Hidden)) || p.Veil < -1 || p.Veil >= len(p.Els) {
		return invalid("window", 0)
	}
	return nil
}

func isColour(c []float64) bool {
	return len(c) == 4 && fits(0, 255, c[:3]...) && fits(0, 1, c[3])
}

// bare gives a style with no border one of nothing.
func (s *look) bare() {
	if s.Border == nil {
		s.Border = make([]float64, 4)
	}
	if s.Edge == nil {
		s.Edge = make([]float64, 4)
	}
	if s.Strong == nil {
		s.Strong = s.Edge
	}
}

func (p *page) checkStyles() error {
	for i := range p.Styles {
		s := &p.Styles[i]
		s.bare()
		colours := isColour(s.Ink) && isColour(s.Ground) && isColour(s.Edge) && s.Shades.valid()
		if !colours || len(s.Border) != 4 || !fits(0, 1, s.Opacity) || !fits(0, maxNumber, append(s.Border, s.Font, s.Weight, s.LineHeight, s.Corner, math.Abs(s.Spaced))...) {
			return invalid("style", i)
		}
	}
	return p.checkDress()
}

const maxCasts = 6 // of an element, and gradients

// dressed is false for a style whose decorations cannot be.
func (s *look) dressed(laid, casts int) bool {
	return isColour(s.Strong) && fits(0, maxNumber, s.Blur) && fits(0, float64(laid), float64(s.Laid), float64(s.Shaded)) &&
		fits(0, float64(casts), float64(s.Cast), float64(s.LetterCast))
}

func (p *page) checkDress() error {
	if i := slices.IndexFunc(p.Casts, func(all list[cast]) bool {
		return len(all) > maxCasts || slices.ContainsFunc(all, func(c cast) bool { return !c.valid() })
	}); i >= 0 {
		return invalid("shadow", i)
	}
	for i := range p.Styles {
		s := &p.Styles[i]
		if !s.dressed(len(p.Laid), len(p.Casts)) {
			return invalid("style", i)
		}
		s.casts, s.letters = p.cast(s.Cast), p.cast(s.LetterCast)
	}
	if i := slices.IndexFunc(p.Laid, func(all list[gradient]) bool {
		return len(all) > maxCasts || slices.ContainsFunc(all, func(g gradient) bool { return !g.valid() })
	}); i >= 0 {
		return invalid("gradient", i)
	}
	return p.checkTints()
}

// cast are the shadows at a place of those of the page, from 1.
func (p *page) cast(at int) []cast {
	if at == 0 {
		return nil
	}
	return p.Casts[at-1]
}

func (p *page) checkTints() error {
	if i := slices.IndexFunc(p.Tints, func(s shades) bool { return !s.valid() }); i >= 0 {
		return invalid("tint", i)
	}
	return nil
}

func (p *page) checkMotions() error {
	if i := slices.IndexFunc(p.Motions, func(m motion) bool { return !m.valid() }); i >= 0 {
		return invalid("motion", i)
	}
	return nil
}

const (
	maxMotions = 8  // of an element
	maxChanges = 12 // things each changes
)

func (m motion) valid() bool {
	return len(m.Eases) <= maxMotions && len(m.Plays) <= maxMotions &&
		!slices.ContainsFunc(m.Eases, func(e ease) bool {
			return len(e.Answers) > maxChanges || !isCurve(e.Curve) || !fits(0, maxNumber, e.Takes)
		}) &&
		!slices.ContainsFunc(m.Plays, func(a course) bool {
			return len(a.Of) > maxChanges || !isCurve(a.Curve) || !fits(0, maxNumber, a.Takes, a.Times, a.Far)
		})
}

// isCurve is for the four numbers of a cubic-bezier, or none: it does not go
// back in time.
func isCurve(c []float64) bool {
	return len(c) == 0 || len(c) == 4 && fits(0, 1, c[0], c[2]) && fits(-maxNumber, maxNumber, c[1], c[3])
}

// checkEls wants every parent before what it holds: there is no circle to
// walk, and what comes down from it is there already.
func (p *page) checkEls() error {
	for i := range p.Els {
		e := &p.Els[i]
		if e.Parent < -1 || e.Parent >= i || e.Style < 0 || e.Style >= len(p.Styles) || !e.place(p) {
			return invalid("element", i)
		}
		e.look = &p.Styles[e.Style]
		e.inherit(p.Els[:i])
		p.settle(i)
		if e.Parent >= 0 {
			p.Els[e.Parent].kids = append(p.Els[e.Parent].kids, i)
		}
	}
	p.number()
	return nil
}

// place is false for an element that cannot be.
func (e *element) place(p *page) (ok bool) {
	e.box, ok = toBox(e.RawBox)
	return ok && e.Motion >= 0 && e.Motion <= len(p.Motions) && e.Tag != "" && e.Layer >= 0 && e.Layer <= aDialog && e.shaped() && e.checkExtras(p)
}

// inherit is what comes to an element from what it is in, there already.
func (e *element) inherit(before []element) {
	in := element{faded: 1}
	if e.Parent >= 0 {
		in = before[e.Parent]
		e.base = in.base
		if in.look.Image || in.look.Ground[3] > 0.9 {
			e.base = in.look
		}
	}
	e.faded = e.look.Opacity * in.faded
	e.mixed = e.look.Mixed || in.mixed
	e.moving = e.Moving || in.moving
	e.floats = e.look.Place == "fixed" || e.look.Place == "sticky" || e.Moving || in.floats
}

// up gives el and all it is in, from the inside out. Every walk goes by it:
// where it ends is said once.
func (p *page) up(el int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for el >= 0 && yield(el) {
			el = p.Els[el].Parent
		}
	}
}

// number gives elements the order of their file, all that one holds right
// after it: what is in what is then known without a walk.
func (p *page) number() {
	size, next := make([]int, len(p.Els)+1), make([]int, len(p.Els)+1) // the last is for those in none
	place := func(i int) int { return (p.Els[i].Parent + len(size)) % len(size) }
	for i := len(p.Els) - 1; i >= 0; i-- {
		size[i]++
		size[place(i)] += size[i]
	}
	for i := range p.Els {
		in, e := place(i), &p.Els[i]
		e.order, e.last = next[in], next[in]+size[i]-1
		next[in] += size[i]
		next[i] = e.order + 1
	}
}

const maxPoints = 60

func (e *element) shaped() bool {
	return (e.Drawing == nil || len(e.Drawing) == 5 && fits(0, maxNumber, e.Drawing...)) &&
		(e.Size == nil || len(e.Size) == 2 && fits(0, maxNumber, e.Size...)) && len(e.Outline) <= maxPoints && !slices.ContainsFunc(e.Outline, func(at []float64) bool { return len(at) != 2 || !fits(-maxNumber, maxNumber, at...) })
}

// valid is false for an extra that cannot be, but for its box.
func (x *extra) valid(p *page) bool {
	return x.Tint >= -1 && x.Tint < len(p.Tints) && x.Laid >= 0 && x.Laid <= len(p.Laid) && fits(0, maxNumber, x.Blur) && fits(0, 1, x.Opacity) && (x.Ground == nil || isColour(x.Ground))
}

func (e *element) checkExtras(p *page) bool {
	if len(e.Extras) > 2 {
		return false
	}
	for i := range e.Extras {
		x, ok := &e.Extras[i], false
		if x.box, ok = toBox(x.RawBox); !ok || !x.valid(p) {
			return false
		}
		if x.Tint >= 0 {
			x.shades = p.Tints[x.Tint]
		}
	}
	return true
}

func (t *tones) valid(p *page) bool {
	return t == nil || p.has(t.El) && len(t.Colours) == 2 && isColour(t.Colours[0]) && isColour(t.Colours[1])
}

func (p *page) checkText(t *text) bool {
	var ok bool
	t.boxes, ok = toBoxes(t.RawBox)
	if !ok || !p.hasAll([]int{t.El, t.Block}) || len(t.boxes) == 0 || len(t.boxes) > maxBoxes || len(t.Under) > 3 || !fits(0, maxNumber, float64(t.Letters), float64(t.Capitals), float64(t.Rows), float64(t.Longest), float64(t.Together), t.Grown) || !t.Tones.valid(p) {
		return false
	}
	t.bottom = around(t.boxes).bottom()
	return !slices.ContainsFunc(t.Under, func(under []int) bool { return !p.checkUnder(under, t.El) })
}

// checkUnder also keeps in mind what a text is over.
func (p *page) checkUnder(under []int, el int) bool {
	if len(under) > maxDeep || !p.hasAll(under) {
		return false
	}
	if at := slices.Index(under, el); at >= 0 {
		for _, x := range under[at:] {
			p.Els[x].behind = true
		}
	}
	return true
}

func (p *page) checkTexts() error {
	for i := range p.Texts {
		if !p.checkText(&p.Texts[i]) {
			return invalid("text", i)
		}
	}
	for i, x := range p.Pairs {
		if min(x.A, x.B) < 0 || max(x.A, x.B) >= len(p.Texts) || !p.hasAll(x.Under) {
			return invalid("pair", i)
		}
	}
	return nil
}

func (p *page) checkPictures() error {
	for i := range p.Pictures {
		x := &p.Pictures[i]
		if x.Ground == "" && p.has(x.El) {
			x.fit = p.Els[x.El].look.Fit
		} else {
			x.fit = x.Ground
		}
		if !p.has(x.El) || x.Unsized < 0 || x.Unsized > len(p.Els) || !fits(-maxNumber, maxNumber, x.Width, x.Height, x.BoxW, x.BoxH) {
			return invalid("picture", i)
		}
	}
	return p.checkIcons()
}

func (p *page) checkIcons() error {
	for i, x := range p.Icons {
		if _, ok := toBox(x.Drawn); !ok || !p.hasAll([]int{x.El, x.Host}) || len(x.Middle) != 2 || !fits(-maxNumber, maxNumber, x.Middle...) {
			return invalid("icon", i)
		}
	}
	return nil
}
