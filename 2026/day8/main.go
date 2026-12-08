package main

import (
	"fmt"
	"math"
	"strings"

	aoc "github.com/shraddhaag/aoc/library"
)

const way = "roygbv"

func main() {
	input := aoc.ReadFileLineByLine("input.txt")
	seed, ps, pl := parseInput(input)
	fmt.Println("answer for part 1: ", ans1(input))
	fmt.Println("answer for part 2: ", ans2(seed, ps, pl))
}

func parseInput(input []string) ([]string, int, int) {
	seed := strings.Split(input[0][6:], "")
	passStart := aoc.FetchNumFromStringIgnoringNonNumeric(input[1])
	passLen := aoc.FetchNumFromStringIgnoringNonNumeric(input[2])

	return seed, passStart, passLen
}

func ans1(input []string) string {
	seed := strings.Split(input[0][6:], "")
	passStart := aoc.FetchNumFromStringIgnoringNonNumeric(input[1])
	passLen := aoc.FetchNumFromStringIgnoringNonNumeric(input[2])

	seq := []string{}
	seq = append(seq, seed...)
	seen := map[string][]string{}
	i := 1
	for len(seq) < passStart+passLen {
		start := i + i - 2

		toReverse := seq[i-1 : start+1]
		toAppend := []string{}

		for j := len(toReverse) - 1; j >= 0; j-- {
			if v, ok := seen[strings.Join(toReverse[:j], "")]; ok {
				toAppend = append(toAppend, v...)
				j -= len(v) - 1
			} else {
				toAppend = append(toAppend, toReverse[j])
			}
		}
		seen[strings.Join(toReverse, "")] = toAppend
		seq = append(seq, toAppend...)
		i++
	}

	return strings.Join(seq[passStart-1:passStart+passLen-1], "")
}

func getCharacterAtI(seed []string, i float64) string {
	for i >= float64(len(seed)) {
		generated := i - float64(len(seed))
		iteration := float64((int(math.Sqrt(float64(generated*8+1))) - 1) / 2)
		offset := generated - ((iteration * (iteration + 1)) / 2)
		i = 2*iteration - offset
	}
	return seed[int(i)]
}

func ans2(seed []string, passStart, passLen int) string {
	ans2 := []string{}
	for i := passStart + 100000000000000 - 1; i < passStart+100000000000000+passLen-1; i++ {
		ans2 = append(ans2, getCharacterAtI(seed, float64(i)))
	}
	return strings.Join(ans2, "")
}
