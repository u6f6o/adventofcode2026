// Command adventofcode2026 runs the solution of a single day against the real puzzle input.
//
//	go run . 4     # both parts of day 4
//	go run . 4 2   # only part 2 of day 4
//	go run .       # latest implemented day
package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/u6f6o/adventofcode2026/days"
	"github.com/u6f6o/adventofcode2026/internal/aoc"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	day := slices.Max(slices.Collect(maps.Keys(days.All)))
	parts := []int{1, 2}
	if len(args) > 0 {
		d, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid day %q", args[0])
		}
		day = d
	}
	if len(args) > 1 {
		p, err := strconv.Atoi(args[1])
		if err != nil || p < 1 || p > 2 {
			return fmt.Errorf("invalid part %q", args[1])
		}
		parts = []int{p}
	}

	solvers, ok := days.All[day]
	if !ok {
		return fmt.Errorf("day %d not implemented yet, run: make new D=%d", day, day)
	}
	input, err := aoc.Input(day)
	if err != nil {
		return err
	}

	fmt.Printf("Day %d\n", day)
	for _, p := range parts {
		start := time.Now()
		result := solvers[p-1](input)
		fmt.Printf("  Part %d: %v  (%v)\n", p, result, time.Since(start).Round(time.Microsecond))
	}
	return nil
}
