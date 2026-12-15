package day07

import (
	"fmt"
	"testing"
)

const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func TestPart1(t *testing.T) {
	tests := []struct {
		name         string
		instructions string
		want         string
	}{
		{"example", example, "10185,13797"},
		{"direct", "SHOVEL is at 5,7", "5,7"},
		{"offset", "X is at 10,20\nSHOVEL is -3,+4 from X", "7,24"},
		{"between", "SHOVEL is between X and Y\nX is at 123,456\nY is at 121,464", "122,460"},
		{"chain", "SHOVEL is +1,+1 from Z\nZ is between X and Y\nY is -2,+8 from X\nX is at 123,456", "123,461"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Part1(tt.instructions); fmt.Sprint(got) != tt.want {
				t.Errorf("Part1() = %v, want %v", got, tt.want)
			}
		})
	}
}
