package main

import (
	"fmt"
	"strings"
)

var rowMap = make(map[int][]string)

func main() {
	type test struct {
		expectedResult int
		inputString    string
	}

	tests := []test{
		//{expectedResult: 1, inputString: test1},
		//{expectedResult: 1, inputString: test2},
		{expectedResult: 1, inputString: test3},
		//{expectedResult: 2, inputString: test4},
		//{expectedResult: 5, inputString: test5},
		//{expectedResult: 30, inputString: test6},
	}

	for _, t := range tests {
		partOne(t.inputString, t.expectedResult)
	}
}

func partOne(input string, result int) {
	rows := strings.Split(input, "\n")

	// create a coordinate map of values
	for y, row := range rows {
		splitRow := strings.Split(row, "")

		rowMap[y] = splitRow
	}

	squareCount := 0
	for y := 0; y < len(rowMap); y++ {
		for x, val := range rowMap[y] {
			// if it's not a tree, yeet it
			if val != "#" {
				continue
			}

			// how many more in the row to check as could be multiple squares made from the same tree
			restOfRowToCheck := len(rowMap[y]) - x
			i := 0
			for i <= restOfRowToCheck {
				i++

				if x+i >= len(rowMap) {
					break
				}
				ok, distance := checkRight(x, y)
				if !ok {
					continue
				}

				ok = checkDown(x, y, distance)
				if !ok {
					continue
				}

				ok = checkRightDownCorner(x, y, distance)
				if !ok {
					continue
				}

				squareCount++
				fmt.Println("inc square")
			}
		}
	}

	fmt.Println("actual: ", squareCount, "correct: ", result)
}

func checkRight(x int, y int) (bool, int) {
	row := rowMap[y]
	for i, val := range row {
		if i <= x {
			continue
		}

		if val == "#" {
			return true, i - x
		}
	}

	return false, 0
}

func checkDown(x, y, distance int) bool {
	if y+distance >= len(rowMap) {
		return false
	}

	row := rowMap[y+distance]
	if row[x] == "#" {
		return true
	}
	return false
}

func checkRightDownCorner(x, y int, distance int) bool {
	row := rowMap[y+distance]
	if row[x+distance] == "#" {
		return true
	}
	return false
}
