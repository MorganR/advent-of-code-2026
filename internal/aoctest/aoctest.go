// Package aoctest provides test helpers for days.
package aoctest

import (
	"fmt"
	"os"
	"testing"

	"github.com/MorganR/advent-of-code-2026/internal/aoc"
)

// CheckBasic checks solve's answer for inputs/basic.txt against want. It skips
// the test while want or the input is empty.
func CheckBasic(t *testing.T, solve aoc.Solver, want string) {
	t.Helper()
	// go test runs in the package's directory.
	raw, err := os.ReadFile("inputs/basic.txt")
	if err != nil {
		t.Fatalf("reading example input: %v", err)
	}
	Check(t, solve, string(raw), want)
}

// Check is CheckBasic for any input, such as an extra example.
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
