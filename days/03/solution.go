// Package day03 solves https://adventofcode.com/2026/day/3.
package day03

import (
	"strings"

	"github.com/MorganR/advent-of-code-2026/internal/aoc"
)

func build_grid(input string) [][]bool {
	grid := make([][]bool, 0, 128)
	for line_str := range strings.SplitSeq(input, "\n") {
		line := make([]bool, len(line_str))
		for i, l := range line_str {
			if l == '#' {
				line[i] = true
			}
		}
		grid = append(grid, line)
	}
	return grid
}

func count_squares_from_top_left(grid [][]bool, row, col int) int {
	num := 0
	top_line := grid[row]
	max_width := len(top_line) - col
	max_height := len(grid) - row
	max_size := min(max_width, max_height)

	for s := 1; s < max_size; s++ {
		bottom_line := grid[row+s]
		right_side := col + s
		if top_line[right_side] && bottom_line[col] && bottom_line[right_side] {
			num += 1
		}
	}

	return num
}

func Part1(input string) (any, error) {
	grid := build_grid(input)

	num_squares := 0
	num_rows_to_check := len(grid) - 1
	for row := 0; row < num_rows_to_check; row++ {
		line := grid[row]
		num_cols_to_check := len(line) - 1
		for col := 0; col < num_cols_to_check; col++ {
			if !line[col] {
				continue
			}

			num_squares += count_squares_from_top_left(grid, row, col)
		}
	}

	return num_squares, nil
}

func Part2(input string) (any, error) {
	return nil, aoc.ErrNotImplemented
}
