package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/draffensperger/golp"
	aoc "github.com/shraddhaag/aoc/library"
)

const way = "roygbv"

func main() {
	input := aoc.ReadFileLineByLine("input.txt")
	fmt.Println("answer for part 1: ", solveClues(input, "SHOVEL"))
	fmt.Println("answer for part 2: ", solveClues(input, "X"))
}

func solveClues(input []string, target string) aoc.Coordinates {
	keys := map[string]int{}
	count := 0
	for _, i := range input {
		key := strings.TrimSpace(i[:strings.Index(i, "is")])
		if _, ok := keys[key]; !ok {
			keys[key] = count
			count++
		}
		if idx := strings.Index(i, "from"); idx != -1 {
			from := strings.TrimSpace(i[strings.Index(i, "from")+4:])
			if _, ok := keys[from]; !ok {
				keys[from] = count
				count++
			}
		}
		if idx := strings.Index(i, "between"); idx != -1 {
			a := strings.TrimSpace(i[strings.Index(i, "between")+7 : strings.Index(i, "and")])
			b := strings.TrimSpace(i[strings.Index(i, "and")+3:])
			if _, ok := keys[a]; !ok {
				keys[a] = count
				count++
			}
			if _, ok := keys[b]; !ok {
				keys[b] = count
				count++
			}
		}
	}

	lpX := golp.NewLP(0, len(keys))
	lpY := golp.NewLP(0, len(keys))

	matrixX := make([][]int, 0)
	matrixY := make([][]int, 0)

	objectiveRowX := make([]float64, len(input))
	objectiveRowY := make([]float64, len(input))

	for range len(input) {
		matrixX = append(matrixX, make([]int, len(keys)))
		matrixY = append(matrixY, make([]int, len(keys)))
	}
	for j, i := range input {

		key := strings.TrimSpace(i[:strings.Index(i, "is")])
		ji := keys[key]
		if idx := strings.Index(i, "is at"); idx != -1 {
			comma := strings.Index(i, ",")
			x, y := aoc.FetchNumFromStringIgnoringNonNumeric(i[idx:comma]), aoc.FetchNumFromStringIgnoringNonNumeric(i[comma:])

			matrixX[j][ji] = 1
			matrixY[j][ji] = 1
			objectiveRowX[j] = float64(x)
			objectiveRowY[j] = float64(y)
		} else if idx := strings.Index(i, "from"); idx != -1 {
			from := strings.TrimSpace(i[strings.Index(i, "from")+4:])
			nums := aoc.FetchSliceOfIntsInString(i)

			matrixX[j][ji] = 1
			matrixY[j][ji] = 1
			matrixX[j][keys[from]] = -1
			matrixY[j][keys[from]] = -1
			objectiveRowX[j] = float64(nums[0])
			objectiveRowY[j] = float64(nums[1])

		} else if idx := strings.Index(i, "between"); idx != -1 {
			a := strings.TrimSpace(i[strings.Index(i, "between")+7 : strings.Index(i, "and")])
			b := strings.TrimSpace(i[strings.Index(i, "and")+3:])

			matrixX[j][ji] = 2
			matrixY[j][ji] = 2
			matrixX[j][keys[a]] = -1
			matrixY[j][keys[a]] = -1
			matrixX[j][keys[b]] = -1
			matrixY[j][keys[b]] = -1
			objectiveRowX[j] = 0
			objectiveRowY[j] = 0

		}
	}

	for i, row := range matrixX {
		entryX := make([]golp.Entry, 0)

		for j, v := range row {
			if v != 0 {
				entryX = append(entryX, golp.Entry{j, float64(v)})
			}
		}
		lpX.AddConstraintSparse(entryX, golp.EQ, objectiveRowX[i])
	}
	for i, row := range matrixY {
		entryY := make([]golp.Entry, 0)

		for j, v := range row {
			if v != 0 {
				entryY = append(entryY, golp.Entry{j, float64(v)})
			}
		}
		lpY.AddConstraintSparse(entryY, golp.EQ, objectiveRowY[i])
	}
	for c := range len(keys) {
		lpX.SetUnbounded(c)
		lpY.SetUnbounded(c)
	}
	lpX.SetObjFn(make([]float64, len(keys)))
	lpX.Solve()
	lpY.SetObjFn(make([]float64, len(keys)))
	lpY.Solve()

	countX := lpX.Variables()
	countY := lpY.Variables()
	x := math.Round(countX[keys[target]])
	y := math.Round(countY[keys[target]])
	return aoc.Coordinates{int(x), int(y)}
}
