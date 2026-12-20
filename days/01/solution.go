// Package day01 solves https://adventofcode.com/2026/day/1.
package day01

import (
	"strconv"
	"strings"
)

type idFreq struct {
	id, freq int
}

func findIDFreq(ids string) (map[int]int, error) {
	idFreqs := make(map[int]int)

	for idStr := range strings.SplitSeq(ids, "\n") {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			return nil, err
		}

		if count, ok := idFreqs[id]; ok {
			idFreqs[id] = count + 1
		} else {
			idFreqs[id] = 1
		}
	}

	return idFreqs, nil
}

func endKIDs(idFreqs map[int]int, cmp func(int, int) bool) []idFreq {
	ends := make([]idFreq, 3)
	for i := range ends {
		ends[i].freq = -1
	}

	for id, freq := range idFreqs {
		thisK := -1
		for endK := 2; endK >= 0; endK-- {
			if ends[endK].freq == -1 || cmp(freq, ends[endK].freq) {
				thisK = endK
			} else {
				break
			}
		}
		if thisK >= 0 {
			for k := 2; k > thisK; k-- {
				ends[k] = ends[k-1]
			}
			ends[thisK] = idFreq{id, freq}
		}
	}
	return ends
}

func Part1(input string) (any, error) {
	idFreqs, err := findIDFreq(input)
	if err != nil {
		return nil, err
	}

	tops := endKIDs(idFreqs, func(a, b int) bool { return a > b })

	product := tops[0].id * tops[1].id * tops[2].id

	return product, nil
}

func Part2(input string) (any, error) {
	idFreqs, err := findIDFreq(input)
	if err != nil {
		return nil, err
	}

	bottoms := endKIDs(idFreqs, func(a, b int) bool { return a < b })

	product := bottoms[0].id * bottoms[1].id * bottoms[2].id

	return product, nil
}
