// Package day05 solves https://adventofcode.com/2026/day/5.
package day05

import (
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"unicode"

	"github.com/MorganR/advent-of-code-2026/internal/aoc"
)

type button interface {
	Press(value int) int
}

type appendButton struct {
	value int
}

func (b appendButton) Press(value int) int {
	return value*10 + b.value
}

type mulButton struct {
	value int
}

func (b mulButton) Press(value int) int {
	return value * b.value
}

type divButton struct {
	value int
}

func (b divButton) Press(value int) int {
	return value / b.value
}

// Swaps all instances of digit "from" to "to"
type swapButton struct {
	from, to string
}

func (b swapButton) Press(value int) int {
	asStr := strconv.Itoa(value)
	asStr = strings.ReplaceAll(asStr, b.from, b.to)
	v, _ := strconv.Atoi(asStr)
	return v
}

type octButton struct{}

func (b octButton) Press(value int) int {
	asOctal := fmt.Sprintf("%o", value)
	v, _ := strconv.Atoi(asOctal)
	return v
}

type bkspButton struct{}

func (b bkspButton) Press(value int) int {
	return value / 10
}

func parseNumber(r *strings.Reader) (int, error) {
	s := ""
	d, _, err := r.ReadRune()
	for ; err == nil && unicode.IsDigit(d); d, _, err = r.ReadRune() {
		s += string(d)
	}
	// Unread the non-digit
	r.UnreadRune()

	if len(s) == 0 {
		return -1, errors.New(fmt.Sprintf("Encountered non-numeric rune (%q) or error (%v)", d, err))
	}

	return strconv.Atoi(s)
}

func parseButton(input string) (button, error) {
	r := strings.NewReader(input)
	r.ReadRune() // [

	switch l, _, _ := r.ReadRune(); l {
	case '*':
		n, err := parseNumber(r)
		if err != nil {
			return nil, err
		}
		return &mulButton{n}, nil
	case '/':
		n, err := parseNumber(r)
		if err != nil {
			return nil, err
		}
		return &divButton{n}, nil
	case 'o':
		return &octButton{}, nil
	case 'b':
		return &bkspButton{}, nil
	default:
		err := r.UnreadRune() // unread the digit
		if err != nil {
			return nil, err
		}
		n, err := parseNumber(r)
		if err != nil {
			return nil, err
		}

		t, _, _ := r.ReadRune() // ] or -
		if t == ']' {
			return &appendButton{n}, nil
		} else if t != '-' {
			return nil, errors.New(fmt.Sprintf("Expected -, got %q", t))
		}
		r.ReadRune() // >
		to, err := parseNumber(r)
		if err != nil {
			return nil, err
		}

		return &swapButton{strconv.Itoa(n), strconv.Itoa(to)}, nil
	}
}

func parseButtons(input string) ([]button, error) {
	buttons := make([]button, 0, 8)
	for bStr := range strings.FieldsSeq(input) {
		b, err := parseButton(bStr)
		if err != nil {
			return nil, err
		}
		buttons = append(buttons, b)
	}
	return buttons, nil
}

type Solver func(input string) (any, error)

type microwave struct {
	value    int
	buttons  []button
	previous []int
}

func newMicrowave(buttons []button, historyLength int) microwave {
	return microwave{
		0,
		buttons,
		make([]int, 0, historyLength),
	}
}

// Press button at index n and return the new value.
func (m *microwave) press(n int) int {
	m.previous = append(m.previous, m.value)
	m.value = m.buttons[n].Press(m.value)
	return m.value
}

// Undo the last button press, and return the new value.
func (m *microwave) undo() (int, error) {
	lastIx := len(m.previous) - 1
	if lastIx < 0 {
		return -1, errors.New("nothing to undo")
	}
	p := m.previous[lastIx]
	m.previous = m.previous[0:lastIx]
	m.value = p
	return p, nil
}

func (m *microwave) numButtons() int {
	return len(m.buttons)
}

func findUniqueValues(m *microwave, seen map[int]int, numPresses int) {
	seen[m.value] = numPresses
	if numPresses == 0 {
		return
	}

	for i := 0; i < m.numButtons(); i++ {
		v := m.press(i)
		if seenPresses, ok := seen[v]; ok && seenPresses > numPresses {
			m.undo()
			continue
		}

		findUniqueValues(m, seen, numPresses-1)
		m.undo()
	}
}

func Part1(input string) (any, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return nil, err
	}
	m := newMicrowave(buttons, 3)

	seen := make(map[int]int)
	findUniqueValues(&m, seen, 3)

	total := 0
	for v := range maps.Keys(seen) {
		total += v
	}
	return total, nil
}

func Part2(input string) (any, error) {
	return nil, aoc.ErrNotImplemented
}
