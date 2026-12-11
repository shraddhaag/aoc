package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	aoc "github.com/shraddhaag/aoc/library"
)

const way = "roygbv"

func main() {
	input := aoc.ReadFileLineByLine("input.txt")
	fmt.Println("answer for part 1: ", ans1(input))
	fmt.Println("answer for part 1: ", ans2(input))
}

func executeInstruction(inst string, c int) int {
	symbolI := len(inst)
	num := aoc.FetchSliceOfIntsInString(inst)[0]
	if strings.Index(inst, "if acc") != -1 {
		symbolI = strings.Index(inst, "if acc") + 7
		symbol := inst[symbolI : symbolI+1]
		num := aoc.FetchSliceOfIntsInString(inst[symbolI+1:])[0]
		switch symbol {
		case ">":
			if c <= num {
				return c
			}
		case "<":
			if c >= num {
				return c
			}
		default:
		}
	}
	if strings.Index(inst, "= acc +") != -1 {
		return c + num
	} else if strings.Index(inst, "- acc") != -1 {
		return num - c
	}
	return c
}

func ans1(input []string) int {
	c := 2026
	for _, i := range input {
		c = executeInstruction(i, c)
	}
	return c
}

func executeInstrcutionReverse(inst string, c [][2]int) [][2]int {
	symbolI := len(inst)
	num := aoc.FetchSliceOfIntsInString(inst)[0]
	ans := [][2]int{}
	for _, n := range c {
		inverse := [2]int{}
		if strings.Index(inst, "= acc +") != -1 {
			inverse = [2]int{n[0] - num, n[1] - num}
		} else if strings.Index(inst, "- acc") != -1 {
			inverse = [2]int{num - n[1], num - n[0]}
		}
		if strings.Index(inst, "if acc") != -1 {
			symbolI = strings.Index(inst, "if acc") + 7
			symbol := inst[symbolI : symbolI+1]
			num := aoc.FetchSliceOfIntsInString(inst[symbolI+1:])[0]
			switch symbol {
			case ">":
				if ok, s := intersection(inverse, [2]int{num + 1, math.MaxInt64}); ok {
					ans = append(ans, s)
				}

				if ok, s := intersection(n, [2]int{math.MinInt64, num}); ok {
					ans = append(ans, s)
				}
			case "<":
				if ok, s := intersection(n, [2]int{num, math.MaxInt64}); ok {
					ans = append(ans, s)
				}

				if ok, s := intersection(inverse, [2]int{math.MinInt64, num - 1}); ok {
					ans = append(ans, s)
				}
			default:
				// fmt.Println("continue")
			}
		} else {
			ans = append(ans, inverse)
		}
	}
	return ans
}

func ans2(input []string) int {
	c := [][2]int{}
	c = append(c, [2]int{2026, 2026})
	for i := len(input) - 1; i >= 0; i-- {
		c = executeInstrcutionReverse(input[i], c)
		c = merge(c)
	}
	return countRange(c)
}

func countRange(n [][2]int) int {
	count := 0
	for _, i := range n {
		count += i[1] - i[0] + 1
	}
	return count
}

func intersection(a [2]int, b [2]int) (bool, [2]int) {
	if a[1] < b[0] || b[1] < a[0] {
		return false, [2]int{}
	}
	return true, [2]int{max(a[0], b[0]), min(a[1], b[1])}
}

func merge(list [][2]int) [][2]int {
	slices.SortFunc(list, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })
	out := [][2]int{}
	for _, r := range list {
		if len(out) > 0 && r[0] <= out[len(out)-1][1]+1 {
			out[len(out)-1][1] = max(out[len(out)-1][1], r[1])
		} else {
			out = append(out, r)
		}
	}
	return out
}
