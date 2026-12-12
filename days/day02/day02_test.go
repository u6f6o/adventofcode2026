package day02

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}
	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := Part1(tt.program); got != tt.want {
				t.Errorf("Part1(%q) = %v, want %v", tt.program, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}
	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := Part2(tt.program); got != tt.want {
				t.Errorf("Part2(%q) = %v, want %v", tt.program, got, tt.want)
			}
		})
	}
}
