# advent-of-code-2026

Advent of Code 2026 solutions in Go. This year has 12 puzzles.

Requires Go 1.27. Older Go versions download it automatically.

## Layout

```
cmd/aoc/            CLI that runs a day's solution
days/NN/
  solution.go       Part1 and Part2
  solution_test.go  tests against the example input
  inputs/
    basic.txt       the puzzle's public example (committed)
    user.txt        your puzzle input (git-ignored)
internal/aoc/       shared components for days and the CLI
internal/aoctest/   test helpers
```

Only `basic.txt` is committed from each `inputs` folder. Advent of Code asks
that personal inputs not be shared.

## Running a day

```sh
go run ./cmd/aoc 3                     # days/03/inputs/basic.txt
go run ./cmd/aoc 3 --user              # days/03/inputs/user.txt
go run ./cmd/aoc 3 --file path/in.txt  # any file
go run ./cmd/aoc 3 --input "1 2 3"     # text given directly
go run ./cmd/aoc 3 --part 2            # only part 2, with any input option
```

For multi-line `--input` in bash or zsh, use `--input $'1 2\n3 4'`.

Solvers get the input with Windows line endings converted and trailing
newlines trimmed.

## Testing

```sh
go test ./days/03   # one day
go test ./...       # everything
```

CI runs `go build`, `go vet` and `go test` on every pull request and every
push to `main`.

Each day's tests compare `Part1` and `Part2` on `inputs/basic.txt` with
`wantPart1` and `wantPart2` in `solution_test.go`. Tests skip until the example
input and expected answer are filled in; add `-v` to see skips. Use
`aoctest.Check` for extra examples.

## Solving a day

1. Paste the puzzle's example into `days/NN/inputs/basic.txt`.
2. Set `wantPart1` in `days/NN/solution_test.go` to the example's answer.
3. Implement `Part1` in `days/NN/solution.go` until `go test ./days/NN` passes.
4. Save your input to `days/NN/inputs/user.txt` and run `go run ./cmd/aoc NN --user`.
5. Repeat for part 2.

Solvers return `(any, error)`, so an answer can be an int, a string, or any
other type that prints correctly.
