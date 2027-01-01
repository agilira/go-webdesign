// rules.go: the rules, and what each says to do
//
// The measures behind button-padding, text-covered, content-hidden and the
// rules on room and shape begin from those of Impeccable (Copyright Paul
// Bakaus, Apache License 2.0), written anew and changed: see NOTICE.
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

type rule struct {
	id    string
	level Level
	fix   string
	check func(*judge, rule)
}

// rules in the order they are told, within a level.
var rules = []rule{
	{"script-error", Broken, "correct the script: what comes after the error does not run.", (*judge).scriptErrors},
	{"content-hidden", Broken, "show the text without waiting for a script: opacity 1 and visibility visible at rest, the animation only adding to it.", (*judge).contentHidden},
	{"image-missing", Broken, "give the picture a file that is there, or take it away.", images(imageMissing)},
	{"image-distorted", Broken, "set height: auto on the picture: a height attribute, or a row, stretches it. If it has to fill a box, object-fit: cover. Do not make the picture again.", images(imageDistorted)},
	{"image-cropped", Flaw, "if the tag has a height attribute, set height: auto. Otherwise make its box nearer to the picture's shape, only if what matters in it is not seen. Do not make the picture again.", images(imageCropped)},
	{"photo-faint", Flaw, "opacity: 1, or take the picture away: it is loaded, and nobody sees it.", (*judge).photoFaint},
	{"page-too-wide", Broken, "make it fit: max-width: 100% and box-sizing: border-box; columns of minmax(0, 1fr) in a grid; overflow-wrap: anywhere for a long word; overflow-x: auto around code or a table; overflow: clip on what holds an ornament.", (*judge).pageTooWide},
	{"text-cut", Broken, "let the box grow with its text: no fixed height or width, white-space: normal, overflow-wrap: break-word.", (*judge).textCut},
	{"menu-cut", Broken, "take overflow: hidden away from what it is in, or put it outside of that.", (*judge).menuCut},
	{"text-overlap", Broken, "give each text its own place: they are drawn in the same one.", (*judge).textOverlap},
	{"text-covered", Broken, "move the text or what is over it, so that all of it is seen.", (*judge).textCovered},
	{"low-contrast", Broken, darker, (*judge).lowContrast},
	{"button-padding", Broken, "set padding-inline: 16px on the element itself, where another rule may win, and no fixed width.", (*judge).buttonPadding},
	{"icon-off-centre", Broken, "centre the icon in its box: display: inline-flex; align-items: center; justify-content: center; padding: 0, and no margin or padding around the icon.", (*judge).iconOffCentre},
	{"box-padding", Flaw, "set padding on the element itself, where another rule may win: 16px, or more in a large box.", (*judge).boxPadding},
	{"text-at-edge", Flaw, "padding-inline: 20px on what holds the text, or on the body.", (*judge).textAtEdge},
	{"cards-at-edge", Flaw, "padding-inline: 20px and scroll-padding-inline: 20px on the row that scrolls.", (*judge).cardsAtEdge},
	{"title-adrift", Flaw, "margin-top on the title at least twice the room under it, or less room under it.", (*judge).titleAdrift},
	{"bars-overlap", Broken, "put both in one bar that stays, or give the second a top as large as the first is tall.", (*judge).barsOverlap},
	{"page-gap", Flaw, "take away the height or the margin that leaves it empty, or what is empty.", (*judge).pageGap},
	{"column-short", Flaw, "position: sticky; top: 24px; align-self: start on the short one, or move part of the tall one under both.", (*judge).columnShort},
	{"box-empty", Flaw, "put the picture it is for in it, or take it away.", (*judge).boxEmpty},
	{"title-skipped", Flaw, "", (*judge).titleSkipped},
	{"cards-nested", Flaw, "take away the border and the ground of the inner one: room, or one line over it, parts it enough.", (*judge).cardsNested},
	{"text-repeated", Flaw, "say it once, where it helps most.", (*judge).textRepeated},
	{"button-wraps", Flaw, "white-space: nowrap, and fewer words or more room for it.", (*judge).buttonWraps},
	{"field-uneven", Flaw, "give both the same height, or align-items: stretch on what holds them.", (*judge).fieldUneven},
	{"text-small", Flaw, "font-size: 14px, or 12px at the least.", (*judge).textSmall},
	{"line-long", Flaw, "max-width: 65ch on the text.", (*judge).lineLong},
	{"lines-tight", Flaw, "line-height: 1.5.", (*judge).linesTight},
	{"text-capitals", Flaw, "write it in small letters, with text-transform: none: capitals are for a few words.", (*judge).textCapitals},
	{"letters-apart", Flaw, "letter-spacing: normal. Letters are drawn apart in a few capitals, not in a text to be read.", (*judge).lettersApart},
	{"letters-close", Flaw, "letter-spacing: -0.02em at the most.", (*judge).lettersClose},
	{"text-justified", Flaw, "text-align: start, or hyphens: auto with the lang of the page.", (*judge).textJustified},
	{"title-too-large", Flaw, "a smaller font-size, or fewer words.", (*judge).titleTooLarge},
	{"sizes-flat", Flaw, "make each title at least 1.25 times as large as what is under it, or bolder.", (*judge).sizesFlat},
	{"off-system", Flaw, "use a value of the design system.", (*judge).offSystem},
	{"field-small", Flaw, "font-size: 16px on the field, or more.", (*judge).fieldSmall},
	{"zoom-barred", Flaw, `content="width=device-width, initial-scale=1", with no user-scalable and no maximum-scale.`, (*judge).zoomBarred},
	{"control-unseen", Flaw, "visibility: hidden beside opacity: 0 while it is not to be used, and visible when it is.", (*judge).controlUnseen},
	{"round-squashed", Flaw, "aspect-ratio: 1 and flex-shrink: 0 on it, with one of width and height; object-fit: cover on a picture.", (*judge).roundSquashed},
	{"image-unsized", Flaw, "", (*judge).imageUnsized},
	{"moves-endless", Flaw, "a button that stops it, and animation-play-state: paused when it is pointed at or holds the focus; or let it be still.", (*judge).movesEndless},
	{"moves-always", Flaw, "@media (prefers-reduced-motion: reduce) { *, ::before, ::after { animation-duration: 1ms !important; animation-iteration-count: 1 !important; transition-duration: 1ms !important } }", (*judge).movesAlways},
	{"moves-layout", Advice, "move it by transform, or change its colour, its shadow or its opacity: what is around it stays still.", (*judge).movesLayout},
	{"moves-slow", Advice, "150 to 200 ms, with no delay.", (*judge).movesSlow},
	{"moves-late", Advice, "ease-out: what answers begins at once.", (*judge).movesLate},
	{"moves-all", Advice, "name what changes, as in transition-property: color, background-color, transform.", (*judge).movesAll},
	{"side-line", Advice, "take the line away: a ground of its own, or a thin line all around, parts the box enough, and a word or an icon says what it is.", (*judge).sideLine},
	{"edge-twice", Advice, "keep one: the thin line, or the shadow.", (*judge).edgeTwice},
	{"shadow-hard", Advice, "a soft shadow, as 0 1px 3px rgb(0 0 0 / 0.15), or a thin line around it.", (*judge).shadowHard},
	{"colour-glow", Advice, "take it away: a plain ground, and a grey shadow where a box has to stand out.", (*judge).colourGlow},
	{"ground-pattern", Advice, "a plain ground, or a photo that says something.", (*judge).groundPattern},
	{"shape-torn", Advice, "clip-path: none, or a picture with that shape in it.", (*judge).shapeTorn},
	{"colours-worn", Advice, "a colour that comes from what the page is about, and one alone.", (*judge).coloursWorn},
	{"palette-cream", Advice, "change at least one of the three for what comes from what the page is about.", (*judge).paletteCream},
	{"font-worn", Advice, "a font with a voice of its own, fit for what the page is about.", (*judge).fontWorn},
	{"letters-shaded", Advice, "one colour for the letters; what matters stands out by its size or its weight.", (*judge).lettersShaded},
	{"title-dressed", Advice, "write the title all in one way: its words say what matters.", (*judge).titleDressed},
	{"label-over-title", Advice, "take the label away; if its words matter, put them in the title or in the text.", (*judge).labelOverTitle},
	{"titles-numbered", Advice, "take the numbers away; if they are steps, one after the other, make them an ol.", (*judge).titlesNumbered},
	{"emoji-icons", Advice, "an svg icon of one set, or no icon.", (*judge).emojiIcons},
	{"words-dotted", Advice, "say it in a sentence, or make it a list.", (*judge).wordsDotted},
	{"signs-in-row", Advice, "write the number, as 4.8 of 5, if it is true.", (*judge).signsInRow},
	{"icon-tiles", Advice, "take the tiles away, or the icons: a title says what it is, and a photo shows it.", (*judge).iconTiles},
	{"drawing-shapes", Advice, "a photo, or no picture: simple shapes put together do not make a scene.", (*judge).drawingShapes},
	{"moves-bouncing", Advice, "ease-out, or cubic-bezier(0.2, 0, 0, 1): it stops where it is to.", (*judge).movesBouncing},
	{"moves-idle", Advice, "let it be still.", (*judge).movesIdle},
	{"target-small", Flaw, "display: inline-block; min-width: 24px; min-height: 24px, or set it further from the next.", (*judge).targetSmall},
}

// what to do for a picture put behind by a style
const (
	unstretched = "set background-size: cover."
	reshaped    = "make its box nearer to the picture's shape, only if what matters in it is not seen."
)

// what makes a text easier to read
const (
	darker  = "make the text darker."
	lighter = "make the text lighter."
	deeper  = "make what is behind the text darker, or the text dark."
	fuller  = "raise the opacity of the text, or of what holds it."
)

func (j *judge) scriptErrors(r rule) {
	told := slices.DeleteFunc(j.Errors, func(e string) bool { return strings.HasPrefix(e, "ResizeObserver loop") }) // the browser's own, and harmless
	for _, e := range told[:min(len(told), 6)] {
		j.found(r, hit{el: -1, words: e, what: "is an error of the page's scripts"})
	}
}

// contentHidden is for texts that wait for a script or a scroll that does
// not come: a third of the page, and more than a sentence.
func (j *judge) contentHidden(r rule) {
	if j.Hidden < 150 || j.Hidden*10 <= j.All*3 {
		return
	}
	j.found(r, hit{el: j.Veil, what: fmt.Sprintf("%d of the %d letters of the page are never shown: this is the first part that is not", j.Hidden, j.All)})
}

// pageTooWide tells the first element that goes past the window while what
// holds it does not, or else what is painted by one, or a text.
func (j *judge) pageTooWide(r rule) {
	if !j.Side || j.Wide <= j.Width+1 {
		return
	}
	el, by := j.wide()
	h := hit{el: el, what: fmt.Sprintf("the page is %.0f px wide in a window of %.0f, and one has to scroll sideways%s", j.Wide, j.Width, by)}
	if el >= 0 {
		h.words = j.Els[el].Words
	}
	j.found(r, h)
}

func (j *judge) wide() (el int, by string) {
	out := func(b box) bool { return b.right() > j.Width+1 }
	if j.Leftward {
		out = func(b box) bool { return b[0] < -1 }
	}
	if el := j.first(out); el >= 0 {
		return el, ": this goes past its side"
	}
	for i, e := range j.Els {
		if slices.ContainsFunc(e.Extras, func(x extra) bool { return out(x.box) }) && !j.holdsWide(i, "absolute") {
			return i, ": the ::before or ::after of this goes past its side"
		}
	}
	for _, t := range j.Texts {
		if slices.ContainsFunc(t.boxes, out) && !j.holdsWide(t.El, "static") {
			return t.El, ": the words of this go past its side"
		}
	}
	return -1, ""
}

// first is the first element that is out and that nothing holds: what it is
// in, when out too, comes before.
func (j *judge) first(out func(box) bool) int {
	return slices.IndexFunc(j.Els, func(e element) bool {
		return e.Parent >= 0 && out(e.box) && e.look.Place != "fixed" && !j.holdsWide(e.Parent, e.look.Place)
	})
}

// holdsWide says whether what is in el, or in what el is in, does not widen
// the page: it is cut there, or scrolls by itself.
func (j *judge) holdsWide(el int, place string) bool {
	for e := range j.laidIn(el, place) {
		if e.holds() {
			return true
		}
	}
	return false
}

// laidIn gives el and what it is in, but for what does not cut a thing placed
// so: what is static, for one absolute, and all but a frame for one fixed.
func (p *page) laidIn(el int, place string) iter.Seq[*element] {
	return func(yield func(*element) bool) {
		for x := range p.up(el) {
			e := &p.Els[x]
			if e.look.Frames == 0 && (place == "fixed" || place == "absolute" && e.look.Place == "static") {
				continue
			}
			if !yield(e) {
				return
			}
			place = e.look.Place
		}
	}
}

func (e element) holds() bool {
	return e.Tag != "body" && e.Tag != "html" && (e.look.FlowX != "visible" || e.look.Frames == 2 || e.look.Place == "fixed")
}
