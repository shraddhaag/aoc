package main

import (
	"fmt"

	aoc "github.com/shraddhaag/aoc/library"
)

const way = "roygbv"

func main() {
	input := aoc.ReadFileLineByLine("input.txt")
	grid := aoc.Get2DGrid(input)
	ans1, ans2 := countSquares(grid)
	fmt.Println("answer for part 1: ", ans1)
	fmt.Println("answer for part 2: ", ans2)
}

func countSquares(grid [][]string) (int, int) {
	ans1, rotated := 0, 0
	for i := range grid {
		for j, c := range grid[i] {
			if c == "." {
				continue
			}

			maxSide := min(len(grid[i])-1-j, len(grid)-1-i)
			for z := range maxSide {
				k := z + 1
				if grid[i][j+k] == "." {
					continue
				}

				if grid[i+k][j] == "#" && grid[i+k][j+k] == "#" {
					ans1++
				}
			}
			maxL, maxR := min(len(grid[0])-1-j, len(grid)-1-i), min(j, len(grid)-1-i)
			rotated += countRotatedSquare(grid, i, j, maxL, maxR)
		}
	}
	return ans1, ans1 + rotated
}

func countRotatedSquare(grid [][]string, i, j, maxL, maxR int) int {
	// zero degree is already calculated
	count := 0
	for r := 1; r <= maxR; r++ {
		for l := 1; l <= maxL; l++ {
			if grid[i+r][j+l] == "." {
				continue
			}
			if i+r+l <= len(grid)-1 && grid[i+r+l][j+l-r] == "#" && grid[i+l][j-r] == "#" {
				count++
			}
		}
	}
	return count
}
