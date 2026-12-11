package day01

import (
	"fmt"
	"testing"
)

const example = `
`

func TestPart1(t *testing.T) {
	check(t, Part1, example, nil)
}

func TestPart2(t *testing.T) {
	check(t, Part2, example, nil)
}

// check compares the results as strings, so the expected value can be written as int, string, ...
// A nil want skips the test until the example answer is filled in.
func check(t *testing.T, solve func(string) any, input string, want any) {
	t.Helper()
	if want == nil {
		t.Skip("expected example answer not filled in yet")
	}
	if got := solve(input[1:]); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
