package day04

import (
	"slices"
	"strings"
)

//  - Input: one barcode per line, made of the colours r o y g b v. A ? means that position can't be read and may be any colour.
//  - Printer: you give it a sequence of colours, and it repeats that sequence until the barcode's length is reached, cutting off whatever is left over.
//  - Task: for each barcode, find the shortest sequence whose repeated output matches every readable position. The ? positions don't matter. The answer is the sum of those lengths over all lines.
//
//  Example:
//
//  ┌────────────┬────────────────┬────────┐
//  │  Barcode   │    Shortest    │ Length │
//  ├────────────┼────────────────┼────────┤
//  │ rgbrgbrgbr │ rgb            │ 3      │
//  ├────────────┼────────────────┼────────┤
//  │ ?rv        │ vr             │ 2      │
//  ├────────────┼────────────────┼────────┤
//  │ o??v???y   │ e.g. ovyvo     │ 5      │
//  ├────────────┼────────────────┼────────┤
//  │ ??bg?v??   │ e.g. bvbg      │ 4      │
//  ├────────────┼────────────────┼────────┤
//  │ ??b?????   │ b              │ 1      │
//  ├────────────┼────────────────┼────────┤
//  │ ???        │ any one colour │ 1      │
//  └────────────┴────────────────┴────────┘

func fits(seqLen int, barcode string) bool {
	seq := make([]rune, seqLen)
	for i := 0; i < len(barcode); i++ {
		pos := i % seqLen
		colour := barcode[i]

		if seq[pos] == 0 && colour != '?' {
			seq[pos] = rune(colour)
		} else if colour == '?' {
			continue
		} else if seq[pos] != rune(colour) {
			return false
		}
	}
	return true
}

func shortestSeqLen(barcode string) int {
	var colours = make([]rune, 0, len(barcode))
	for _, colour := range barcode {
		if colour != '?' && !slices.Contains(colours, colour) {
			colours = append(colours, colour)
		}
	}
	if len(colours) <= 1 {
		return 1
	}
	if len(colours) == len(barcode) {
		return len(colours)
	}
	minLen := len(colours)
	seqLen := minLen

	for ; seqLen <= len(barcode); seqLen++ {
		if fits(seqLen, barcode) {
			return seqLen
		}
	}
	panic("unreachable")
}

func Part1(input string) any {
	sum := 0
	for barcode := range strings.SplitSeq(input, "\n") {
		sum += shortestSeqLen(barcode)
	}
	return sum
}

func Part2(input string) any {
	barcode := strings.Replace(input, "\n", "", -1)
	return shortestSeqLen(barcode)
}
