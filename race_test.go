// race_test.go: known when races are looked for
//
// Copyright (c) 2026 AGILira - A. Giordano
// SPDX-License-Identifier: Apache-2.0

//go:build race

package webdesign

func init() { raced = true }
