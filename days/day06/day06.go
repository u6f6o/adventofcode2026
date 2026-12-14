package day06

import (
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/u6f6o/adventofcode2026/internal/aoc"
)

func Part1(input string) any {
	graph := parseGraph(input)
	var cornerDists []map[int]int

	for light, neighbours := range graph {
		if len(neighbours) == 2 {
			cornerDists = append(cornerDists, distances(graph, light))
		}
	}
	for light, dist := range cornerDists[0] {
		if cornerDists[1][light] == dist && cornerDists[2][light] == dist &&
			cornerDists[3][light] == dist {
			return light
		}
	}
	return 0
}

func Part2(input string) any {
	graph := parseGraph(input)
	cornerDists := make(map[int]map[int]int)

	for light, neighbours := range graph {
		if len(neighbours) == 2 {
			cornerDists[light] = distances(graph, light)
		}
	}
	n := int(math.Sqrt(float64(len(graph)))) // graph contains all lights n x n
	a, b := anyAdjacentCorners(cornerDists)
	coords := make(map[int]aoc.Point)

	// dA = x + y
	// dB = (n-1 - x) + y
	// dB - dA = (n-1 - x) + y - (x + y)
	// x = (dA - dB + n - 1) / 2
	// y = dA - x
	for light, dA := range cornerDists[a] {
		dB := cornerDists[b][light]
		x := (dA - dB + n - 1) / 2
		y := dA - x
		coords[light] = aoc.Point{X: x, Y: y}
	}

	orientations := []func(aoc.Point) aoc.Point{
		func(p aoc.Point) aoc.Point { return p },                           // (x, y) -> 0°
		func(p aoc.Point) aoc.Point { return aoc.Point{X: -p.Y, Y: p.X} },  // (-y, x) -> 90°
		func(p aoc.Point) aoc.Point { return aoc.Point{X: -p.X, Y: -p.Y} }, // (-x, -y) -> 180°
		func(p aoc.Point) aoc.Point { return aoc.Point{X: p.Y, Y: -p.X} },  // (y, -x) -> 270°
		func(p aoc.Point) aoc.Point { return aoc.Point{X: -p.X, Y: p.Y} },  // (-x, y) -> 0° mirrored
		func(p aoc.Point) aoc.Point { return aoc.Point{X: p.Y, Y: p.X} },   // (y, x) -> 90° mirrored
		func(p aoc.Point) aoc.Point { return aoc.Point{X: p.X, Y: -p.Y} },  // (x, -y) -> 180° mirrored
		func(p aoc.Point) aoc.Point { return aoc.Point{X: -p.Y, Y: -p.X} }, // (-y, -x) -> 270° mirrored
	}
	for _, orient := range orientations {
		p1 := orient(coords[1])
		p2 := orient(coords[2])
		p3 := orient(coords[3])
		shift := aoc.Point{X: 47 - p1.X, Y: 30 - p1.Y}

		if p2.X+shift.X == 29 && p2.Y+shift.Y == 59 && p3.X+shift.X == 56 && p3.Y+shift.Y == 35 {
			p2026 := orient(coords[2026])
			return aoc.Point{X: p2026.X + shift.X, Y: p2026.Y + shift.Y}
		}
	}
	return 0
}

func parseGraph(input string) map[int]map[int]struct{} {
	graph := make(map[int]map[int]struct{})
	for line := range strings.SplitSeq(input, "\n") {
		ids := strings.FieldsFunc(line, func(r rune) bool { return r == '-' || r == ',' })
		light := aoc.Atoi(ids[0])

		if graph[light] == nil {
			graph[light] = make(map[int]struct{})
		}
		for i := 1; i < len(ids); i++ {
			neighbour := aoc.Atoi(ids[i])
			if graph[neighbour] == nil {
				graph[neighbour] = make(map[int]struct{})
			}
			graph[light][neighbour] = struct{}{}
			graph[neighbour][light] = struct{}{}
		}
	}
	return graph
}

func distances(graph map[int]map[int]struct{}, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for neighbour := range graph[cur] {
			if _, ok := dist[neighbour]; !ok {
				dist[neighbour] = dist[cur] + 1
				queue = append(queue, neighbour)
			}
		}
	}
	return dist
}

func anyAdjacentCorners(cornerDists map[int]map[int]int) (int, int) {
	corners := slices.Collect(maps.Keys(cornerDists))
	a := corners[0]
	b := corners[1]
	c := corners[2]

	if cornerDists[a][b] < cornerDists[b][c] {
		return a, b
	}
	return b, c
}
