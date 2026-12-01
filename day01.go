package main

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func init() { days[1] = [2]func(string) int{d1p1, d1p2} }

func d1p1(in string) int { return d1(in, 1) }

func d1p2(in string) int { return d1(in, -1) }

func d1(in string, dir int) int {
	counts := map[int]int{}
	for _, line := range strings.Split(in, "\n") {
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		counts[id]++
	}

	ids := slices.Collect(maps.Keys(counts))
	slices.SortFunc(ids, func(a, b int) int {
		return dir * cmp.Compare(counts[b], counts[a])
	})
	return ids[0] * ids[1] * ids[2]
}
