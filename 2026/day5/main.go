package main

import (
	"fmt"
	"strconv"
	"strings"

	aoc "github.com/shraddhaag/aoc/library"
)

const way = "roygbv"

func main() {
	input := aoc.ReadFileLineByLine("input.txt")
	buttons := getButtons(input[0])
	fmt.Println("answer for part 1: ", ans1(buttons))
	fmt.Println("answer for part 2: ", ans2(buttons))
}

func getButtons(input string) []string {
	buttons := strings.SplitAfter(input, "]")
	for i, b := range buttons[:len(buttons)-1] {
		buttons[i] = strings.TrimSpace(b)
	}
	return buttons[:len(buttons)-1]
}

func ans1(buttons []string) int {
	ans1 := 0
	distinct := map[int]int{}
	for i := range buttons {
		s1 := buttonPress(0, buttons[i])
		for j := range buttons {
			s2 := buttonPress(s1, buttons[j])
			for k := range buttons {
				s3 := buttonPress(s2, buttons[k])
				if distinct[s3] == 0 {
					// fmt.Println(buttons[i], buttons[j], buttons[k], s3)
					ans1 += s3
				}
				distinct[s3]++
			}
		}
	}
	return ans1
}

func ans2(buttons []string) int {
	distinct := map[int]int{}
	distinct[0] = 1
	ans2 := 0

	q := []int{0}
	for len(q) != 0 {
		t := q[0]
		q = q[1:]

		for _, b := range buttons {
			a := buttonPress(t, b)
			if a > 9999 {
				continue
			}
			if distinct[a] == 0 {
				q = append(q, a)
				ans2 += a
			}
			distinct[a]++
		}
	}
	return ans2
}

func buttonPress(input int, button string) int {
	button = strings.TrimSpace(button)
	button = button[1 : len(button)-1]

	// handle *
	if strings.Contains(button, "*") {
		num := aoc.FetchNumFromStringIgnoringNonNumeric(button)
		return input * num
	}

	// handle /
	if strings.Contains(button, "/") {
		num := aoc.FetchNumFromStringIgnoringNonNumeric(button)
		return input / num
	}

	// handle ->
	if strings.Contains(button, "->") {
		m := strings.SplitAfter(button, "->")
		s := strings.ReplaceAll(strconv.Itoa(input), m[0][:len(m[0])-2], m[1])
		output, _ := strconv.Atoi(s)
		return output
	}

	// handle oct
	if button == "oct" {
		o := strconv.FormatInt(int64(input), 8)
		ans, _ := strconv.Atoi(o)
		return ans
	}

	// handle bksp
	if button == "bksp" {
		return input / 10
	}

	num := aoc.FetchNumFromStringIgnoringNonNumeric(button)
	if input == 0 {
		return num
	} else {
		return (input * 10) + num
	}
	return -1
}
