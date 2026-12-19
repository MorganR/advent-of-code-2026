package day02

import (
	"testing"

	"github.com/MorganR/advent-of-code-2026/internal/aoctest"
)

// Expected answers for inputs/basic.txt. Tests skip while these are empty.
const (
	wantPart1 = "16"
	wantPart2 = ""
)

func TestPart1(t *testing.T) {
	aoctest.CheckBasic(t, Part1, wantPart1)
	aoctest.Check(t, Part1, "roygbv", "11")
	aoctest.Check(t, Part1, "vbgyor", "30")
	aoctest.Check(t, Part1, "vvvvvv", "35")
}

func TestPart2(t *testing.T) {
	aoctest.CheckBasic(t, Part2, wantPart2)
}
