package main

import (
	"io"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		args []string
		want options
	}{
		{[]string{"3"}, options{day: 3}},
		{[]string{"03", "--part", "2"}, options{day: 3, part: 2}},
		{[]string{"--user", "12"}, options{day: 12, user: true}},
		{[]string{"1", "--file", "in.txt"}, options{day: 1, file: "in.txt"}},
		{[]string{"1", "--input", "a\nb"}, options{day: 1, input: "a\nb", inputSet: true}},
		{[]string{"1", "--input", ""}, options{day: 1, inputSet: true}},
	}
	for _, tt := range tests {
		got, err := parseArgs(tt.args, io.Discard)
		if err != nil {
			t.Errorf("parseArgs(%q): %v", tt.args, err)
			continue
		}
		if got != tt.want {
			t.Errorf("parseArgs(%q) = %+v, want %+v", tt.args, got, tt.want)
		}
	}
}

func TestParseArgsErrors(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"x"},
		{"0"},
		{"13"},
		{"1", "2"},
		{"1", "--part", "3"},
		{"1", "--user", "--file", "in.txt"},
		{"1", "--file", "in.txt", "--input", "abc"},
	} {
		if _, err := parseArgs(args, io.Discard); err == nil {
			t.Errorf("parseArgs(%q) succeeded, want an error", args)
		}
	}
}
