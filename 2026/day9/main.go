package main

import (
	"fmt"
	"strings"

	aoc "github.com/shraddhaag/aoc/library"
)

const way = "roygbv"

func main() {
	input := aoc.ReadFileLineByLine("input.txt")
	grid1 := connectTraces(getGrid(input))
	// aoc.PrintGrid(connectTraces(grid))
	fmt.Println("answer for part 1: ", getCost(grid1))
	grid2 := completeCircuit(grid1)
	printPrettyGrid(grid2)
	fmt.Println("answer for part 2: ", getCost(grid2))
}

func getGrid(input []string) [][]string {
	output := [][]string{}
	for _, s := range input {
		output = append(output, strings.Split(s, ""))
	}
	return output
}

func printPrettyGrid(input [][]string) {
	for i := range input {
		for _, v := range input[i] {
			a := ""
			switch v {
			case "J":
				a = "┘"
			case "L":
				a = "└"
			case "F":
				a = "┌"
			case "7":
				a = "┐"
			case "-":
				a = "─"
			case "|":
				a = "│"
			case "#":
				a = "#"
			}
			fmt.Printf("%s", a)
		}
		fmt.Println("")
	}
}

func connectTraces(grid [][]string) [][]string {
	q := []aoc.Coordinates{{0, 0}, {len(grid) - 1, 0}, {0, len(grid[0]) - 1}, {len(grid) - 1, len(grid[0]) - 1}}

	for i := range grid {
		for j, v := range grid[i] {
			if v != "." {
				if i > 0 {
					q = append(q, aoc.Coordinates{i - 1, j})
				}
				if i < len(grid)-1 {
					q = append(q, aoc.Coordinates{i + 1, j})
				}
				if j > 0 {
					q = append(q, aoc.Coordinates{i, j - 1})
				}
				if j < len(grid[i])-1 {
					q = append(q, aoc.Coordinates{i, j + 1})
				}
			}
		}
	}

	for len(q) != 0 {
		t := q[0]
		q = q[1:]
		i, j := t.X, t.Y
		if grid[t.X][t.Y] != "." {
			continue
		}

		grid[t.X][t.Y] = getTraceForI(grid, t.X, t.Y)

		if grid[i][j] == "." {
			continue
		}
		if i > 0 {
			q = append(q, aoc.Coordinates{i - 1, j})
		}
		if i < len(grid)-1 {
			q = append(q, aoc.Coordinates{i + 1, j})
		}
		if j > 0 {
			q = append(q, aoc.Coordinates{i, j - 1})
		}
		if j < len(grid[i])-1 {
			q = append(q, aoc.Coordinates{i, j + 1})
		}

	}

	return grid
}

func getTraceForI(grid [][]string, i, j int) string {
	insert := map[[4]int]string{}
	insert[[4]int{0, 1, 0, 1}] = "-"
	insert[[4]int{1, 0, 1, 0}] = "|"
	insert[[4]int{1, 1, 0, 0}] = "L"
	insert[[4]int{0, 1, 1, 0}] = "F"
	insert[[4]int{0, 0, 1, 1}] = "7"
	insert[[4]int{1, 0, 0, 1}] = "J"

	possibleConnects := [4]int{}
	presentTrace := [4]string{}

	if i > 0 {
		if grid[i-1][j] != "-" && grid[i-1][j] != "L" && grid[i-1][j] != "J" && grid[i-1][j] != "#" {
			possibleConnects[0] = 1
			if grid[i-1][j] != "." {
				presentTrace[0] = grid[i-1][j]
			}
		}
	}

	if i < len(grid)-1 {
		if grid[i+1][j] != "-" && grid[i+1][j] != "F" && grid[i+1][j] != "7" && grid[i+1][j] != "#" {
			possibleConnects[2] = 1
			if grid[i+1][j] != "." {
				presentTrace[2] = grid[i+1][j]
			}
		}
	}
	if j < len(grid[0])-1 {
		if grid[i][j+1] != "|" && grid[i][j+1] != "L" && grid[i][j+1] != "F" && grid[i][j+1] != "#" {
			possibleConnects[1] = 1
			if grid[i][j+1] != "." {
				presentTrace[1] = grid[i][j+1]
			}
		}
	}
	if j > 0 {
		if grid[i][j-1] != "|" && grid[i][j-1] != "J" && grid[i][j-1] != "7" && grid[i][j-1] != "#" {
			possibleConnects[3] = 1
			if grid[i][j-1] != "." {
				presentTrace[3] = grid[i][j-1]
			}
		}
	}
	if v, ok := insert[possibleConnects]; ok {
		return v
	} else {
		// check right -
		if presentTrace[1] == "-" || presentTrace[1] == "7" || presentTrace[1] == "J" {
			if presentTrace[3] == "-" || presentTrace[3] == "F" || presentTrace[3] == "L" {
				return "-"
			} else if presentTrace[0] == "F" || presentTrace[0] == "7" || presentTrace[0] == "|" {
				return "L"
			} else if presentTrace[2] == "J" || presentTrace[2] == "L" || presentTrace[2] == "|" {
				return "F"
			}
			// check left -
		} else if presentTrace[3] == "-" || presentTrace[3] == "F" || presentTrace[3] == "L" {
			if presentTrace[0] == "F" || presentTrace[0] == "7" || presentTrace[0] == "|" {
				return "J"
			} else if presentTrace[2] == "J" || presentTrace[2] == "L" || presentTrace[2] == "|" {
				return "7"
			}
		} else if presentTrace[0] == "F" || presentTrace[0] == "7" || presentTrace[0] == "|" {
			if presentTrace[2] == "J" || presentTrace[2] == "L" || presentTrace[2] == "|" {
				return "|"
			}
		}
	}
	return grid[i][j]
}

func getCost(grid [][]string) int {
	total := 0
	cost := map[string]int{}
	cost["|"] = 2
	cost["-"] = 3
	cost["F"] = 5
	cost["7"] = 7
	cost["L"] = 11
	cost["J"] = 13

	for i := range len(grid) {
		for j, v := range grid[i] {
			if c, ok := cost[v]; ok {
				positionF := 1 + i + (j * 1000)
				total += c * positionF

			}
		}
	}
	return total
}

func walkChain(grid [][]string, start, prev aoc.Coordinates) aoc.Coordinates {
	c := start

	dirs := map[string][]aoc.Coordinates{}
	dirs["-"] = []aoc.Coordinates{{0, 1}, {0, -1}}
	dirs["|"] = []aoc.Coordinates{{1, 0}, {-1, 0}}
	dirs["L"] = []aoc.Coordinates{{0, 1}, {-1, 0}}
	dirs["7"] = []aoc.Coordinates{{0, -1}, {1, 0}}
	dirs["J"] = []aoc.Coordinates{{0, -1}, {-1, 0}}
	dirs["F"] = []aoc.Coordinates{{0, 1}, {1, 0}}

	for grid[c.X][c.Y] != "." {
		possible := dirs[grid[c.X][c.Y]]
		for _, p := range possible {
			if p.X+c.X == prev.X && p.Y+c.Y == prev.Y {
				continue
			}
			prev = c
			c.X += p.X
			c.Y += p.Y
			break
		}
	}
	return c
}

func completeCircuit(grid [][]string) [][]string {
	total := 0
	q := []aoc.Coordinates{}
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] != "#" {
				total++
			}
			if grid[i][j] == "." {
				q = append(q, aoc.Coordinates{i, j})
			}
		}
	}

	insert := map[[4]int]string{}
	insert[[4]int{0, 1, 0, 1}] = "-"
	insert[[4]int{1, 0, 1, 0}] = "|"
	insert[[4]int{1, 1, 0, 0}] = "L"
	insert[[4]int{0, 1, 1, 0}] = "F"
	insert[[4]int{0, 0, 1, 1}] = "7"
	insert[[4]int{1, 0, 0, 1}] = "J"

	for len(q) != 0 {
		// fmt.Println(q)
		// aoc.PrintGrid(grid)
		// fmt.Println("\n")
		t := q[0]
		q = q[1:]
		i, j := t.X, t.Y

		c := getTraceForI(grid, i, j)
		if c != "." {
			grid[i][j] = c
			continue
		}
		neighbours := []aoc.Coordinates{{i - 1, j}, {i, j + 1}, {i + 1, j}, {i, j - 1}}
		blocks := []aoc.Coordinates{}
		traces := []aoc.Coordinates{}
		avail := []aoc.Coordinates{}

		if i == 0 || strings.Index("-JL#", grid[i-1][j]) != -1 {
			blocks = append(blocks, aoc.Coordinates{i - 1, j})
		} else {
			if grid[i-1][j] != "." {
				traces = append(traces, aoc.Coordinates{i - 1, j})
			} else {
				avail = append(avail, aoc.Coordinates{i - 1, j})
			}
		}
		if j == len(grid[0])-1 || strings.Index("|FL#", grid[i][j+1]) != -1 {
			blocks = append(blocks, aoc.Coordinates{i, j + 1})
		} else {
			if grid[i][j+1] != "." {
				traces = append(traces, aoc.Coordinates{i, j + 1})
			} else {
				avail = append(avail, aoc.Coordinates{i, j + 1})
			}
		}
		if i == len(grid)-1 || strings.Index("-7F#", grid[i+1][j]) != -1 {
			blocks = append(blocks, aoc.Coordinates{i + 1, j})
		} else {
			if grid[i+1][j] != "." {
				traces = append(traces, aoc.Coordinates{i + 1, j})
			} else {
				avail = append(avail, aoc.Coordinates{i + 1, j})
			}
		}
		if j == 0 || strings.Index("|J7#", grid[i][j-1]) != -1 {
			blocks = append(blocks, aoc.Coordinates{i, j - 1})
		} else {
			if grid[i][j-1] != "." {
				traces = append(traces, aoc.Coordinates{i, j - 1})
			} else {
				avail = append(avail, aoc.Coordinates{i, j - 1})
			}
		}
		// fmt.Println(t, avail, blocks, traces)
		if len(avail) == 2 {
			if len(traces) == 1 {
				end := walkChain(grid, traces[0], t)
				// fmt.Println("walked chain: ", t, end)
				for k, a := range avail {
					if end.X == a.X && end.Y == a.Y {
						if k == 0 {
							avail = avail[1:]
						} else {
							avail = avail[:k]
						}
					}
				}
				if len(avail) == 1 {
					a := avail[0]
					key := [4]int{}
					for k, n := range neighbours {
						// fmt.Println(k, t, n, a, traces[0])
						if n.X == a.X && n.Y == a.Y {
							key[k] = 1
							continue
						} else if n.X == traces[0].X && n.Y == traces[0].Y {
							key[k] = 1
							continue
						}
					}
					// fmt.Println("found traces: ", a, traces[0], key)
					grid[i][j] = insert[key]
					continue
				}
			}
		}
		q = append(q, t)
	}
	return grid
}
