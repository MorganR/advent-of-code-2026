package day05

import (
	"testing"

	"github.com/MorganR/advent-of-code-2026/internal/aoctest"
)

// Expected answers for inputs/basic.txt. Tests skip while these are empty.
const (
	wantPart1 = "4268"
	wantPart2 = "35332647"
)

func TestPart1(t *testing.T) {
	aoctest.CheckBasic(t, Part1, wantPart1)
}

func TestPart2(t *testing.T) {
	aoctest.CheckBasic(t, Part2, wantPart2)
}

func TestButtons(t *testing.T) {
	tests := []struct {
		name  string
		btn   button
		input int
		want  int
	}{
		// appendButton
		{name: "append to zero", btn: appendButton{value: 5}, input: 0, want: 5},
		{name: "append zero to zero", btn: appendButton{value: 0}, input: 0, want: 0},
		{name: "append digit", btn: appendButton{value: 3}, input: 12, want: 123},
		{name: "append zero", btn: appendButton{value: 0}, input: 4, want: 40},

		// mulButton
		{name: "mul zero input", btn: mulButton{value: 3}, input: 0, want: 0},
		{name: "mul by zero", btn: mulButton{value: 0}, input: 5, want: 0},
		{name: "mul positive", btn: mulButton{value: 3}, input: 4, want: 12},
		{name: "mul by one", btn: mulButton{value: 1}, input: 7, want: 7},

		// divButton
		{name: "div zero input", btn: divButton{value: 2}, input: 0, want: 0},
		{name: "div exact", btn: divButton{value: 2}, input: 10, want: 5},
		{name: "div truncates", btn: divButton{value: 2}, input: 7, want: 3},
		{name: "div smaller than divisor", btn: divButton{value: 10}, input: 5, want: 0},

		// swapButton
		{name: "swap zero matching", btn: swapButton{from: "0", to: "5"}, input: 0, want: 5},
		{name: "swap zero non-matching", btn: swapButton{from: "1", to: "5"}, input: 0, want: 0},
		{name: "swap multiple occurrences", btn: swapButton{from: "1", to: "2"}, input: 1314, want: 2324},
		{name: "swap no match", btn: swapButton{from: "9", to: "2"}, input: 134, want: 134},
		{name: "swap leading digit to zero", btn: swapButton{from: "1", to: "0"}, input: 121, want: 20},

		// octButton
		{name: "oct zero", btn: octButton{}, input: 0, want: 0},
		{name: "oct single digit", btn: octButton{}, input: 7, want: 7},
		{name: "oct eight", btn: octButton{}, input: 8, want: 10},
		{name: "oct fifteen", btn: octButton{}, input: 15, want: 17},
		{name: "oct 123", btn: octButton{}, input: 123, want: 173},
		{name: "oct 173", btn: octButton{}, input: 173, want: 255},

		// bkspButton
		{name: "bksp zero", btn: bkspButton{}, input: 0, want: 0},
		{name: "bksp single digit", btn: bkspButton{}, input: 7, want: 0},
		{name: "bksp multi digit", btn: bkspButton{}, input: 123, want: 12},
		{name: "bksp ten", btn: bkspButton{}, input: 10, want: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.btn.Press(tc.input); got != tc.want {
				t.Errorf("Press(%d) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}
}
