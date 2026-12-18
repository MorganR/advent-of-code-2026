// This file registers each day's solution with the CLI.

package main

import (
	day01 "github.com/MorganR/advent-of-code-2026/days/01"
	day02 "github.com/MorganR/advent-of-code-2026/days/02"
	day03 "github.com/MorganR/advent-of-code-2026/days/03"
	day04 "github.com/MorganR/advent-of-code-2026/days/04"
	day05 "github.com/MorganR/advent-of-code-2026/days/05"
	day06 "github.com/MorganR/advent-of-code-2026/days/06"
	day07 "github.com/MorganR/advent-of-code-2026/days/07"
	day08 "github.com/MorganR/advent-of-code-2026/days/08"
	day09 "github.com/MorganR/advent-of-code-2026/days/09"
	day10 "github.com/MorganR/advent-of-code-2026/days/10"
	day11 "github.com/MorganR/advent-of-code-2026/days/11"
	day12 "github.com/MorganR/advent-of-code-2026/days/12"
	"github.com/MorganR/advent-of-code-2026/internal/aoc"
)

// days maps each puzzle number to its solution.
var days = map[int]aoc.Day{
	1:  {Part1: day01.Part1, Part2: day01.Part2},
	2:  {Part1: day02.Part1, Part2: day02.Part2},
	3:  {Part1: day03.Part1, Part2: day03.Part2},
	4:  {Part1: day04.Part1, Part2: day04.Part2},
	5:  {Part1: day05.Part1, Part2: day05.Part2},
	6:  {Part1: day06.Part1, Part2: day06.Part2},
	7:  {Part1: day07.Part1, Part2: day07.Part2},
	8:  {Part1: day08.Part1, Part2: day08.Part2},
	9:  {Part1: day09.Part1, Part2: day09.Part2},
	10: {Part1: day10.Part1, Part2: day10.Part2},
	11: {Part1: day11.Part1, Part2: day11.Part2},
	12: {Part1: day12.Part1, Part2: day12.Part2},
}
