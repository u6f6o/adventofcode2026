package day03

import (
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name string
		grid string
		want int
	}{
		{"corners", `
#...#
.....
.....
.....
#...#`, 1},
		{"offset", `
.#..#
.....
.....
.#..#
.....`, 1},
		{"smallest", `
.....
.....
.##..
.##..
.....`, 1},
		{"noisy", `
#.###
.##.#
##.##
.#.#.
.##.#`, 1},
		{"nested", `
#..#
.##.
.##.
#..#`, 2},
		{"shared corner", `
#...#
.....
..#.#
.....
#.#.#`, 2},
		{"7x7", `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, 2},
		{"overlapping", `
.##..
.##.#
.....
#.##.
..##.`, 2},
		{"four small one large", `
#.#.#
.....
#.#.#
.....
#.#.#`, 5},
		{"full", `
#####
#####
#####
#####
#####`, 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Part1(strings.TrimPrefix(tt.grid, "\n")); got != tt.want {
				t.Errorf("Part1() = %v, want %v\n%s", got, tt.want, tt.grid)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name string
		grid string
		want int
	}{
		{"aligned", `
#...#
.....
.....
.....
#...#`, 1},
		{"tilted", `
.#...
....#
.....
#....
...#.`, 1},
		{"diamond", `
..#..
.....
#...#
.....
..#..`, 1},
		{"tilted 7x7", `
....#..
.......
#......
.......
......#
.......
..#....`, 1},
		{"aligned 3x3 trees", `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
		{"tilted 3x3 trees", `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
		{"noisy", `
#.###
.##.#
##.##
.#.#.
.##.#`, 5},
		{"full", `
#######
#######
#######
#######
#######
#######
#######`, 196},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Part2(strings.TrimPrefix(tt.grid, "\n")); got != tt.want {
				t.Errorf("Part2() = %v, want %v\n%s", got, tt.want, tt.grid)
			}
		})
	}
}
