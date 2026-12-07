package main

import (
	"fmt"
	"strings"

	aoc "github.com/shraddhaag/aoc/library"
)

func main() {
	input := aoc.ReadFileLineByLine("input.txt")
	m := getLightConnections(input)
	fmt.Println("answer for part 1: ", ans1(m))
	fmt.Println("answer for part 2: ", ans2(makeGrid(m)))
}

func getLightConnections(input []string) map[int][]int {
	output := map[int][]int{}
	for _, i := range input {
		key := aoc.FetchNumFromStringIgnoringNonNumeric(i[:strings.Index(i, "-")])
		values := strings.Split(i[strings.Index(i, "-")+1:], ",")
		for j := range len(values) {
			v := aoc.FetchNumFromStringIgnoringNonNumeric(values[j])
			output[key] = append(output[key], v)
			output[v] = append(output[v], key)
		}
	}
	return output
}

func makeGrid(input map[int][]int) map[int]aoc.Coordinates {
	corners, edge, mid := map[int]int{}, map[int]int{}, map[int]int{}
	visited := map[int]bool{}
	for k, i := range input {
		if len(i) == 2 {
			corners[k] = 0
		} else if len(i) == 3 {
			edge[k] = 0
			if k == 1 || k == 2 || k == 3 {
				fmt.Println("edge has 1,2,3: ", k)
			}
		} else {
			mid[k] = 0
		}
	}
	n := (len(edge) / 4) + 1
	grid := make([][]int, n+1)
	for i := range len(grid) {
		grid[i] = make([]int, n+1)
	}
	// fmt.Println(grid)
	q := [][]int{}
	for k := range corners {
		q = append(q, []int{k, 0, 0})
		break
	}
	// fmt.Println(q)
	for {
		grid[0][0] = q[0][0]
		q = q[1:]
		visited[grid[0][0]] = true

		keys := input[grid[0][0]]
		grid[0][1] = keys[0]
		grid[1][0] = keys[1]
		visited[keys[0]] = true
		visited[keys[0]] = true

		q = append(q, []int{keys[0], 0, 1})
		future := [][]int{}
		for len(q) != 0 {
			t := q[0]
			q = q[1:]

			grid[t[1]][t[2]] = t[0]
			visited[t[0]] = true

			i, j := t[1], t[2]
			for _, key := range input[t[0]] {
				if visited[key] {
					continue
				}
				if _, ok := corners[key]; ok {
					grid[i][j+1] = key
				} else if _, ok := edge[key]; ok {
					q = append(q, []int{key, i, j + 1})
				} else {
					future = append(future, []int{key, i + 1, j})
				}
			}
		}

		q = append(q, []int{keys[1], 1, 0})
		for len(q) != 0 {
			t := q[0]
			q = q[1:]

			grid[t[1]][t[2]] = t[0]
			visited[t[0]] = true

			i, j := t[1], t[2]
			for _, key := range input[t[0]] {
				if visited[key] {
					continue
				}
				if _, ok := corners[key]; ok {
					grid[i+1][j] = key
				} else if _, ok := edge[key]; ok {
					q = append(q, []int{key, i + 1, j})
				} else {
					future = append(future, []int{key, i, j + 1})
				}
			}
		}
		q = append(q, []int{grid[n][0], n, 0})
		for len(q) != 0 {
			t := q[0]
			q = q[1:]

			grid[t[1]][t[2]] = t[0]
			visited[t[0]] = true

			i, j := t[1], t[2]
			for _, key := range input[t[0]] {
				if visited[key] {
					continue
				}
				if _, ok := corners[key]; ok {
					grid[i][j+1] = key
				} else if _, ok := edge[key]; ok {
					q = append(q, []int{key, i, j + 1})
				}
				//else {
				//	future = append(future, []int{key, i - 1, j})
				//}
			}
		}
		q = append(q, []int{grid[0][n], 0, n})
		for len(q) != 0 {
			t := q[0]
			q = q[1:]

			grid[t[1]][t[2]] = t[0]
			visited[t[0]] = true

			i, j := t[1], t[2]
			for _, key := range input[t[0]] {
				if visited[key] {
					continue
				}
				if _, ok := corners[key]; ok {
					grid[i+1][j] = key
				} else if _, ok := edge[key]; ok {
					q = append(q, []int{key, i + 1, j})
				}
				//else {
				//	future = append(future, []int{key, i, j - 1})
				//}
			}
		}
		for _, t := range future {
			grid[t[1]][t[2]] = t[0]
			visited[t[0]] = true
		}
		for len(future) != 0 {
			t := future[0]
			future = future[1:]

			i, j := t[1], t[2]

			for _, key := range input[t[0]] {
				if visited[key] {
					continue
				}
				if grid[i+1][j] == 0 {
					grid[i+1][j] = key
					visited[key] = true
					future = append(future, []int{key, i + 1, j})
				} else {
					grid[i][j+1] = key
					visited[key] = true
					future = append(future, []int{key, i, j + 1})
				}
			}
		}
		break
	}
	ans := map[int]aoc.Coordinates{}
	for i := range len(grid) {
		for j := range len(grid[i]) {
			if grid[i][j] == 1 || grid[i][j] == 2 || grid[i][j] == 3 || grid[i][j] == 2026 {
				ans[grid[i][j]] = aoc.Coordinates{i, j}
			} else {
			}
		}
	}
	return ans
}

func ans1(input map[int][]int) int {
	corners, edge, mid := []int{}, []int{}, []int{}
	visited := map[int]int{}
	for k, i := range input {
		if len(i) == 2 {
			corners = append(corners, k)
			visited[k] = 0
		} else if len(i) == 3 {
			edge = append(edge, k)
			visited[k] = 0
			if k == 1 || k == 2 || k == 3 {
				fmt.Println("edge has 1,2,3: ", k)
			}
		} else {
			mid = append(mid, k)
		}
	}
	q := []int{}
	q = append(q, edge...)
	var last int
	for len(q) != 0 {
		last = q[0]
		q = q[1:]

		for _, v := range input[last] {
			if _, ok := visited[v]; !ok {
				q = append(q, v)
				visited[v] = 0
			}
		}
	}
	return last
}

func ans2(points map[int]aoc.Coordinates) aoc.Coordinates {
	a := aoc.DistanceSquared(points[1], points[2026])
	b := aoc.DistanceSquared(points[2], points[2026])
	c := aoc.DistanceSquared(points[3], points[2026])

	_, ans2 := aoc.Trilaterate(aoc.Coordinates{47, 30}, aoc.Coordinates{29, 59}, aoc.Coordinates{56, 35}, a, b, c)
	return ans2
}
