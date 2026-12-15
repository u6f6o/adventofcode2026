package day07

import (
	"fmt"
	"strings"

	"github.com/u6f6o/adventofcode2026/internal/aoc"
)

// Part1 resolves the SHOVEL location recursively.
//
// It keeps only one instruction per marker, although a marker may have
// several. This still yields the correct result for the given input.
//
// TODO: keep all instructions per marker.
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

func fields(v string) []string {
	return strings.FieldsFunc(v, func(r rune) bool { return r == ' ' || r == ',' })
}

func Part2(input string) any {
	resolved := make(map[string]aoc.Point)
	from := make(map[string][]string)
	between := make(map[string][]string)

	for line := range strings.SplitSeq(input, "\n") {
		if strings.Contains(line, " at ") {
			fs := fields(line)
			x := aoc.Atoi(fs[3])
			y := aoc.Atoi(fs[4])
			resolved[fs[0]] = aoc.Point{X: x, Y: y}
		}
		marker, inst, _ := strings.Cut(line, " ")

		if strings.Contains(line, " between ") {
			between[marker] = append(between[marker], inst)
		} else if strings.Contains(line, " from ") {
			from[marker] = append(from[marker], inst)
		}
	}

	for foundSth := true; foundSth; {
		foundSth = false
		for marker, instructions := range from {
			for _, inst := range instructions {
				fs := fields(inst)
				if _, ok := resolved[marker]; !ok {
					if p, ok := resolved[fs[4]]; ok { // is -91,+60 from D
						dx := aoc.Atoi(fs[1])
						dy := aoc.Atoi(fs[2])
						resolved[marker] = p.Add(aoc.Point{X: dx, Y: dy})
						foundSth = true
					}
				} else if _, ok := resolved[fs[4]]; !ok {
					dx := aoc.Atoi(fs[1]) * -1
					dy := aoc.Atoi(fs[2]) * -1
					resolved[fs[4]] = resolved[marker].Add(aoc.Point{X: dx, Y: dy})
					foundSth = true
				}
			}
		}
		for marker, instructions := range between {
			for _, inst := range instructions {
				fs := fields(inst)
				if _, ok := resolved[marker]; !ok {
					if left, ok := resolved[fs[2]]; ok { // is between F and C
						if right, ok := resolved[fs[4]]; ok {
							xBtw := (left.X + right.X) / 2
							yBtw := (left.Y + right.Y) / 2
							resolved[marker] = aoc.Point{X: xBtw, Y: yBtw}
							foundSth = true
						}
					}
				} else {
					left, leftOk := resolved[fs[2]]
					right, rightOk := resolved[fs[4]]
					xBtw := resolved[marker].X
					yBtw := resolved[marker].Y

					if leftOk && !rightOk {
						x := 2*xBtw - left.X
						y := 2*yBtw - left.Y
						resolved[fs[4]] = aoc.Point{X: x, Y: y}
						foundSth = true
					} else if !leftOk && rightOk {
						x := 2*xBtw - right.X
						y := 2*yBtw - right.Y
						resolved[fs[2]] = aoc.Point{X: x, Y: y}
						foundSth = true
					}
				}
			}
		}

		// now we need to traverse all instructions connected to X
		// transform it into equations and try a Gaussian elimination

	}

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
