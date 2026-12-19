package day03

import (
	"testing"

	"github.com/MorganR/advent-of-code-2026/internal/aoctest"
)

// Expected answers for inputs/basic.txt. Tests skip while these are empty.
const (
	wantPart1 = "5"
	wantPart2 = ""
)

func TestPart1(t *testing.T) {
	aoctest.CheckBasic(t, Part1, wantPart1)
	for _, tc := range []struct{ name, input, want string }{
		{"extra_trees", `#.###
.##.#
##.##
.#.#.
.##.#`, "1"},
		{"corner_overlap", `#..#
.##.
.##.
#..#`, "2"},
		{"nested", `#..#
.##.
.##.
#..#`, "2"},
		{"separate", `.##..
.##.#
.....
#.##.
..##.`, "2"},
		{"full", `#####
#####
#####
#####
#####`, "30"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			aoctest.Check(t, Part1, tc.input, tc.want)
		})
	}
}

func TestPart2(t *testing.T) {
	aoctest.CheckBasic(t, Part2, wantPart2)
}
