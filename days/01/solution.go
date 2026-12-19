// Package day01 solves https://adventofcode.com/2026/day/1.
package day01

import (
	"strconv"
	"strings"
)

type idFreq struct {
	id, freq int
}

func find_id_freq(ids string) (map[int]int, error) {
	id_freq := make(map[int]int)

	for id_str := range strings.SplitSeq(ids, "\n") {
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

	return id_freq, nil
}

func end_k_ids(id_freq map[int]int, cmp func(int, int) bool) []idFreq {
	ends := make([]idFreq, 3)
	for i := range ends {
		ends[i].freq = -1
	}

	for id, freq := range id_freq {
		this_k := -1
		for end_k := 2; end_k >= 0; end_k-- {
			if ends[end_k].freq == -1 || cmp(freq, ends[end_k].freq) {
				this_k = end_k
			} else {
				break
			}
		}
		if this_k >= 0 {
			for k := 2; k > this_k; k-- {
				ends[k] = ends[k-1]
			}
			ends[this_k] = idFreq{id, freq}
		}
	}
	return ends
}

func Part1(input string) (any, error) {
	id_freq, err := find_id_freq(input)
	if err != nil {
		return nil, err
	}

	tops := end_k_ids(id_freq, func(a, b int) bool { return a > b })

	product := tops[0].id * tops[1].id * tops[2].id

	return product, nil
}

func Part2(input string) (any, error) {
	id_freq, err := find_id_freq(input)
	if err != nil {
		return nil, err
	}

	bottoms := end_k_ids(id_freq, func(a, b int) bool { return a < b })

	product := bottoms[0].id * bottoms[1].id * bottoms[2].id

	return product, nil
}
