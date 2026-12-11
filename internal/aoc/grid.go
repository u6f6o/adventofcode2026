package aoc

import (
	"iter"
	"strings"
)

type Point struct{ X, Y int }

func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }

var (
	Up    = Point{0, -1}
	Right = Point{1, 0}
	Down  = Point{0, 1}
	Left  = Point{-1, 0}

	Dirs4 = []Point{Up, Right, Down, Left}
	Dirs8 = []Point{Up, {1, -1}, Right, {1, 1}, Down, {-1, 1}, Left, {-1, -1}}
)

// Grid is a rectangular grid indexed by Point.
type Grid[T any] struct {
	W, H  int
	Cells [][]T
}

// ParseGrid builds a byte grid from the input lines.
func ParseGrid(s string) Grid[byte] {
	lines := Lines(s)
	cells := make([][]byte, len(lines))
	for y, l := range lines {
		cells[y] = []byte(l)
	}
	return Grid[byte]{W: len(cells[0]), H: len(cells), Cells: cells}
}

func (g Grid[T]) In(p Point) bool  { return p.X >= 0 && p.Y >= 0 && p.X < g.W && p.Y < g.H }
func (g Grid[T]) At(p Point) T     { return g.Cells[p.Y][p.X] }
func (g Grid[T]) Set(p Point, v T) { g.Cells[p.Y][p.X] = v }

// Points iterates over all points of the grid, row by row.
func (g Grid[T]) Points() iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for y := range g.H {
			for x := range g.W {
				if !yield(Point{x, y}) {
					return
				}
			}
		}
	}
}

// Find returns the first point whose value matches.
func (g Grid[T]) Find(match func(T) bool) (Point, bool) {
	for p := range g.Points() {
		if match(g.At(p)) {
			return p, true
		}
	}
	return Point{}, false
}

// Print renders a byte grid, handy for debugging.
func Print(g Grid[byte]) string {
	var sb strings.Builder
	for _, row := range g.Cells {
		sb.Write(row)
		sb.WriteByte('\n')
	}
	return sb.String()
}
