package day06

import (
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name   string
		manual string
		want   int
	}{
		{"example 3x3", `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`, 6},
		// 5x5 grid, each connection listed only once, corner 77 has no line of its own
		{"shuffled 5x5", `
44-96,79
22-34,52
14-57
95-21
62-78,95
72-43,85
52-77
83-20,10
21-64
64-52
85-70,44
10-28,50
50-12,62
78-79,21
79-22,64
20-72,28
34-77
57-35
28-85,12
43-14,70
35-34
70-57,96
96-35,22
12-44,78`, 44},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Part1(strings.TrimPrefix(tt.manual, "\n")); got != tt.want {
				t.Errorf("Part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	t.Skip("part 2 not unlocked yet")
}
