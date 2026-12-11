package day01

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func Part1(input string) any {
	return top3IdsProduct(strings.Split(input, "\n"), func(c1, c2 int) int {
		return cmp.Compare(c2, c1)
	})
}

func Part2(input string) any {
	return top3IdsProduct(strings.Split(input, "\n"), func(c1, c2 int) int {
		return cmp.Compare(c1, c2)
	})
}

func top3IdsProduct(ids []string, sortF func(c1, c2 int) int) int {
	freq := make(map[string]int)
	for _, id := range ids {
		freq[id]++
	}
	freqSorted := keysOrderByValue(freq, sortF)

	result := 1
	for _, id := range freqSorted[:3] {
		x, err := strconv.Atoi(id)
		if err != nil {
			panic(err)
		}
		result = result * x
	}
	return result
}

func keysOrderByValue(m map[string]int, sortF func(v1, v2 int) int) []string {
	return slices.SortedFunc(maps.Keys(m), func(k1, k2 string) int {
		return sortF(m[k1], m[k2])
	})
}
