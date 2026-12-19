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
	t.Run("basic", func(t *testing.T) {
		aoctest.CheckBasic(t, Part1, wantPart1)
	})
	for _, tc := range []struct{ input, want string }{
		{"roygbv", "11"},
		{"vbgyor", "30"},
		{"vvvvvv", "35"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			aoctest.Check(t, Part1, tc.input, tc.want)
		})
	}
}

func TestPart2(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"rybryb", "32"},
		{"vrvvbg", "33"},
		{"groovyyoyo", "55"},
		{"roygbvroygbvroygbv", "103"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			aoctest.Check(t, Part2, tc.input, tc.want)
		})
	}
}
