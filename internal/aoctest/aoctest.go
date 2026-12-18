// Package aoctest checks a day's solution against its example input.
package aoctest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/MorganR/advent-of-code-2026/internal/aoc"
)

// BasicInput is the public example input, relative to the day's directory,
// which is where `go test` runs a package's tests.
var BasicInput = filepath.Join("inputs", "basic.txt")

// CheckBasic runs solve on inputs/basic.txt and compares its printed answer
// with want. It skips the test while want or the example input is empty, so
// unsolved days don't fail.
func CheckBasic(t *testing.T, solve aoc.Solver, want string) {
	t.Helper()
	raw, err := os.ReadFile(BasicInput)
	if err != nil {
		t.Fatalf("reading example input: %v", err)
	}
	Check(t, solve, string(raw), want)
}

// Check runs solve on input and compares its printed answer with want. Use it
// for extra example cases. It skips the test while want or input is empty.
func Check(t *testing.T, solve aoc.Solver, input, want string) {
	t.Helper()
	input = aoc.Normalize(input)
	if input == "" {
		t.Skip("no example input yet")
	}
	if want == "" {
		t.Skip("no expected answer yet")
	}
	got, err := solve(input)
	if err != nil {
		t.Fatalf("got error %v, want %q", err, want)
	}
	if s := fmt.Sprint(got); s != want {
		t.Errorf("got %q, want %q", s, want)
	}
}
