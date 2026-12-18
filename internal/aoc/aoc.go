// Package aoc holds what the CLI and every day's solution share.
package aoc

import (
	"errors"
	"strings"
)

// ErrNotImplemented is what a part returns until it has been solved.
var ErrNotImplemented = errors.New("not implemented")

// Solver solves one part of a puzzle. The answer is printed with fmt, so it
// can be an int, a string, or anything else that prints as the answer.
type Solver func(input string) (any, error)

// Day is one puzzle's two parts.
type Day struct {
	Part1 Solver
	Part2 Solver
}

// Normalize prepares raw input for a solver: it drops trailing newlines, so
// that splitting on "\n" gives no empty last line. Windows line endings are
// converted to "\n".
func Normalize(raw string) string {
	return strings.TrimRight(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
}
