package main

import (
	"cmp"
	"fmt"
	"slices"

	aoc "github.com/shraddhaag/aoc/library"
)

func main() {
	input := freq(getIDs(aoc.ReadFileLineByLine("input.txt")))

	fmt.Println("answer for part 1: ", ans1(input))
	fmt.Println("answer for part 2: ", ans2(input))
}

func getIDs(input []string) []int {
	output := []int{}
	for _, i := range input {
		output = append(output, aoc.FetchNumFromStringIgnoringNonNumeric(i))
	}
	return output
}

func freq(input []int) []int {
	count := map[int]int{}
	unique := []int{}
	for _, i := range input {
		if _, ok := count[i]; !ok {
			unique = append(unique, i)
		}
		count[i]++
	}

	slices.SortFunc(unique, func(a, b int) int {
		return cmp.Compare(count[b], count[a])
	})

	return unique
}

func ans1(input []int) int {
	return input[0] * input[1] * input[2]
}

func ans2(input []int) int {
	length := len(input) - 1
	return input[length] * input[length-1] * input[length-2]
}
