package day08

import (
	"fmt"
	"testing"
)

const example = `Seed: abcde
Password start: 60
Password length: 8`

func params(seed string, start, length int) string {
	return fmt.Sprintf("Seed: %s\nPassword start: %d\nPassword length: %d", seed, start, length)
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"example", example, "dceacbed"},
		{"seed only", params("abcde", 1, 5), "abcde"},
		{"after step 1", params("abcde", 6, 1), "a"},
		{"after step 2", params("abcde", 6, 3), "acb"},
		{"after step 6", params("abcde", 21, 6), "cdebca"},
		{"two-letter seed", params("ab", 3, 4), "aabb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Part1(tt.input); fmt.Sprint(got) != tt.want {
				t.Errorf("Part1() = %v, want %v", got, tt.want)
			}
		})
	}
}
