// system_test.go: a page and what it is to be made of
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/agilira/go-errors"
)

var ours = System{Fonts: []string{"Source Serif 4"}, Colors: []string{"#112233", "#ffffff"}, Sizes: []float64{16, 24}, Corners: []float64{8}}

func TestSystem(t *testing.T) {
	for name, x := range map[string]struct {
		look styled
		say  string
	}{
		"all of it":              {styled{}, ""},
		"another font":           {styled{"ff": "Arial"}, `is written in Arial, which is not of the design system`},
		"a font written its way": {styled{"ff": `"source  serif 4"`}, ""},
		"a font of icons":        {styled{"ff": "Material Symbols Outlined"}, ""},
		"a font not told":        {styled{"ff": ""}, ""},
		"another size":           {styled{"f": 17}, "has letters of 17 px"},
		"nearly a size":          {styled{"f": 16.5}, ""},
		"another ink":            {styled{"c": []float64{17, 34, 58, 1}}, "its letters are #11223a"},
		"nearly an ink":          {styled{"c": []float64{17, 34, 57, 1}}, ""},
		"an ink seen through":    {styled{"c": []float64{17, 34, 51, 0.6}}, ""},
		"an ink that is a shade": {styled{"c": []float64{200, 0, 0, 1}, "h": true}, ""},
		"another ground":         {styled{"b": []float64{200, 0, 0, 1}}, "its ground is #c80000"},
		"another border":         {styled{"bc": []float64{200, 0, 0, 1}}, "its border is #c80000"},
		"other corners":          {styled{"rad": 12}, "has corners of 12 px"},
		"nearly a pill":          {styled{"rad": 48}, "has corners of 48 px"},
		"a font of the builder":  {styled{"ff": "__Source_Serif_4_a1b2c3"}, ""},
		"a font of all weights":  {styled{"ff": "Source Serif 4 Variable"}, ""},
		"the font of code":       {styled{"ff": "monospace", "f": 13}, ""},
		"a note":                 {styled{"f": 13.3, "a": true}, ""},
		"a grey":                 {styled{"bc": grey(118)}, "use one of its colours: #112233, #ffffff"},
		"nearly white":           {styled{"b": grey(240)}, "use #ffffff, the nearest there is"},
		"no corners":             {styled{"rad": 0}, ""},
		"nothing of a ground":    {styled{"b": []float64{200, 0, 0, 0.04}}, ""},
		"a pill":                 {styled{"rad": 99}, ""},
		"not seen":               {styled{"s": true, "b": []float64{200, 0, 0, 1}, "f": 90}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			p := newPage()
			b := at{0, 0, 300, 100}
			p.text(p.el(0, "p", b, styled{"c": []float64{17, 34, 51, 1}, "ff": "Source Serif 4", "rad": 8}, x.look), "Bread", b)
			r, err := Check(p.data(t), Options{System: ours})
			if err != nil {
				t.Fatal(err)
			}
			f := said(r, "off-system")
			if (f != nil) != (x.say != "") || f != nil && !strings.Contains(f.String(), x.say) {
				t.Errorf("want %q\n%s", x.say, r)
			}
			if f := said(p.check(t), "off-system"); f != nil {
				t.Errorf("with no system: %s", f)
			}
		})
	}
}

// Each value is told once, wherever it is.
func TestSystemToldOnce(t *testing.T) {
	p := newPage()
	for i := range 5 {
		b := at{0, 100 * float64(i), 300, 50}
		p.text(p.el(0, []string{"p", "h2"}[i%2], b, styled{"f": 19}), "Bread", b)
	}
	r, err := Check(p.data(t), Options{System: System{Sizes: []float64{16, 24}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 1 || !strings.Contains(r.Findings[0].Fix, "font-size: 16px") {
		t.Error(r)
	}
}

// An element is told of for each value it has of its own.
func TestSystemToldOfEach(t *testing.T) {
	p := newPage()
	b := at{0, 0, 300, 50}
	p.text(p.el(0, "p", b, styled{"f": 19, "ff": "Arial", "rad": 3, "b": grey(200)}, is{"r": 1}), "Bread", b)
	r, err := Check(p.data(t), Options{Source: []byte("<p></p>"), System: ours})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 5 { // and its ink
		t.Error(r)
	}
}

// What is in a round box is less round, by as much as it is far from its
// nearest side, whichever that is.
func TestSystemCornersInCorners(t *testing.T) {
	for name, b := range map[string]at{
		"at the left":   {106, 106, 100, 60},
		"at the right":  {294, 106, 100, 60},
		"in the middle": {200, 106, 100, 60},
		"at the bottom": {200, 134, 100, 60},
	} {
		for r, want := range map[float64]bool{2: false, 3: false, 5: true, 8: false} {
			p := newPage()
			p.el(p.el(0, "div", at{100, 100, 300, 100}, styled{"rad": 8, "b": white}), "p", b, styled{"rad": r, "b": white})
			rep, err := Check(p.data(t), Options{System: ours})
			if err != nil {
				t.Fatal(err)
			}
			if got := said(rep, "off-system") != nil; got != want {
				t.Errorf("%s, %v px: %v, want %v", name, r, got, want)
			}
		}
	}
}

func TestSystemOfCode(t *testing.T) {
	p := newPage()
	b := at{0, 0, 300, 100}
	p.text(p.el(p.el(0, "pre", b), "span", b, styled{"c": []float64{200, 0, 0, 1}, "ff": "Source Serif 4"}), "func", b)
	r, err := Check(p.data(t), Options{System: ours})
	if err != nil || said(r, "off-system") != nil {
		t.Error(r, err)
	}
}

func TestSystemOfTheComputer(t *testing.T) {
	p := newPage()
	b := at{0, 0, 300, 100}
	p.text(p.el(0, "p", b, styled{"ff": "-apple-system"}), "Bread", b)
	if r, err := Check(p.data(t), Options{System: System{Fonts: []string{"system-ui, sans-serif"}}}); err != nil || said(r, "off-system") != nil {
		t.Error(r, err)
	}
}

func TestInvalidSystem(t *testing.T) {
	bad := []System{{Fonts: []string{""}}, {Fonts: []string{"\xff"}}, {Fonts: []string{" , serif"}}, {Sizes: []float64{16, math.NaN()}}, {Sizes: []float64{0}}, {Sizes: []float64{math.Inf(1)}}, {Corners: []float64{-1}}, {Corners: []float64{math.NaN()}}}
	for _, c := range []string{"", "red", "#fff", "112233", "#11223g", "#11223344"} {
		bad = append(bad, System{Colors: []string{c}})
	}
	for _, s := range bad {
		if _, err := Check(newPage().data(t), Options{System: s}); !errors.HasCode(err, ErrInvalidSystem) {
			t.Errorf("%v is taken: %v", s, err)
		}
	}
}

// Many pictures under many texts take no more than many of each.
func TestManyPhotosUnderTexts(t *testing.T) {
	p := newPage()
	b := at{0, 0, 300, 100}
	under := []int{}
	for i := range 4000 {
		e := p.el(0, "img", b, is{"w": "a"})
		p.pictures = append(p.pictures, is{"e": e, "w": 300, "h": 100, "bw": 300, "bh": 100})
		if i < 39 {
			under = append(under, e)
		}
	}
	for range 1400 {
		p.text(0, "Bread", b, is{"u": [][]int{under, under, under}})
	}
	data, began := p.data(t), time.Now()
	_, err := Check(data, Options{})
	if took := time.Since(began); err != nil || took > 3*time.Second {
		t.Error(took, err)
	}
}
