// check_label.go: what is put by a title, or in the place of a word, by habit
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
	"strings"
	"unicode"
)

const (
	aTitle       = 32 // px
	italicTitle  = 48 // px
	labelFont    = 16 // px
	labelShare   = 0.5
	labelLong    = 40   // letters
	labelWide    = 1.5  // times as wide as tall, a pill: a circle holds a face
	labelSpaced  = 0.06 // of the font
	pillTall     = 48   // px
	aStrong      = 600  // of weight
	labelOver    = 40   // px from its title
	numberBy     = 60   // px from its title
	someEmojis   = 2
	someDots     = 2
	someSigns    = 3
	starsBy      = 12 // px from the line of a number
	starsApart   = 3  // times as wide as they are tall, each with its room
	asAnEmoji    = '\ufe0f'
	emojiJoins   = '\u200d'
	spacedEnough = 1e-6
)

// tellTexts tells of the first text that is so, for all, when they are as
// many as least.
func (j *judge) tellTexts(r rule, least int, says func(t text, e element) string) {
	first, all := hit{el: -1}, 0
	for _, t := range j.Texts {
		e := j.Els[t.El]
		if t.Field || !e.met() {
			continue
		}
		what := says(t, e)
		if what == "" {
			continue
		}
		if all++; all == 1 {
			first = hit{el: t.El, words: t.Words, what: what}
		}
	}
	if all >= least {
		first.many = all
		j.found(r, first)
	}
}

// lettersShaded is for words cut out of a shade.
func (j *judge) lettersShaded(r rule) {
	j.tellTexts(r, 1, func(_ text, e element) string {
		if !j.shaded(e) {
			return ""
		}
		return "has letters filled with a shade"
	})
}

func (j *judge) shaded(e element) bool {
	return slices.ContainsFunc(j.painted(e.look.Shaded), func(g gradient) bool { return g.seen(1) })
}

// titleDressed is for a title of which some words are in italics, or in a
// colour of their own, and for a large one all in italics with serifs.
func (j *judge) titleDressed(r rule) {
	parts := map[int][]text{}
	for _, t := range j.Texts {
		if h := j.title(t.El); h >= 0 && says(t) {
			parts[h] = append(parts[h], t)
		}
	}
	j.tellTexts(r, 1, func(t text, e element) string {
		h := j.title(t.El)
		if h < 0 || t.size(e) < aTitle || !says(t) {
			return ""
		}
		if !slices.ContainsFunc(parts[h], func(x text) bool { return !j.Els[x.El].look.Italic }) {
			return e.slanted(t)
		}
		if figures(t.Words) > 0 { // a price, or how much less it is
			return ""
		}
		return j.dressed(t.El, parts[h])
	})
}

// slanted is what a title all of one kind is, when it is large and leans.
func (e element) slanted(t text) string {
	if !e.look.Italic || !e.look.serif() || t.size(e) < italicTitle {
		return ""
	}
	return "is a large title all in italics, with serifs"
}

func says(t text) bool { return t.Read && t.Letters >= 2 }

// dressed is how a part of a title is not as another of it, "" when it is,
// or when it is to be: a link, the name of a book or of a ship, some code.
func (j *judge) dressed(el int, all []text) string {
	part := j.Els[el].look
	coloured := hue(part.Ink) >= vivid
	if !part.Italic && !coloured || j.toBe(el) {
		return ""
	}
	for _, t := range all {
		rest := j.Els[t.El].look
		if part.Italic && !rest.Italic {
			return "is a part of a title in italics"
		}
		if coloured && farther([4]float64(part.Ink), [4]float64(rest.Ink)) {
			return "is a part of a title in a colour of its own"
		}
	}
	return ""
}

// toBe says whether some words are written otherwise by a rule.
func (j *judge) toBe(el int) bool {
	return j.pressed(el) >= 0 || slices.ContainsFunc([]string{"i", "cite", "dfn", "code", "kbd"}, func(tag string) bool { return j.in(el, tag) })
}

// pressed is the control something is in, -1 for none.
func (p *page) pressed(el int) int {
	for x := range p.up(el) {
		if p.Els[x].Control {
			return x
		}
	}
	return -1
}

// labelOverTitle is for a few words in small capitals, in a pill, or strong and
// in a colour, right over a large title.
func (j *judge) labelOverTitle(r rule) {
	titles, ink := j.titles(), j.mainInk()
	j.tellTexts(r, 1, func(t text, e element) string {
		if !j.isLabel(t, e, ink) {
			return ""
		}
		for _, h := range titles {
			font, b := h.size(j.Els[h.El]), around(t.boxes)
			by := h.boxes[0][1] - b.bottom()
			if font >= largeText && t.size(e) <= labelShare*font+0.05 && fits(-2, labelOver, by) && shares(b, around(h.boxes)) && hasLetter(h.Words) && j.together(t.El, h.El) {
				return "is a small label over the title " + quoted(clean(h.Words, maxWords))
			}
		}
		return ""
	})
}

// together says whether what a label is in, a section or a note, has a title
// in it too: what ends a section says nothing of the next one.
func (j *judge) together(label, title int) bool {
	for x := range j.up(label) {
		if oneOf(j.Els[x].Tag, "section", "article", "header", "footer", "figure", "li", "dl") {
			return j.within(title, x)
		}
	}
	return true
}

// mainInk is the colour of most letters of a page.
func (j *judge) mainInk() (most [4]float64) {
	all := map[[4]float64]int{}
	for _, t := range j.Texts {
		c := [4]float64(j.Els[t.El].look.Ink)
		if all[c] += t.Letters; all[c] > all[most] {
			most = c
		}
	}
	return most
}

func hasLetter(s string) bool { return strings.ContainsFunc(s, unicode.IsLetter) }

// titles are the texts of the titles.
func (j *judge) titles() (all []text) {
	for _, t := range j.Texts {
		if j.title(t.El) >= 0 && j.Els[t.El].met() {
			all = append(all, t)
		}
	}
	return all
}

// isLabel says whether a text is written as a label. One with a figure says
// when, or how many.
func (j *judge) isLabel(t text, e element, ink [4]float64) bool {
	font := t.size(e)
	if !fits(2, labelLong, float64(t.Letters)) || font > labelFont || !t.Read || j.title(t.El) >= 0 {
		return false
	}
	return (j.badged(t, e) || j.coloured(t, ink)) && figures(t.Words) == 0 && !j.leads(t)
}

// leads says whether a text is the way to a page, or where one is.
func (j *judge) leads(t text) bool {
	return strings.ContainsAny(t.Words, "/›»>") || j.pressed(t.El) >= 0 || j.in(t.El, "nav")
}

// badged says whether a text is in capitals set apart, or in a pill, with a dot
// by it or with none.
func (j *judge) badged(t text, e element) bool {
	return t.Capitals > 0 && e.spaced() >= labelSpaced-spacedEnough ||
		e.pill() || e.Parent >= 0 && j.Els[e.Parent].pill()
}

// coloured says whether a text is strong, in a colour that is not that of the
// page, and a line of its own: some code has colours, and so has a warning.
func (j *judge) coloured(t text, ink [4]float64) bool {
	e := j.Els[t.El]
	return hue(e.look.Ink) >= vivid && e.look.Weight >= aStrong && farther([4]float64(e.look.Ink), ink) &&
		!inline(e.look.Display) && !j.telling(t.El) && !j.in(t.El, "table")
}

func (e element) pill() bool {
	return e.stands() && e.look.Corner >= e.box[3]/2 && e.box[2] >= labelWide*e.box[3] && e.box[3] <= pillTall
}

// figures is how many there are in some words.
func figures(s string) (all int) {
	for _, r := range s {
		if unicode.Is(unicode.Nd, r) {
			all++
		}
	}
	return all
}

// titlesNumbered is for titles that each have a number, as 01 and 02, and are
// no list in order.
func (j *judge) titlesNumbered(r rule) {
	titles, met := j.titles(), map[rune]bool{}
	numbers := map[int]bool{}
	for _, t := range j.Texts {
		if n, ok := ordinal(t.Words); ok && !j.in(t.El, "ol") && !j.in(t.El, "table") && j.byTitle(t, titles) {
			met[n], numbers[t.El] = true, true
		}
	}
	if len(met) < 2 {
		return
	}
	j.tellTexts(r, 1, func(t text, _ element) string {
		if _, ok := ordinal(t.Words); !ok || !numbers[t.El] {
			return ""
		}
		return "is a number by a title, and says nothing"
	})
}

// ordinal is the number of a text as 01, or as 01 with a sign or a space after
// it, in the figures of any script.
func ordinal(s string) (n rune, ok bool) {
	all := []rune(strings.TrimSpace(s))
	if len(all) < 2 || !isZero(all[0]) || !unicode.Is(unicode.Nd, all[1]) || figures(s) != 2 {
		return 0, false
	}
	return all[1], len(all) == 2 || !unicode.IsLetter(all[2])
}

func isZero(r rune) bool { return unicode.Is(unicode.Nd, r) && !unicode.Is(unicode.Nd, r-1) }

// byTitle says whether a text is a title, or is right over one or before it.
func (j *judge) byTitle(t text, titles []text) bool {
	b := around(t.boxes)
	return slices.ContainsFunc(titles, func(h text) bool {
		x := around(h.boxes)
		over := shares(b, x) && fits(-2, numberBy, x[1]-b.bottom())
		return h.El == t.El || over || sideBySide(b, x)
	})
}

// emojiIcons is for emojis where icons were to be: alone by a title, or before
// the words of a button, of a title or of a line of a list.
func (j *judge) emojiIcons(r rule) {
	titles := j.titles()
	j.tellTexts(r, someEmojis, func(t text, _ element) string {
		alone, first := emojis(t.Words)
		if alone && j.byTitle(t, titles) || first && (j.pressed(t.El) >= 0 || j.title(t.El) >= 0 || j.in(t.El, "li")) {
			return "is an emoji in the place of an icon"
		}
		return ""
	})
}

// emojis says whether a text is of emojis alone, and whether it begins with
// one that words come after. A flag is a flag, a sign drawn as a letter a
// sign, and an emoji with a number how many chose it.
func emojis(s string) (alone, first bool) {
	all := []rune(s)
	if !emojiAt(all, 0) {
		return false, false
	}
	for i, r := range all {
		if !emojiAt(all, i) && r != asAnEmoji && r != emojiJoins {
			return false, hasLetter(s)
		}
	}
	return true, false
}

// drawnAlone are the signs older than emojis that are drawn as one with
// nothing that asks for it.
const drawnAlone = "⌚⌛⏩⏪⏫⏬⏰⏳◽◾☔☕♈♉♊♋♌♍♎♏♐♑♒♓♿⚓⚡⚪⚫⚽⚾⛄⛅⛎⛔⛪⛲⛳⛵⛺⛽✅✊✋✨❌❎❓❔❕❗➕➖➗➰➿⬛⬜⭐⭕"

func emojiAt(all []rune, i int) bool {
	return i < len(all) && (all[i] >= 0x1f300 && all[i] <= 0x1faff || strings.ContainsRune(drawnAlone, all[i]) || i+1 < len(all) && all[i+1] == asAnEmoji)
}

// wordsDotted is for lines of words with a dot between each: one is a line,
// more are a habit. With a figure it says when, or how large.
func (j *judge) wordsDotted(r rule) {
	j.tellTexts(r, someDots, func(t text, _ element) string {
		if strings.Count(t.Words, " · ")+strings.Count(t.Words, " • ") < someDots || figures(t.Words) > 0 {
			return ""
		}
		return "strings words together with dots"
	})
}

// signsInRow is for stars in the place of a number, with none by them: in one
// text, or each in its own.
func (j *judge) signsInRow(r rule) {
	rows, numbers := j.rowsOfStars(), j.numbers()
	told := map[lineup]bool{}
	j.tellTexts(r, 1, func(t text, _ element) string {
		in := j.rowOf(t)
		x := rows[in]
		if stars(t.Words) == 0 || told[in] || x.n < someSigns || x.box[2] > float64(starsApart*x.n)*x.box[3] || j.starsOfUse(t.El) || byNumber(x.box, numbers) {
			return ""
		}
		told[in] = true
		return fmt.Sprintf("is a row of %d stars, in the place of a number", x.n)
	})
}

// lineup is where some stars are: what holds them, and how far down.
type lineup struct{ el, down int }

type starred struct {
	n   int
	box box
}

func (j *judge) rowOf(t text) lineup {
	if t.Letters == 1 {
		return lineup{j.Els[t.El].Parent, int(math.Round(t.boxes[0][1]))}
	}
	return lineup{t.El, 0}
}

func (j *judge) rowsOfStars() map[lineup]starred {
	all := map[lineup]starred{}
	for _, t := range j.Texts {
		if n := stars(t.Words); n > 0 {
			in, b := j.rowOf(t), around(t.boxes)
			if x, met := all[in]; met {
				n, b = n+x.n, around([]box{b, x.box})
			}
			all[in] = starred{n, b}
		}
	}
	return all
}

// starsOfUse says whether stars are of a name, in a title, or are what a
// control is for.
func (j *judge) starsOfUse(el int) bool {
	return j.title(el) >= 0 || j.pressed(el) >= 0 || j.in(el, "label")
}

// stars is how many there are in a text made of them alone.
func stars(s string) (n int) {
	for _, r := range s {
		switch {
		case strings.ContainsRune("★☆⯨⯪⭐🌟✩✪✫✬✭✮✯✰", r):
			n++
		case !unicode.IsSpace(r) && r != asAnEmoji:
			return 0
		}
	}
	return n
}

// numbers are where the texts with a figure are.
func (j *judge) numbers() (all []box) {
	for _, t := range j.Texts {
		if figures(t.Words) > 0 {
			all = append(all, around(t.boxes))
		}
	}
	return all
}

// byNumber says whether a box has a number beside it, or right over or under.
func byNumber(b box, numbers []box) bool {
	return slices.ContainsFunc(numbers, func(at box) bool {
		return sideBySide(b, at) || shares(b, at) && max(at[1]-b.bottom(), b[1]-at.bottom()) <= starsBy
	})
}
