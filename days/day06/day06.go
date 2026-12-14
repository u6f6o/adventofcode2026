package day06

import (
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

func Part2(input string) any {
	return 0
}
