package main

import "strings"

func init() { days[3] = [2]func(string) int{d3p1, d3p2} }

func d3p1(in string) int { return d3(in, false) }

func d3p2(in string) int { return d3(in, true) }

// https://en.wikipedia.org/wiki/Rotation_matrix
func d3(in string, allowRotation bool) int {
	grid := strings.Split(in, "\n")
	total := 0

	for row, line := range grid {
		for col := range line {
			if line[col] != '#' {
				continue
			}

			for rowOffset := 0; rowOffset < len(grid)-row; rowOffset++ {
				for colOffset := 1; colOffset < len(line)-col; colOffset++ {
					if isTree(grid, row+rowOffset, col+colOffset) &&
						isTree(grid, row+rowOffset+colOffset, col+colOffset-rowOffset) &&
						isTree(grid, row+colOffset, col-rowOffset) {
						total++
					}
				}

				if !allowRotation {
					break
				}
			}
		}
	}

	return total
}

func isTree(grid []string, row, col int) bool {
	return row >= 0 && row < len(grid) &&
		col >= 0 && col < len(grid[row]) &&
		grid[row][col] == '#'
}
