// Command aoc runs a day's Advent of Code 2026 solution.
//
//	aoc <day> [--part 1|2] [--user | --file PATH | --input TEXT]
//
// Without an input flag it reads days/NN/inputs/basic.txt, the puzzle's public
// example. --user reads days/NN/inputs/user.txt, your own puzzle input.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/MorganR/advent-of-code-2026/internal/aoc"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "aoc:", err)
		}
		os.Exit(2)
	}
}

type options struct {
	day   int
	part  int
	user  bool
	file  string
	input string
	// inputSet records that --input was given, even as an empty string.
	inputSet bool
}

func parseArgs(args []string, stderr io.Writer) (options, error) {
	var o options
	fs := flag.NewFlagSet("aoc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: aoc <day> [--part 1|2] [--user | --file PATH | --input TEXT]")
		fs.PrintDefaults()
	}
	fs.IntVar(&o.part, "part", 0, "run only this part (1 or 2)")
	fs.BoolVar(&o.user, "user", false, "use your own input, days/NN/inputs/user.txt")
	fs.StringVar(&o.file, "file", "", "read the input from this file")
	fs.Func("input", "use this text as the input", func(s string) error {
		o.input, o.inputSet = s, true
		return nil
	})

	// The flag package stops at the first positional argument, so take the
	// day number from wherever it is and parse the flags around it.
	var day string
	rest := args
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		day, rest = rest[0], rest[1:]
	}
	if err := fs.Parse(rest); err != nil {
		return o, err
	}
	if day == "" && fs.NArg() > 0 {
		day = fs.Arg(0)
		if err := fs.Parse(fs.Args()[1:]); err != nil {
			return o, err
		}
	}
	if fs.NArg() > 0 {
		return o, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if day == "" {
		fs.Usage()
		return o, errors.New("missing day number")
	}

	n, err := strconv.Atoi(day)
	if err != nil {
		return o, fmt.Errorf("day %q is not a number", day)
	}
	if _, ok := days[n]; !ok {
		return o, fmt.Errorf("no day %d: days run from 1 to %d", n, len(days))
	}
	o.day = n
	if o.part != 0 && o.part != 1 && o.part != 2 {
		return o, fmt.Errorf("--part must be 1 or 2, not %d", o.part)
	}
	sources := 0
	for _, set := range []bool{o.user, o.file != "", o.inputSet} {
		if set {
			sources++
		}
	}
	if sources > 1 {
		return o, errors.New("give at most one of --user, --file and --input")
	}
	return o, nil
}

func run(args []string, stdout, stderr io.Writer) error {
	o, err := parseArgs(args, stderr)
	if err != nil {
		return err
	}
	raw, source, err := readInput(o)
	if err != nil {
		return err
	}
	input := aoc.Normalize(raw)
	if input == "" {
		fmt.Fprintf(stderr, "warning: the input from %s is empty\n", source)
	}

	fmt.Fprintf(stdout, "Day %02d, input: %s\n", o.day, source)
	d := days[o.day]
	failed := false
	for i, solve := range []aoc.Solver{d.Part1, d.Part2} {
		part := i + 1
		if o.part != 0 && o.part != part {
			continue
		}
		start := time.Now()
		answer, err := solve(input)
		elapsed := time.Since(start).Round(time.Microsecond)
		switch {
		case errors.Is(err, aoc.ErrNotImplemented):
			fmt.Fprintf(stdout, "Part %d: not implemented\n", part)
		case err != nil:
			fmt.Fprintf(stdout, "Part %d: error: %v (%s)\n", part, err, elapsed)
			failed = true
		default:
			fmt.Fprintf(stdout, "Part %d: %v (%s)\n", part, answer, elapsed)
		}
	}
	if failed {
		return errors.New("a part returned an error")
	}
	return nil
}

// readInput returns the raw input and a description of where it came from.
func readInput(o options) (string, string, error) {
	if o.inputSet {
		return o.input, "--input", nil
	}
	if o.file != "" {
		path := o.file
		// mise runs tasks from the repository root; resolve relative paths
		// against the directory mise was called from instead.
		if dir := os.Getenv("AOC_CALLER_DIR"); dir != "" && !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return "", "", err
		}
		return string(b), o.file, nil
	}

	root, err := repoRoot()
	if err != nil {
		return "", "", err
	}
	name := "basic.txt"
	if o.user {
		name = "user.txt"
	}
	rel := filepath.Join("days", fmt.Sprintf("%02d", o.day), "inputs", name)
	b, err := os.ReadFile(filepath.Join(root, rel))
	if errors.Is(err, os.ErrNotExist) && o.user {
		return "", "", fmt.Errorf("no input at %s: save your puzzle input there", rel)
	}
	if err != nil {
		return "", "", err
	}
	return string(b), rel, nil
}

// repoRoot finds the repository root by walking up to the directory that
// holds go.mod.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("can't find the repository root (no go.mod above the current directory)")
		}
		dir = parent
	}
}
