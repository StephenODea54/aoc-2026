package main

import "strings"

func init() {
	days[2] = [2]func(string) int{d2p1, d2p2}
}

func d2p1(in string) int {
	cur, total := 0, 0

	for i := range len(in) {
		next := strings.IndexByte("roygbv", in[i])
		total += (next-cur+5)%6 + 1
		cur = next
	}

	return total
}

func d2p2(in string) int {
	var counts [6]int
	for i := range len(in) {
		counts[strings.IndexByte("roygbv", in[i])]++
	}

	cur, total := 0, 0

	for range len(in) {
		for k := range 6 {
			next := (cur - k + 6) % 6
			if counts[next] == 0 {
				continue
			}

			counts[next]--
			total += 6 - k
			cur = next
			break
		}
	}

	return total
}
