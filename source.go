// source.go: where in its file each element of a page is
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import (
	"bytes"
	"iter"
	"strconv"
	"strings"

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
	done, marks := 0, 0 // how much of page is in out
	for at, tag := range tags(page) {
		after := at + nameEnd(tag)
		out = append(out, page[done:after]...)
		out = append(strconv.AppendInt(append(out, markName...), int64(at), 10), '"')
		if done, marks = after, marks+1; marks == maxMarks {
			break
		}
	}
	return append(out, page[done:]...)
}

// tags gives the tags of a page that open something, and where each begins.
func tags(page []byte) iter.Seq2[int, []byte] {
	return func(yield func(int, []byte) bool) {
		z := html.NewTokenizer(bytes.NewReader(page))
		text := 0    // where a CDATA ends: the tokenizer knows of none
		open := true // whether one may still be closed further on
		for at := 0; ; {
			kind := z.Next()
			if kind == html.ErrorToken {
				return
			}
			raw := page[at : at+len(z.Raw())]
			if at >= text && open && isCDATA(kind, raw) {
				size := cdataEnd(page[at:])
				text, open = at+size, size > 0
			}
			if at >= text && opens(kind) && !yield(at, raw) {
				return
			}
			at += len(raw)
		}
	}
}

func opens(kind html.TokenType) bool {
	return kind == html.StartTagToken || kind == html.SelfClosingTagToken
}

// isCDATA is for what the tokenizer takes for a comment.
func isCDATA(kind html.TokenType, raw []byte) bool {
	return kind == html.CommentToken && bytes.HasPrefix(raw, []byte("<![CDATA["))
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

// tagsOf are the tags Mark marks, by the byte each begins at.
func tagsOf(page []byte) map[int][]byte {
	all := map[int][]byte{}
	for at, tag := range tags(page) {
		if all[at] = tag; len(all) == maxMarks {
			break
		}
	}
	return all
}

// isCalled says whether a tag is of a name.
func isCalled(tag []byte, name string) bool {
	return len(tag) > 1 && strings.EqualFold(string(tag[1:nameEnd(tag)]), name)
}
