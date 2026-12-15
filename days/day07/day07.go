package day07

import (
	"fmt"
	"strings"

	"github.com/u6f6o/adventofcode2026/internal/aoc"
)

func Part1(input string) any {
	instructions := groupByInstructionMakers(input)
	var apply func(instruction string) aoc.Point
	apply = func(instruction string) aoc.Point {
		tokens := strings.FieldsFunc(instruction, func(r rune) bool { return r == ' ' || r == ',' })

		if tokens[1] == "at" { // is at 10606,13707
			return aoc.Point{X: aoc.Atoi(tokens[2]), Y: aoc.Atoi(tokens[3])}
		}
		if tokens[1] == "between" { // is between F and C
			start := apply(instructions[tokens[2]])
			end := apply(instructions[tokens[4]])
			sum := start.Add(end)

			return aoc.Point{X: sum.X / 2, Y: sum.Y / 2}
		}
		if tokens[3] == "from" { // is -91,+60 from D
			targetX := aoc.Atoi(tokens[1])
			targetY := aoc.Atoi(tokens[2])
			ref := apply(instructions[tokens[4]])
			return ref.Add(aoc.Point{X: targetX, Y: targetY})
		}
		panic("unreachable")
	}

	location := apply(instructions["SHOVEL"])

	return fmt.Sprintf("%d,%d", location.X, location.Y)
}

func Part2(input string) any {
	return 0
}

func groupByInstructionMakers(input string) map[string]string {
	res := make(map[string]string)
	for line := range strings.SplitSeq(input, "\n") {
		b, a, _ := strings.Cut(line, " ")
		res[b] = a
	}
	return res
}
