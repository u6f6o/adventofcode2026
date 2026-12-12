package day03

import (
	"strings"
)

type point struct {
	x int
	y int
}

func Part1(input string) any {
	lines := strings.Split(input, "\n")
	height := len(lines)
	rows := make([][]int, height)

	for lineIdx, line := range lines {
		for chIdx, ch := range line {
			if ch == '#' {
				rows[lineIdx] = append(rows[lineIdx], chIdx)
			}
		}
	}

	cnt := 0
	for rowIdx, row := range rows {
		for treePosIdx, treePos := range row {
			for _, otherTreePos := range row[treePosIdx+1:] {
				length := otherTreePos - treePos
				if rowIdx+length >= height {
					break
				}
				bottomRow := lines[rowIdx+length]
				if bottomRow[treePos] == '#' && bottomRow[otherTreePos] == '#' {
					cnt++
				}
			}
		}
	}
	return cnt
}

func Part2(input string) any {
	trees := map[point]struct{}{}

	for lineIdx, line := range strings.Split(input, "\n") {
		for charIdx, char := range line {
			if char == '#' {
				trees[point{x: charIdx, y: lineIdx}] = struct{}{}
			}
		}
	}

	cnt := 0

	for tree := range trees {
		for otherTree := range trees {
			v := point{otherTree.x - tree.x, otherTree.y - tree.y}
			if v.x <= 0 || v.y < 0 { // check right directon
				continue
			}
			r := point{-v.y, v.x}
			candidate1 := point{tree.x + r.x, tree.y + r.y}
			candidate2 := point{otherTree.x + r.x, otherTree.y + r.y}
			if _, ok := trees[candidate1]; !ok {
				continue
			}
			if _, ok := trees[candidate2]; !ok {
				continue
			}
			cnt++
		}
	}
	return cnt
}
