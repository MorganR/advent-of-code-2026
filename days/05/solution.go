// Package day05 solves https://adventofcode.com/2026/day/5.
package day05

import (
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"unicode"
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
	value   int
	buttons []button
}

func newMicrowave(buttons []button) microwave {
	return microwave{
		0,
		buttons,
	}
}

// Press button at index n and return the new value.
func (m *microwave) press(n int) (int, error) {
	v := m.buttons[n].Press(m.value)
	if v > 9999 {
		return -1, errors.New("exceeds max digits")
	}

	m.value = v
	return v, nil
}

func (m *microwave) setValue(v int) {
	m.value = v
}

func (m *microwave) numButtons() int {
	return len(m.buttons)
}

type bfsState struct {
	value, numPresses, nextPress int
}

func findUniqueValues(m *microwave, seen map[int]int, maxPresses *int) {
	seen[m.value] = 0
	bfsQueue := make([]bfsState, 0, 32)
	for i := 0; i < m.numButtons(); i++ {
		bfsQueue = append(bfsQueue, bfsState{m.value, 0, i})
	}

	for len(bfsQueue) != 0 {
		s := bfsQueue[0]
		bfsQueue = bfsQueue[1:len(bfsQueue)]

		m.setValue(s.value)
		v, err := m.press(s.nextPress)
		if err != nil {
			continue
		}
		numPresses := s.numPresses + 1
		if seenPresses, ok := seen[v]; ok && seenPresses <= numPresses {
			continue
		}

		// This value was new, so store it and keep searching this way.
		seen[v] = numPresses

		if maxPresses != nil && numPresses == *maxPresses {
			continue
		}
		for i := 0; i < m.numButtons(); i++ {
			bfsQueue = append(bfsQueue, bfsState{m.value, numPresses, i})
		}
	}
}

func Part1(input string) (any, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return nil, err
	}
	m := newMicrowave(buttons)

	seen := make(map[int]int)
	maxPresses := 3
	findUniqueValues(&m, seen, &maxPresses)

	total := 0
	for v := range maps.Keys(seen) {
		total += v
	}
	return total, nil
}

func Part2(input string) (any, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return nil, err
	}
	allowedPresses := 12
	m := newMicrowave(buttons)

	seen := make(map[int]int)
	findUniqueValues(&m, seen, nil)
	maxPresses := 0
	for _, v := range seen {
		p := allowedPresses - v
		maxPresses = max(maxPresses, p)
	}
	println(fmt.Sprintf("longest chain required %v button presses", maxPresses))

	total := 0
	for v := range maps.Keys(seen) {
		total += v
	}
	return total, nil
}
