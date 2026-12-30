// source.go: where in its file each element of a page is
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"bytes"
	"strconv"

	"golang.org/x/net/html"
)

const (
	markName = ` data-wd-at="`
	maxMarks = 20000 // four times the elements looked at: past it a page only grows
	maxTag   = 200   // bytes of a tag shown
)

// Mark is page with, on each of its tags, the byte it begins at, so that
// what is measured is found again in its file. It is given the file as it
// is, before anything else is put in it.
func Mark(page []byte) []byte {
	if bytes.Contains(page, []byte("\x1b$")) { // ISO-2022-JP, whose letters look like tags
		return page
	}
	out := make([]byte, 0, len(page)+len(page)/4)
	z := html.NewTokenizer(bytes.NewReader(page))
	done := 0 // how much of page is in out
	text := 0 // where a CDATA ends: the tokenizer knows of none
	for at, marks := 0, 0; marks < maxMarks; {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		raw := z.Raw()
		size := len(raw)
		if kind == html.CommentToken && bytes.HasPrefix(raw, []byte("<![CDATA[")) {
			text = max(text, at+cdataEnd(page[at:]))
		}
		if at >= text && (kind == html.StartTagToken || kind == html.SelfClosingTagToken) {
			after := at + nameEnd(raw)
			out = append(out, page[done:after]...)
			out = append(strconv.AppendInt(append(out, markName...), int64(at), 10), '"')
			done = after
			marks++
		}
		at += size
	}
	return append(out, page[done:]...)
}

// cdataEnd is where a CDATA ends, 0 when nothing closes it: it is a comment
// then, up to its first >, and what follows are tags.
func cdataEnd(page []byte) int { return max(0, bytes.Index(page, []byte("]]>"))) }

// nameEnd is where the name of a tag ends, not by TagName, whose name may be
// longer than what is written.
func nameEnd(tag []byte) int {
	if end := bytes.IndexAny(tag, " \n\r\t\f/>"); end >= 0 {
		return end
	}
	return len(tag)
}

// tagAt is the tag that begins at a byte of src, when it is one called name:
// where it is comes from the page, and is only looked up.
func tagAt(src []byte, at int, name string) []byte {
	if at < 0 || at >= len(src) || src[at] != '<' {
		return nil
	}
	z := html.NewTokenizer(bytes.NewReader(src[at:]))
	z.SetMaxBuf(1 << 16)
	if kind := z.Next(); kind != html.StartTagToken && kind != html.SelfClosingTagToken {
		return nil
	}
	raw := len(z.Raw())
	if found, _ := z.TagName(); string(found) != name {
		return nil
	}
	return src[at : at+raw]
}
