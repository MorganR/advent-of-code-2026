// Package aoc holds shared components for days and the CLI.
package aoc

import (
	"errors"
	"strings"
)

var ErrNotImplemented = errors.New("not implemented")

// Solver answers one part of a puzzle. The CLI prints answers with fmt, so any
// printable type works.
type Solver func(input string) (any, error)

type Day struct {
	Part1 Solver
	Part2 Solver
}

// Normalize converts Windows line endings and trims trailing newlines, so
// splitting on "\n" gives no empty last line.
func Normalize(raw string) string {
	return strings.TrimRight(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
}
