// Package day02 solves https://adventofcode.com/2026/day/2.
package day02

import (
	"container/ring"
)

var order = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func map_distances() map[rune]map[rune]int {
	distances := make(map[rune]map[rune]int)
	num_letters := len(order)
	for i, start := range order {
		dist_by_dest := make(map[rune]int)
		for j := 1; j <= num_letters; j++ {
			dest_idx := (i + j) % num_letters
			dest_ltr := order[dest_idx]
			dist_by_dest[dest_ltr] = j
		}
		distances[start] = dist_by_dest
	}
	return distances
}

func Part1(input string) (any, error) {
	distances := map_distances()

	total := 0
	current := 'r'
	for _, next := range input {
		total += distances[current][next]
		current = next
	}

	return total, nil
}

func count_letters(input string) map[rune]int {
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
	counts := count_letters(input)

	num_letters := len(order)
	letter_ring := ring.New(num_letters)
	ring_by_letter := make(map[rune]*ring.Ring)
	for _, l := range order {
		ring_by_letter[l] = letter_ring
		letter_ring.Value = l
		letter_ring = letter_ring.Next()
	}

	total := 0
	current := 'r'
	for {
		if counts[current] > 0 {
			total += num_letters * counts[current]
			counts[current] = 0
		}

		prev_total := total
		c_ring := ring_by_letter[current]
		cost := num_letters
		for best_ring := c_ring.Prev(); best_ring != c_ring; best_ring = best_ring.Prev() {
			cost--
			l := (best_ring.Value).(rune)
			if counts[l] > 0 {
				current = l
				total += cost
				counts[l] -= 1
				break
			}
		}

		// If we couldn't find another letter to move to, we're done.
		if prev_total == total {
			break
		}
	}

	return total, nil
}
