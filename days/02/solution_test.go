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
	aoctest.CheckAll(t, Part1, []aoctest.Case{
		{Name: "basic", Input: aoctest.BasicInput(t), Want: wantPart1},
		{Input: "roygbv", Want: "11"},
		{Input: "vbgyor", Want: "30"},
		{Input: "vvvvvv", Want: "35"},
	})
}

func TestPart2(t *testing.T) {
	aoctest.CheckAll(t, Part2, []aoctest.Case{
		{Input: "rybryb", Want: "32"},
		{Input: "vrvvbg", Want: "33"},
		{Input: "groovyyoyo", Want: "55"},
		{Input: "roygbvroygbvroygbv", Want: "103"},
	})
}
