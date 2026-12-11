package aoc

import (
	"regexp"
	"strconv"
	"strings"
)

// Lines splits the input into lines.
func Lines(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

// Blocks splits the input on blank lines.
func Blocks(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n\n")
}

var intRe = regexp.MustCompile(`-?\d+`)

// Ints extracts all (possibly negative) integers from s, ignoring everything else.
func Ints(s string) []int {
	matches := intRe.FindAllString(s, -1)
	out := make([]int, len(matches))
	for i, m := range matches {
		out[i] = Atoi(m)
	}
	return out
}

// Atoi converts s to an int and panics on failure.
func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}
