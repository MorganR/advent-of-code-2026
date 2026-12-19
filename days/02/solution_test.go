package day02

import (
	"testing"

	"github.com/MorganR/advent-of-code-2026/internal/aoctest"
)

// Expected answers for inputs/basic.txt. Tests skip while these are empty.
const (
	wantPart1 = "16"
)

func TestPart1(t *testing.T) {
	aoctest.CheckBasic(t, Part1, wantPart1)
	aoctest.Check(t, Part1, "roygbv", "11")
	aoctest.Check(t, Part1, "vbgyor", "30")
	aoctest.Check(t, Part1, "vvvvvv", "35")
}

func TestPart2(t *testing.T) {
	aoctest.Check(t, Part2, "rybryb", "32")
	aoctest.Check(t, Part2, "vrvvbg", "33")
	aoctest.Check(t, Part2, "groovyyoyo", "55")
	aoctest.Check(t, Part2, "roygbvroygbvroygbv", "103")
}
