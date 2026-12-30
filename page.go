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
// as many as are looked at, takes about a quarter of it.
const MaxMeasures = 2 << 20

const (
	maxEls    = 5000
	maxTexts  = 1500
	maxNumber = 1e7
	maxDeep   = 40 // elements told at a point: past it there may be more
)

type box [4]float64 // left, top, width, height, in the page

func (b box) right() float64  { return b[0] + b[2] }
func (b box) bottom() float64 { return b[1] + b[3] }
func (b box) midX() float64   { return b[0] + b[2]/2 }
func (b box) midY() float64   { return b[1] + b[3]/2 }

type look struct {
	Ink     []float64 `json:"c"`
	Ground  []float64 `json:"b"`
	Opacity float64   `json:"o"`
	Font    float64   `json:"f"`
	Weight  float64   `json:"w"`
	Display string    `json:"d"`
	Place   string    `json:"p"`
	FlowX   string    `json:"x"`
	FlowY   string    `json:"y"`
	Fit     string    `json:"j"`
	Border  []float64 `json:"n"`
	Image   bool      `json:"i"`
	Part    bool      `json:"z"` // Image is not on all of it
	Mixed   bool      `json:"m"`
	OwnInk  bool      `json:"h"`
	Dots    bool      `json:"e"`
	Clipped bool      `json:"k"`
	Moved   bool      `json:"t"`
}

type element struct {
	Tag      string          `json:"t"`
	Parent   int             `json:"p"`
	At       int             `json:"r"`
	RawBox   []float64       `json:"b"`
	Style    int             `json:"s"`
	Control  bool            `json:"k"`
	Sentence bool            `json:"i"`
	Off      bool            `json:"x"`
	Moving   bool            `json:"a"`
	Extras   list[[]float64] `json:"g"` // where its ::before and ::after are, and whether they paint
	Ornament bool            `json:"o"`
	Words    string          `json:"w"`

	box    box
	look   *look
	extras []box
	paints []box   // those that hide what is under them
	faded  float64 // its opacity, and that of all it is in
	last   int     // of those in it, once they are in order
	order  int
	floats bool  // stays in its place as the page scrolls, or moves
	moving bool  // or is in what moves
	base   *look // the first ground around it, nil for none
	behind bool  // a text is over it
}

type text struct {
	El      int             `json:"e"`
	Words   string          `json:"w"`
	Letters int             `json:"n"`
	Read    bool            `json:"l"` // letters or figures, not a sign
	Field   bool            `json:"f"`
	RawBox  list[[]float64] `json:"b"`
	Under   list[[]int]     `json:"u"` // what is at its middle, and near its ends, the first in front

	boxes []box
}

type pair struct {
	A     int   `json:"a"`
	B     int   `json:"b"`
	Under []int `json:"u"`
}

type picture struct {
	El     int     `json:"e"`
	Width  float64 `json:"w"`
	Height float64 `json:"h"`
	BoxW   float64 `json:"bw"`
	BoxH   float64 `json:"bh"`
	State  int     `json:"q"` // 0 there, 1 missing, 2 on its way
	Vector bool    `json:"v"`
}

type icon struct {
	El     int       `json:"e"`
	Host   int       `json:"h"`
	Drawn  []float64 `json:"d"`
	Middle []float64 `json:"m"` // of its weight
}

type page struct {
	Width    float64       `json:"w"`
	Height   float64       `json:"h"`
	Wide     float64       `json:"wide"`
	Side     bool          `json:"side"`
	Dark     bool          `json:"dark"` // what is under all of it is not white
	Left     int           `json:"left"`
	Unseen   int           `json:"unseen"`
	All      int           `json:"all"`
	Hidden   int           `json:"hidden"`
	Veil     int           `json:"veil"`
	Styles   list[look]    `json:"styles"`
	Els      list[element] `json:"els"`
	Texts    list[text]    `json:"texts"`
	Pairs    list[pair]    `json:"pairs"`
	Pictures list[picture] `json:"pictures"`
	Icons    list[icon]    `json:"icons"`
	Errors   []string      `json:"errors"`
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
	for _, check := range []func() error{p.checkWindow, p.checkStyles, p.checkEls, p.checkTexts, p.checkPictures} {
		if err := check(); err != nil {
			return nil, err
		}
	}
	return p, nil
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
	if !fits(1, maxNumber, p.Width, p.Height) || !fits(0, maxNumber, p.Wide, float64(p.Left), float64(p.Unseen), float64(p.All), float64(p.Hidden)) || p.Veil < -1 || p.Veil >= len(p.Els) {
		return invalid("window", 0)
	}
	return nil
}

func isColour(c []float64) bool {
	return len(c) == 4 && fits(0, 255, c[:3]...) && fits(0, 1, c[3])
}

func (p *page) checkStyles() error {
	for i := range p.Styles {
		s := &p.Styles[i]
		if s.Border == nil {
			s.Border = make([]float64, 4)
		}
		if !isColour(s.Ink) || !isColour(s.Ground) || len(s.Border) != 4 || !fits(0, 1, s.Opacity) || !fits(0, maxNumber, s.Font, s.Weight) || !fits(0, maxNumber, s.Border...) {
			return invalid("style", i)
		}
	}
	return nil
}

// checkEls wants every parent before what it holds: there is no circle to
// walk, and what comes down from it is there already.
func (p *page) checkEls() error {
	for i := range p.Els {
		e := &p.Els[i]
		var ok bool
		e.box, ok = toBox(e.RawBox)
		if !ok || !e.checkExtras() || e.Parent < -1 || e.Parent >= i || e.Style < 0 || e.Style >= len(p.Styles) || e.Tag == "" {
			return invalid("element", i)
		}
		e.look = &p.Styles[e.Style]
		e.inherit(p.Els[:i])
	}
	p.number()
	return nil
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
	e.moving = e.Moving || in.moving
	e.floats = e.look.Place == "fixed" || e.look.Place == "sticky" || e.Moving || in.floats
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

func (e *element) checkExtras() bool {
	for _, raw := range e.Extras {
		if len(raw) != 5 {
			return false
		}
		b, ok := toBox(raw[:4])
		if !ok {
			return false
		}
		e.extras = append(e.extras, b)
		if raw[4] != 0 {
			e.paints = append(e.paints, b)
		}
	}
	return true
}

func (p *page) checkText(t *text) bool {
	var ok bool
	t.boxes, ok = toBoxes(t.RawBox)
	if !ok || !p.has(t.El) || len(t.boxes) == 0 || len(t.Under) > 3 {
		return false
	}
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
	for i, x := range p.Pictures {
		if !p.has(x.El) || !fits(-maxNumber, maxNumber, x.Width, x.Height, x.BoxW, x.BoxH) {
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
