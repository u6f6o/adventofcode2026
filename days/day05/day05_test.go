package day05

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		buttons string
		want    int
	}{
		{"[9] [*9] [/2] [1->9] [oct] [bksp]", 4268},
		{"[9]", 0 + 9 + 99 + 999},
		{"[0->8]", 0 + 8},
	}
	for _, tt := range tests {
		t.Run(tt.buttons, func(t *testing.T) {
			if got := Part1(tt.buttons); got != tt.want {
				t.Errorf("Part1(%q) = %v, want %v", tt.buttons, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		buttons string
		want    int
	}{
		{"[9] [*9] [/2] [1->9] [oct] [bksp]", 35332647},
		{"[9]", 0 + 9 + 99 + 999 + 9999},
		{"[0->8]", 0 + 8},
	}
	for _, tt := range tests {
		t.Run(tt.buttons, func(t *testing.T) {
			if got := Part2(tt.buttons); got != tt.want {
				t.Errorf("Part2(%q) = %v, want %v", tt.buttons, got, tt.want)
			}
		})
	}
}
