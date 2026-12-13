package day05

import (
	"math"
	"strconv"
	"strings"

	"github.com/u6f6o/adventofcode2026/internal/aoc"
)

func Part1(input string) any {
	buttons := strings.Fields(strings.ReplaceAll(strings.ReplaceAll(input, "]", ""), "[", ""))
	numbers := map[int]struct{}{}
	sum := 0

	for _, butt1 := range buttons {
		numbers[apply(0, butt1)] = struct{}{}
		for _, butt2 := range buttons {
			numbers[apply(apply(0, butt1), butt2)] = struct{}{}
			for _, butt3 := range buttons {
				numbers[apply(apply(apply(0, butt1), butt2), butt3)] = struct{}{}
			}
		}
	}
	for n := range numbers {
		sum += n
	}
	return sum
}

func Part2(input string) any {
	buttons := strings.Fields(strings.ReplaceAll(strings.ReplaceAll(input, "]", ""), "[", ""))
	marked := map[int]struct{}{}
	queue := []int{0}

	for len(queue) > 0 {
		v := queue[0]     // check whether there is an equivalent
		queue = queue[1:] // to queue.pop(0) in go
		if _, ok := marked[v]; !ok {
			marked[v] = struct{}{}
			for _, n := range neighbours(v, buttons) {
				if _, ok := marked[n]; !ok {
					queue = append(queue, n)
				}
			}
		}
	}

	sum := 0
	for n := range marked {
		sum += n
	}
	return sum
}

func apply(val int, button string) int {
	switch {
	case button == "oct":
		return aoc.Atoi(strconv.FormatInt(int64(val), 8))
	case button == "bksp":
		return val / 10
	case strings.Contains(button, "->"):
		xs := aoc.Ints(button)
		return aoc.Atoi(strings.Replace(strconv.Itoa(val), strconv.Itoa(xs[0]), strconv.Itoa(xs[1]), -1))
	case strings.HasPrefix(button, "/"):
		return val / aoc.Ints(button)[0]
	case strings.HasPrefix(button, "*"):
		return val * aoc.Ints(button)[0]
	default:
		if val == 0 {
			return aoc.Atoi(button)
		} else {
			return int(math.Pow10(len(button)))*val + aoc.Atoi(button)
		}
	}
}

func neighbours(v int, buttons []string) []int {
	var result = make([]int, 0, len(buttons))
	for _, button := range buttons {
		next := apply(v, button)
		if next > 9999 {
			next = v
		}
		result = append(result, next)
	}
	return result
}
