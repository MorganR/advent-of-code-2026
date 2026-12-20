// Package day02 solves https://adventofcode.com/2026/day/2.
package day02

import (
	"container/ring"
)

var order = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func mapDistances() map[rune]map[rune]int {
	distances := make(map[rune]map[rune]int)
	numLetters := len(order)
	for i, start := range order {
		distByDest := make(map[rune]int)
		for j := 1; j <= numLetters; j++ {
			destIdx := (i + j) % numLetters
			destLtr := order[destIdx]
			distByDest[destLtr] = j
		}
		distances[start] = distByDest
	}
	return distances
}

func Part1(input string) (any, error) {
	distances := mapDistances()

	total := 0
	current := 'r'
	for _, next := range input {
		total += distances[current][next]
		current = next
	}

	return total, nil
}

func countLetters(input string) map[rune]int {
	counts := make(map[rune]int)
	for _, l := range input {
		c, ok := counts[l]
		if ok {
			counts[l] = c + 1
		} else {
			counts[l] = 1
		}
	}
	return counts
}

func Part2(input string) (any, error) {
	counts := countLetters(input)

	numLetters := len(order)
	letterRing := ring.New(numLetters)
	ringByLetter := make(map[rune]*ring.Ring)
	for _, l := range order {
		ringByLetter[l] = letterRing
		letterRing.Value = l
		letterRing = letterRing.Next()
	}

	total := 0
	current := 'r'
	for {
		if counts[current] > 0 {
			total += numLetters * counts[current]
			counts[current] = 0
		}

		prevTotal := total
		cRing := ringByLetter[current]
		cost := numLetters
		for bestRing := cRing.Prev(); bestRing != cRing; bestRing = bestRing.Prev() {
			cost--
			l := (bestRing.Value).(rune)
			if counts[l] > 0 {
				current = l
				total += cost
				counts[l] -= 1
				break
			}
		}

		// If we couldn't find another letter to move to, we're done.
		if prevTotal == total {
			break
		}
	}

	return total, nil
}
