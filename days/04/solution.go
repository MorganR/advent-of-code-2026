// Package day04 solves https://adventofcode.com/2026/day/4.
package day04

import (
	"iter"
	"maps"
	"strings"
)

// Returns the indices needed in a base pattern of the given length to fulfill the given indices.
func basePatternIndices(baseLen int, ixs []int) map[int]struct{} {
	baseIxs := make(map[int]struct{})
	for _, ix := range ixs {
		baseIxs[ix%baseLen] = struct{}{}
	}
	return baseIxs
}

type barcodeReqs struct {
	ixsByLetter map[rune][]int
}

func newReqs(input string) barcodeReqs {
	reqs := barcodeReqs{make(map[rune][]int)}
	for ix, l := range input {
		if l == '?' {
			continue
		}
		if ixs, ok := reqs.ixsByLetter[l]; ok {
			reqs.ixsByLetter[l] = append(ixs, ix)
		} else {
			ixs := make([]int, 0, 8)
			ixs = append(ixs, ix)
			reqs.ixsByLetter[l] = ixs
		}
	}
	return reqs
}

func (b barcodeReqs) numUniqueLetters() int {
	return len(b.ixsByLetter)
}

func (b barcodeReqs) uniqueLetters() iter.Seq[rune] {
	return maps.Keys(b.ixsByLetter)
}

func (b barcodeReqs) requiredIndices(l rune) []int {
	return b.ixsByLetter[l]
}

func minCommandsToPrint(input string) int {
	reqs := newReqs(input)

	for size := max(reqs.numUniqueLetters(), 1); size < len(input); size++ {
		pattern := make([]bool, size)
		fail := false
		for l := range reqs.uniqueLetters() {
			lIxs := basePatternIndices(size, reqs.requiredIndices(l))
			for ix := range lIxs {
				if pattern[ix] {
					fail = true
					break
				}
				pattern[ix] = true
			}
			if fail {
				break
			}
		}
		if !fail {
			return size
		}
	}

	return len(input)
}

func Part1(input string) (any, error) {
	total := 0
	for line := range strings.SplitSeq(input, "\n") {
		total += minCommandsToPrint(line)
	}
	return total, nil
}

func Part2(input string) (any, error) {
	stripped := strings.ReplaceAll(input, "\n", "")
	return minCommandsToPrint(stripped), nil
}
