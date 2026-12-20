// Package day03 solves https://adventofcode.com/2026/day/3.
package day03

import (
	"errors"
	"fmt"
	"strings"
)

func buildGrid(input string) ([][]bool, error) {
	grid := make([][]bool, 0, 128)
	lineLen := 0
	for lineStr := range strings.SplitSeq(input, "\n") {
		if lineLen == 0 {
			lineLen = len(lineStr)
		} else if lineLen != len(lineStr) {
			return nil, errors.New(fmt.Sprintf("Mismatched line length; expected %v, got %v", lineLen, len(lineStr)))
		}
		line := make([]bool, lineLen)
		for i, l := range lineStr {
			if l == '#' {
				line[i] = true
			}
		}
		grid = append(grid, line)
	}
	return grid, nil
}

func countAlignedSquaresFromTopLeft(grid [][]bool, row, col int) int {
	num := 0
	topLine := grid[row]
	maxWidth := len(topLine) - col
	maxHeight := len(grid) - row
	maxSize := min(maxWidth, maxHeight)

	for s := 1; s < maxSize; s++ {
		bottomLine := grid[row+s]
		rightSide := col + s
		if topLine[rightSide] && bottomLine[col] && bottomLine[rightSide] {
			num += 1
		}
	}

	return num
}

func countSquaresFromTopLeft(grid [][]bool, tlRow, tlCol int) int {
	num := 0
	tlLine := grid[tlRow]
	numRows := len(grid)
	numCols := len(tlLine)
	maxHeight := numRows - tlRow
	maxWidth := numCols - tlCol
	maxSize := maxHeight + maxWidth - 1

	// Iterate squares by size, checking all valid positions from [0, 90) degree CW rotation.
	//
	// Example (tlRow = 0, tlCol = 2): s = 5, sx = 4, sy = 1
	//          |--sx---|
	//      . . # . . . . -
	//                    | sy
	//      . . . . . . # - ()
	//                    |
	//      . . . . . . . |
	//                    |
	//      . . . . . . . | sx
	//                    |
	//    - . # . . . . . |
	// sy |               |
	//    - . . . . . # . -
	//        |-------|-|
	//           sx   sy
	for s := 1; s < maxSize; s++ {
		for sx := 1; sx <= s; sx++ {
			sy := s - sx
			trRow := tlRow + sy
			trCol := tlCol + sx
			if trRow >= numRows || trCol >= numCols {
				continue
			}

			brRow := trRow + sx
			brCol := trCol - sy
			if brRow >= numRows || brCol < 0 {
				continue
			}

			blRow := brRow - sy
			blCol := brCol - sx
			if blRow < 0 || blCol < 0 {
				continue
			}

			trLine := grid[trRow]
			brLine := grid[brRow]
			blLine := grid[blRow]
			if !trLine[trCol] || !brLine[brCol] || !blLine[blCol] {
				continue
			}

			num++
		}
	}

	return num
}

func Part1(input string) (any, error) {
	grid, err := buildGrid(input)
	if err != nil {
		return nil, err
	}

	numSquares := 0
	numRowsToCheck := len(grid) - 1
	for row := 0; row < numRowsToCheck; row++ {
		line := grid[row]
		numColsToCheck := len(line) - 1
		for col := 0; col < numColsToCheck; col++ {
			if !line[col] {
				continue
			}

			numSquares += countAlignedSquaresFromTopLeft(grid, row, col)
		}
	}

	return numSquares, nil
}

func Part2(input string) (any, error) {
	grid, err := buildGrid(input)
	if err != nil {
		return nil, err
	}

	numSquares := 0
	for row := 0; row < len(grid); row++ {
		line := grid[row]
		for col := 0; col < len(line); col++ {
			if !line[col] {
				continue
			}

			numSquares += countSquaresFromTopLeft(grid, row, col)
		}
	}

	return numSquares, nil
}
