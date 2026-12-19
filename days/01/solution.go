// Package day01 solves https://adventofcode.com/2026/day/1.
package day01

import (
	"strconv"
	"strings"

	"github.com/MorganR/advent-of-code-2026/internal/aoc"
)

type idFreq struct {
	id, freq int
}

func Part1(input string) (any, error) {
	id_freq := make(map[int]int)

	for id_str := range strings.SplitSeq(input, "\n") {
		id, err := strconv.Atoi(id_str)
		if err != nil {
			return nil, err
		}

		if count, ok := id_freq[id]; ok {
			id_freq[id] = count + 1
		} else {
			id_freq[id] = 1
		}
	}

	tops := make([]idFreq, 3)
	for id, freq := range id_freq {
		this_k := -1
		for top_k := 2; top_k >= 0; top_k-- {
			if tops[top_k].freq < freq {
				this_k = top_k
			} else {
				break
			}
		}
		if this_k >= 0 {
			for k := 2; k > this_k; k-- {
				tops[k] = tops[k-1]
			}
			tops[this_k] = idFreq{id, freq}
		}
	}

	product := tops[0].id * tops[1].id * tops[2].id

	return product, nil
}

func Part2(input string) (any, error) {
	return nil, aoc.ErrNotImplemented
}
