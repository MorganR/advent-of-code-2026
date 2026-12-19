// Package aoctest provides test helpers for days.
package aoctest

import (
	"fmt"
	"os"
	"testing"

	"github.com/MorganR/advent-of-code-2026/internal/aoc"
)

// Case is one example for CheckAll. Name defaults to Input; set it when Input
// is long or spans lines.
type Case struct {
	Name  string
	Input string
	Want  string
}

// CheckAll runs each case as a subtest, so a failure or skip in one case
// doesn't stop the others.
func CheckAll(t *testing.T, solve aoc.Solver, cases []Case) {
	t.Helper()
	for _, c := range cases {
		name := c.Name
		if name == "" {
			name = c.Input
		}
		t.Run(name, func(t *testing.T) {
			t.Helper()
			Check(t, solve, c.Input, c.Want)
		})
	}
}

// BasicInput returns the contents of inputs/basic.txt.
func BasicInput(t *testing.T) string {
	t.Helper()
	// go test runs in the package's directory.
	raw, err := os.ReadFile("inputs/basic.txt")
	if err != nil {
		t.Fatalf("reading example input: %v", err)
	}
	return string(raw)
}

// CheckBasic checks solve's answer for inputs/basic.txt against want. It skips
// the test while want or the input is empty.
func CheckBasic(t *testing.T, solve aoc.Solver, want string) {
	t.Helper()
	Check(t, solve, BasicInput(t), want)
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
