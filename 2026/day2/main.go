package main

import (
	"fmt"
	"strings"

	aoc "github.com/shraddhaag/aoc/library"
)

const way = "roygbv"

func main() {
	input := aoc.ReadFileLineByLine("input.txt")

	fmt.Println("answer for part 1: ", findDistance(input[0]))
	fmt.Println("answer for part 2: ", maximumSteps(input[0]))
}

func findDistance(input string) int {
	current := 0
	totalSteps := 0
	for _, i := range input {
		count := 1
		current = (current + 1) % 6
		for way[current] != byte(i) {
			current = (current + 1) % 6
			count++
		}
		totalSteps += count
	}
	return totalSteps
}

func countInstr(input string) [6]int {
	count := [6]int{}
	for _, i := range input {
		count[strings.IndexByte(way, byte(i))]++
	}
	return count
}

func maximumSteps(input string) int {
	count := countInstr(input)
	used := 0
	current := 0
	ans := 0

	for used < len(input) {
		distance := 6
		for distance > 0 && count[(current+distance)%6] == 0 {
			distance--
		}
		current = (current + distance) % 6
		ans += distance + ((count[current] - 1) * 6)
		used += count[current]
		count[current] = 0
	}
	return ans
}
