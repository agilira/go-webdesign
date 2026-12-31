# go-webdesign: Find what is wrong with a web page as it is drawn
### an AGILira library

go-webdesign looks at a page in the browser that shows it and says what anyone would see as a mistake, in words a small language model can act on: what, where in the file, and what to do. It needs no service, no Node and no browser of its own.

```
- "Book now" has 2 px on its left and 2 on its right between its words and its side (line 29, `<a class="cta" href="#book">`). Fix: set padding-inline: 16px on the element itself, where another rule may win, and no fixed width.
```

## What it finds

| Rule | |
|---|---|
| `script-error` | a script of the page that failed |
| `content-hidden` | text that waits for a script and never shows |
| `image-missing` `image-distorted` `image-cropped` | pictures that are not there, are stretched, or show less than half when no text is on them |
| `page-too-wide` | a page that scrolls sideways |
| `text-cut` `text-overlap` `text-covered` | text that does not fit, or shares its place |
| `menu-cut` `photo-faint` `column-short` | a menu cut by the card it opens from, a photo nobody sees under a veil, a page that opens on a title with nothing under it |
| `low-contrast` | text hard to read (WCAG 2.2) |
| `text-small` `line-long` `lines-tight` `text-capitals` | text tiring to read: too small, in lines too long or too close, a paragraph all in capitals |
| `box-padding` `text-at-edge` `cards-at-edge` `title-adrift` | words against the side of their box or of the window, a row of cards that begins at the very side, titles nearer to the text before them than to their own |
| `title-skipped` `cards-nested` `text-repeated` | an h4 right after an h2, a card in a card, one thing said three times in a card |
| `bars-overlap` `page-gap` `box-empty` | two bars that stay one over the other, a stretch of the page with nothing in it, a grey box where a picture was to be |
| `button-wraps` `field-uneven` | a button on two lines, a field and its button of two heights |
| `letters-apart` `letters-close` `text-justified` | letters too far from each other, or too near, and lines whose spaces are stretched |
| `title-too-large` `sizes-flat` | a long title that takes most of the window, titles as small as the text |
| `off-system` | a font, a colour, a size or a corner that is not of your design system, when `Options.System` tells it |
| `field-small` | a field that makes a phone draw nearer, and stay there |
| `control-unseen` `zoom-barred` | a closed menu that a finger and the Tab key still find, a page a phone may not make larger |
| `round-squashed` `image-unsized` | a round photo that became an oval, a photo that moves the page when it comes |
| `moves-endless` `moves-always` | words that go by with nothing to stop them, movement also for who asked for less |
| `moves-layout` `moves-slow` `moves-late` `moves-all` | advice on what answers a finger: by moving the page around it, late, or slowly |
| `side-line` `edge-twice` `shadow-hard` | advice on boxes: a coloured line down one side, a thin line and a wide shadow together, a shadow as of cut paper |
| `colour-glow` `ground-pattern` `shape-torn` | advice on what means nothing: light of a colour, squares, dots and stripes behind the words, a box cut to look torn |
| `colours-worn` `palette-cream` `font-worn` | advice on what most pages have: a shade from violet to blue or to pink, a cream ground with serifs and clay, the same few fonts |
| `letters-shaded` `title-dressed` `label-over-title` `titles-numbered` | advice on titles: letters filled with a shade, some words of them in italics or in a colour, a small label over them, 01 and 02 |
| `icon-tiles` `drawing-shapes` | advice on pictures: a row of icons each in its tile, a scene of circles and boxes that is no chart |
| `moves-bouncing` `moves-idle` | advice on what bounces, and on a dot that pulses for nothing |
| `emoji-icons` `words-dotted` `signs-in-row` | advice on signs: an emoji for an icon, words with dots between, stars with no number |
| `button-padding` `icon-off-centre` `target-small` | buttons without room, icons off their centre, controls too small to hit |

## Quick start

```go
// The file, with the place of each tag written on it: before anything else
// is put in the page.
marked := webdesign.Mark(file)

// In the browser: run webdesign.Script() before any script of the page. It is
// an expression whose value is a function. Call it once the pictures are there
// and the page was scrolled through, and take the string it gives.
measures := browse(marked, webdesign.Script())

report, err := webdesign.Check(measures, webdesign.Options{Source: file})
if err != nil {
	return err // errors.GetUserMessage says it to a person
}
fmt.Println(report) // "" when there is nothing to say
```

A page made to a design system is checked against it, when `Options` tells it. What is left out of it is not looked at:

```go
webdesign.Options{Source: file, System: webdesign.System{
	Fonts:   []string{"Source Serif 4"},
	Colors:  []string{"#1b1b1b", "#ffffff", "#b3412e"},
	Sizes:   []float64{14, 16, 20, 32}, // px
	Corners: []float64{8},              // px
}}
```

Who chooses the font of a page may leave out those `WornFonts` gives, before there is a page to check.

Pictures put behind by a style are measured too, once `await ready()`, which the function has, was called just before it: a page does not tell when they are there.

Some parts show only while they are passed by. Call `passing()`, which the same function has, at each stop of the scroll, and they are not taken for hidden.

It works in WebKit and in Chromium. The two draw letters a few pixels apart, and the rules allow for it.

## A page is not trusted

The script runs where the page does, and a page can answer in its place. Measures are data: their size and number are bounded, every number and index is checked, and a page that lies changes nothing but its own report. Words and tags of the page are cleaned, cut and put between quotes, apart from what to do, which always comes from the rules.

Findings of the level `Advice` are soft rules. They hold as the others do until the user asks for something else: then the user wins, and nothing is wrong. There is no switch to turn them off; the report says so to the model that reads it.

How a page moves is read in its styles. Those a browser does not let a page read, of another site or linked from a file opened as such, are left out, and so is one whose use cannot be told, as `::part()` of a component: `Report.Sealed` says so.

What was not looked at is said: elements past the first 5000, places there was no time for, findings past the first 40, text on a picture or a shade where it may be read or not. On a shade, a pattern, a glass or a photo, text is judged between the darkest and the palest there may be behind it, and is wrong when it cannot be read on either. What is left to be looked at is in `Report.Look`: the words, the line, the box in the page and the picture under them, for a screenshot of that place alone.

A text whose words, or letters, are each in an element of their own is judged as one, unless they are the items of a flex box or a grid: how long or close its lines are is not known then. Of lines each in a box of its own, only how long they are is told.

## Tests

`make test` draws two hundred pages, good and bad, in the browsers of the computer: Chrome, WebKitGTK on Linux, the system's WebKit on macOS. `make short` opens none.

## License

Apache License 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
