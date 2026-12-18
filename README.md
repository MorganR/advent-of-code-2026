# advent-of-code-2026

Advent of Code solutions for 2026, in Go. The 2026 calendar has 12 puzzles.

## Setup

Install [mise](https://mise.jdx.dev), then from the repository root:

```sh
mise trust
mise install   # installs the Go version pinned in mise.toml
```

## Layout

```
cmd/aoc/            the CLI that runs a day's solution
days/NN/
  solution.go       Part1 and Part2 for day NN
  solution_test.go  tests against the example input
  mise.toml         the day's test task
  inputs/
    basic.txt       the puzzle's public example input (committed)
    user.txt        your own puzzle input (git-ignored)
internal/aoc/       code shared by the CLI and the days
internal/aoctest/   test helpers
```

Only `basic.txt` is committed. Everything else in an `inputs` folder is
git-ignored, since Advent of Code asks that personal inputs not be shared.

## Running a day

```sh
mise //:day 3                     # run on days/03/inputs/basic.txt
mise //:day 3 --user              # run on days/03/inputs/user.txt
mise //:day 3 --file path/in.txt  # run on any file (relative to where you are)
mise //:day 3 --input "1 2 3"     # run on text given directly
mise //:day 3 --part 2            # run only part 2; combines with any of the above
mise //:day --help
```

To pass several lines with `--input`, use your shell's quoting, for example
`--input $'1 2\n3 4'` in bash or zsh.

Trailing newlines are removed from the input before it reaches a solver, and
Windows line endings become `\n`.

## Testing

```sh
mise //days/03:test   # one day's tests
mise //:test          # the CLI and shared-code tests
mise //...:test       # every test
```

Each day's tests run `Part1` and `Part2` on `inputs/basic.txt` and compare the
results with `wantPart1` and `wantPart2` in `solution_test.go`. A test skips
until both the example input and its expected answer are filled in. Use
`aoctest.Check` to add more example cases.

## Solving a day

1. Paste the example from the puzzle into `days/NN/inputs/basic.txt`.
2. Set `wantPart1` in `days/NN/solution_test.go` to the example's answer.
3. Implement `Part1` in `days/NN/solution.go` until `mise //days/NN:test` passes.
4. Save your puzzle input to `days/NN/inputs/user.txt` and run `mise //:day NN --user`.
5. Repeat for part 2.

A solver returns `(any, error)`: return an int, a string, or anything else that
prints as the answer.
