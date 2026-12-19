package day01

import (
	"testing"

	"github.com/MorganR/advent-of-code-2026/internal/aoctest"
)

// Expected answers for inputs/basic.txt. Tests skip while these are empty.
const (
	wantPart1 = "186276"
	wantPart2 = "193050"
)

func TestPart1(t *testing.T) {
	aoctest.CheckBasic(t, Part1, wantPart1)
}

func TestPart2(t *testing.T) {
	aoctest.CheckBasic(t, Part2, wantPart2)
}
