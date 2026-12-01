package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

var days = map[int][2]func(string) int{}

func main() {
	day, part := flag.Int("day", 1, "day (1-25)"), flag.Int("part", 1, "part (1 or 2)")
	flag.Parse()
	in, err := os.ReadFile(fmt.Sprintf("inputs/%02d.txt", *day))
	if err != nil {
		panic(err)
	}
	fmt.Println(days[*day][*part-1](strings.TrimSpace(string(in))))
}
