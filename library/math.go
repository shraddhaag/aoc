package aoc

import "math"

// greatest common divisor (GCD) via Euclidean algorithm
func GCD(a, b int) int {
	for b != 0 {
		t := b
		b = a % b
		a = t
	}
	return a
}

// find Least Common Multiple (LCM) via GCD
func LCM(integers []int) int {
	if len(integers) == 0 {
		return 0
	}

	if len(integers) == 1 {
		return integers[0]
	}

	result := integers[0] * integers[1] / GCD(integers[1], integers[0])

	for i := 2; i < len(integers); i++ {
		result = LCM([]int{result, integers[i]})
	}

	return result
}

func Abs(num int) int {
	if num < 0 {
		return -num
	}
	return num
}

// solveLinearEquation accepts the coeffecients of two linear equations:
//
//	a1x + b1y = c1
//	a2x + b2y = c2
//
// the function retruns two values:
//
// boolen - to indicate if the value of X and Y are whole numbers or not.
// coordinates - actual values for X and Y
func SolveLinearEquation(a, b, c Coordinates) (bool, Coordinates) {
	x := ((b.X * (-c.Y)) - (b.Y * (-c.X))) / ((a.X * b.Y) - (a.Y * b.X))
	y := (((-c.X) * a.Y) - ((-c.Y) * a.X)) / ((a.X * b.Y) - (a.Y * b.X))
	if (((b.X*(-c.Y))-(b.Y*(-c.X)))%((a.X*b.Y)-(a.Y*b.X)) == 0) &&
		((((-c.X)*a.Y)-((-c.Y)*a.X))%((a.X*b.Y)-(a.Y*b.X)) == 0) {
		return true, Coordinates{x, y}
	}
	return false, Coordinates{x, y}
}

func ManhattanDistance(p1, p2 Coordinates) int {
	return Abs(p2.Y-p1.Y) + Abs(p1.X-p2.X)
}

func DistanceSquared(p1, p2 Coordinates) int {
	a := Abs(p1.X - p2.X)
	b := Abs(p1.Y - p2.Y)

	return int(math.Pow(float64(a), 2) + math.Pow(float64(b), 2))
}

func Trilaterate(p1, p2, p3 Coordinates, d1, d2, d3 int) (bool, Coordinates) {
	var a, b, c Coordinates
	c.X = (d1) - (d2) - (p1.X * p1.X) - (p1.Y * p1.Y) + (p2.Y * p2.Y) + (p2.X * p2.X)
	c.Y = (d1) - (d3) - (p1.X * p1.X) - (p1.Y * p1.Y) + (p3.Y * p3.Y) + (p3.X * p3.X)

	a.X = 2 * (p2.X - p1.X)
	a.Y = 2 * (p3.X - p1.X)

	b.X = 2 * (p2.Y - p1.Y)
	b.Y = 2 * (p3.Y - p1.Y)

	return SolveLinearEquation(a, b, c)
}

func Slope(p1, p2 Coordinates) int {
	if (p2.X - p1.X) == 0 {
		return 0
	}
	return (p2.Y - p1.Y) / (p2.X - p1.X)
}

func AreAllPointsOnSameLine(p1, p2, p3, p4 Coordinates) bool {
	slope := Slope(p1, p2)

	if slope == Slope(p1, p3) && slope == Slope(p1, p4) {
		return true
	}
	return false
}
