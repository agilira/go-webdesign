// errors.go: what can go wrong with measures
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

package webdesign

import "github.com/agilira/go-errors"

const (
	// ErrInvalidMeasures is for measures that are not those of measure.js:
	// a page may answer in its place.
	ErrInvalidMeasures errors.ErrorCode = "WEBDESIGN_INVALID_MEASURES"
	// ErrInvalidSystem is for a design system that is not written as it is to be.
	ErrInvalidSystem errors.ErrorCode = "WEBDESIGN_INVALID_SYSTEM"
	// ErrTooLarge is for measures past what is read of a page.
	ErrTooLarge errors.ErrorCode = "WEBDESIGN_TOO_LARGE"
)

func invalid(what string, at int) error {
	return errors.New(ErrInvalidMeasures, "the measures of the page make no sense").
		WithContext("what", what).WithContext("at", at).
		WithUserMessage("The page could not be checked.")
}
