package day04

import (
	"fmt"
	"maps"
	"testing"

	"github.com/MorganR/advent-of-code-2026/internal/aoctest"
)

func TestBasePatternIndices(t *testing.T) {
	for _, tc := range []struct {
		inSize int
		inIxs  []int
		want   map[int]struct{}
	}{
		{1, []int{1, 3}, map[int]struct{}{0: {}}},
		{2, []int{1, 3}, map[int]struct{}{1: {}}},
		{3, []int{0, 1, 5}, map[int]struct{}{0: {}, 1: {}, 2: {}}},
	} {
		t.Run(fmt.Sprintf("%v:%v", tc.inSize, tc.inIxs), func(t *testing.T) {
			got := basePatternIndices(tc.inSize, tc.inIxs)
			if !maps.Equal(tc.want, got) {
				t.Errorf("Wrong indices, want: %v, got: %v", tc.want, got)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"rgbrgbrgbr", "3"},
		{"?rv", "2"},
		{"???", "1"},
		{"o??v???y", "5"},
		{"??bg?v??", "4"},
		{"??b?????", "1"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			aoctest.Check(t, Part1, tc.input, tc.want)
		})
	}
}

func TestPart2(t *testing.T) {
	aoctest.Check(t, Part2, `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`, "16")
}
