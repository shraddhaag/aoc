package main

import (
	"container/heap"
	"fmt"
	"math"
	"strings"

	aoc "github.com/shraddhaag/aoc/library"
)

func main() {
	input := aoc.ReadFileLineByLine("input.txt")
	grids := getRegions(input)
	//for _, g := range grids {
	// aoc.PrintGrid(g)
	//}
	fmt.Println("answer for part 1: ", ans1(grids))
	fmt.Println("answer for part 2: ", ans2(grids))
}

func getRegions(input []string) [][][]string {
	output := [][][]string{}
	grid := [][]string{}
	for _, r := range input {
		if len(r) == 0 {
			output = append(output, grid)
			grid = [][]string{}
			continue
		}
		grid = append(grid, strings.Split(r, ""))
	}
	output = append(output, grid)
	return output
}

func findRobots(grid [][]string) []aoc.Coordinates {
	ans := []aoc.Coordinates{}

	for i := range grid {
		for j, v := range grid[i] {
			if v == "@" {
				ans = append(ans, aoc.Coordinates{i, j})
			}
		}
	}
	return ans
}

func solveGrid(grid [][]string) int {
	count := 0

	robots := findRobots(grid)
	for _, r := range robots {
		_, c := dfs(grid, r.X, r.Y, map[aoc.Coordinates]bool{})
		count += c - 1
	}
	return count
}

func dfs(grid [][]string, i, j int, visited map[aoc.Coordinates]bool) (bool, int) {
	// fmt.Println(i, j, grid[i][j])
	if grid[i][j] == "S" {
		return true, 1
	}

	if visited[aoc.Coordinates{i, j}] {
		return false, 0
	}
	visited[aoc.Coordinates{i, j}] = true
	if i > 0 && grid[i-1][j] != "#" && !visited[aoc.Coordinates{i - 1, j}] {
		possible, count := dfs(grid, i-1, j, visited)
		if possible {
			return true, 1 + count
		}
	}
	if i < len(grid)-1 && grid[i+1][j] != "#" && !visited[aoc.Coordinates{i + 1, j}] {
		possible, count := dfs(grid, i+1, j, visited)
		if possible {
			return true, 1 + count
		}
	}
	if j > 0 && grid[i][j-1] != "#" && !visited[aoc.Coordinates{i, j - 1}] {
		possible, count := dfs(grid, i, j-1, visited)
		if possible {
			return true, 1 + count
		}
	}
	if j < len(grid[i])-1 && grid[i][j+1] != "#" && !visited[aoc.Coordinates{i, j + 1}] {
		possible, count := dfs(grid, i, j+1, visited)
		if possible {
			return true, 1 + count
		}
	}
	return false, 0
}

func ans1(grids [][][]string) int {
	ans1 := 1
	for _, g := range grids {
		a := solveGrid(g)
		ans1 *= a
	}
	return ans1
}

func ans2(grids [][][]string) int {
	ans1 := 1
	for _, g := range grids {
		a := solveGrid2(g)
		ans1 *= a
	}
	return ans1
}

func bfs(grid [][]string, start aoc.Coordinates) int {
	type queue struct {
		r     aoc.Coordinates
		count int
	}

	q := []queue{}
	q = append(q, queue{start, 0})

	visited := map[aoc.Coordinates]bool{}

	for len(q) != 0 {
		t := q[0]
		q = q[1:]

		if visited[t.r] {
			continue
		}
		visited[t.r] = true

		if grid[t.r.X][t.r.Y] == "S" {
			return t.count
		}

		dirs := []aoc.Coordinates{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
		for _, d := range dirs {
			x, y := t.r.X+d.X, t.r.Y+d.Y
			if x < 0 || x >= len(grid) || y < 0 || y >= len(grid[x]) || grid[x][y] == "#" {
				continue
			}
			if !visited[aoc.Coordinates{x, y}] {
				q = append(q, queue{aoc.Coordinates{x, y}, t.count + 1})
			}
		}
	}
	return math.MaxInt
}

func solveGrid2(grid [][]string) int {
	robots := findRobots(grid)
	count := aStar(grid, robots)
	return count
}

type queueE struct {
	robots   []aoc.Coordinates
	count    int
	priority int
}

type queue []queueE

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].priority < q[j].priority }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }

func (q *queue) Push(v any) {
	*q = append(*q, v.(queueE))
}

func (q *queue) Pop() any {
	o := *q
	l := len(o)
	r := o[l-1]
	*q = o[:l-1]
	return r
}

func aStar(grid [][]string, robots []aoc.Coordinates) int {
	distances := map[aoc.Coordinates]int{}

	leastCountState := map[string]int{}
	leastCountState[getKeyFromCo(robots)] = 0

	q := &queue{{robots, 0, 0 + heuristic(grid, robots, distances)}}
	heap.Init(q)

	for len(*q) != 0 {
		t := heap.Pop(q).(queueE)
		if leastCountState[getKeyFromCo(t.robots)] < t.count {
			continue
		}
		remaining := []aoc.Coordinates{}
		for _, r := range t.robots {
			if grid[r.X][r.Y] != "S" {
				remaining = append(remaining, r)
			}
		}
		if len(remaining) == 0 {
			return t.count
		}

		dirs := []aoc.Coordinates{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
		for _, d := range dirs {
			next := moveAll(grid, t.robots, d)
			count := t.count + 1
			key := getKeyFromCo(next)

			if v, ok := leastCountState[key]; !ok || count < v {
				leastCountState[key] = count
				heap.Push(q, queueE{next, count, count + heuristic(grid, next, distances)})
			}
		}
	}
	return -1
}

func moveAll(grid [][]string, robots []aoc.Coordinates, d aoc.Coordinates) []aoc.Coordinates {
	next := make([]aoc.Coordinates, len(robots))
	for i, r := range robots {
		x, y := r.X+d.X, r.Y+d.Y
		if x < 0 || x >= len(grid) || y < 0 || y >= len(grid[x]) || grid[x][y] == "#" {
			next[i] = r // blocked: stay in place
		} else {
			next[i] = aoc.Coordinates{x, y}
		}
	}
	return next
}

func heuristic(grid [][]string, robots []aoc.Coordinates, distances map[aoc.Coordinates]int) int {
	maxDistance := 0
	for _, r := range robots {
		if _, ok := distances[r]; !ok {
			distances[r] = bfs(grid, r)
		}
		maxDistance = max(maxDistance, distances[r])
	}
	return maxDistance
}

func getKeyFromCo(input []aoc.Coordinates) string {
	var sb strings.Builder
	for _, r := range input {
		sb.WriteString(fmt.Sprintf("(%d,%d)", r.X, r.Y))
	}
	return sb.String()
}
