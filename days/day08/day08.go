package day08

import (
	"slices"
	"strings"

	"github.com/u6f6o/adventofcode2026/internal/aoc"
)

func Part1(input string) any {
	haystack, start, length := parseInput(input)

	for i := 1; len(haystack) < start+length; i++ {
		for _, r := range slices.Backward(haystack[(i - 1):(i + i - 1)]) {
			haystack = append(haystack, r)
		}
	}
	return string(haystack[(start - 1):(start + length - 1)])
}

func Part2(input string) any {
	haystack, start, length := parseInput(input)
	start = start + 100000000000000 // :-D

	for i := 1; len(haystack) < start+length; i++ {
		for _, r := range slices.Backward(haystack[(i - 1):(i + i - 1)]) {
			haystack = append(haystack, r)
		}
	}
	return string(haystack[(start - 1):(start + length - 1)])
}
func parseInput(input string) ([]byte, int, int) {
	fields := strings.FieldsFunc(input, func(r rune) bool { return r == '\n' || r == ' ' })
	return []byte(fields[1]), aoc.Atoi(fields[4]), aoc.Atoi(fields[7])
}
