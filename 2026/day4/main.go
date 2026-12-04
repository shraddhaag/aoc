package main

import (
	"fmt"
	"slices"
	"strings"

	aoc "github.com/shraddhaag/aoc/library"
)

const way = "roygbv"

func main() {
	input := aoc.ReadFileLineByLine("input.txt")
	fmt.Println("answer for part 1: ", ans1(input))
	fmt.Println("answer for part 2: ", ans2(input))
}

func ans1(input []string) int {
	ans1 := 0
	for _, i := range input {
		a := calcSubString(strings.Split(i, ""))
		ans1 += a
	}
	return ans1
}

func ans2(input []string) int {
	i := []string{}

	for _, in := range input {
		i = append(i, strings.Split(in, "")...)
	}

	return calcSubString(i)
}

func calcSubString(input []string) int {
	uniqueChars := map[string]int{}
	qCount := 0
	for _, c := range input {
		if c == "?" {
			qCount++
		} else {
			uniqueChars[c] += 1
		}
	}

	ans := max(1, len(uniqueChars))
	for ans <= len(input) {
		if isSubstring(input, input[:ans]) {
			return ans
		}
		ans++
	}

	return 0
}

func isSubstring(input []string, su []string) bool {
	sub := slices.Clone(su)
	colors := []string{}
	colors = append(colors, sub...)
	if len(input) < len(sub) {
		return false
	}
	for i, c := range input {
		if colors[i%len(sub)] == "?" {
			colors[i%len(sub)] = c
		} else {
			if c == "?" {
				continue
			}

			if colors[i%len(sub)] != c {
				return false
			}
		}
	}
	return true
}
