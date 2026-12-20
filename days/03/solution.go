// Package day03 solves https://adventofcode.com/2026/day/3.
package day03

import (
	"errors"
	"fmt"
	"strings"
)

func build_grid(input string) ([][]bool, error) {
	grid := make([][]bool, 0, 128)
	line_len := 0
	for line_str := range strings.SplitSeq(input, "\n") {
		if line_len == 0 {
			line_len = len(line_str)
		} else if line_len != len(line_str) {
			return nil, errors.New(fmt.Sprintf("Mismatched line length; expected %v, got %v", line_len, len(line_str)))
		}
		line := make([]bool, line_len)
		for i, l := range line_str {
			if l == '#' {
				line[i] = true
			}
		}
		grid = append(grid, line)
	}
	return grid, nil
}

func count_aligned_squares_from_top_left(grid [][]bool, row, col int) int {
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

func count_squares_from_top_left(grid [][]bool, tl_row, tl_col int) int {
	num := 0
	tl_line := grid[tl_row]
	num_rows := len(grid)
	num_cols := len(tl_line)
	max_height := num_rows - tl_row
	max_width := num_cols - tl_col
	max_size := max_height + max_width - 1

	// Iterate squares by size, checking all valid positions from [0, 90) degree CW rotation.
	//
	// Example (tl_r = 0, tl_c = 2): s = 5, s_x = 4, s_y = 1
	//          |--s_x--|
	//      . . # . . . . -
	//                    | s_y
	//      . . . . . . # - ()
	//                    |
	//      . . . . . . . |
	//                    |
	//      . . . . . . . | s_x
	//                    |
	//    - . # . . . . . |
	// s_y|               |
	//    - . . . . . # . -
	//        |-------|-|
	//           s_x  s_y
	for s := 1; s < max_size; s++ {
		for s_x := 1; s_x <= s; s_x++ {
			s_y := s - s_x
			tr_row := tl_row + s_y
			tr_col := tl_col + s_x
			if tr_row >= num_rows || tr_col >= num_cols {
				continue
			}

			br_row := tr_row + s_x
			br_col := tr_col - s_y
			if br_row >= num_rows || br_col < 0 {
				continue
			}

			bl_row := br_row - s_y
			bl_col := br_col - s_x
			if bl_row < 0 || bl_col < 0 {
				continue
			}

			tr_line := grid[tr_row]
			br_line := grid[br_row]
			bl_line := grid[bl_row]
			if !tr_line[tr_col] || !br_line[br_col] || !bl_line[bl_col] {
				continue
			}

			num++
		}
	}

	return num
}

func Part1(input string) (any, error) {
	grid, err := build_grid(input)
	if err != nil {
		return nil, err
	}

	num_squares := 0
	num_rows_to_check := len(grid) - 1
	for row := 0; row < num_rows_to_check; row++ {
		line := grid[row]
		num_cols_to_check := len(line) - 1
		for col := 0; col < num_cols_to_check; col++ {
			if !line[col] {
				continue
			}

			num_squares += count_aligned_squares_from_top_left(grid, row, col)
		}
	}

	return num_squares, nil
}

func Part2(input string) (any, error) {
	grid, err := build_grid(input)
	if err != nil {
		return nil, err
	}

	num_squares := 0
	for row := 0; row < len(grid); row++ {
		line := grid[row]
		for col := 0; col < len(line); col++ {
			if !line[col] {
				continue
			}

			num_squares += count_squares_from_top_left(grid, row, col)
		}
	}

	return num_squares, nil
}
