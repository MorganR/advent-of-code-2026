// Package day02 solves https://adventofcode.com/2026/day/2.
package day02

import "github.com/MorganR/advent-of-code-2026/internal/aoc"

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

func Part2(input string) (any, error) {
	return nil, aoc.ErrNotImplemented
}
