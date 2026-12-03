package aoc2603

import (
	"slices"

	"github.com/denarced/advent-of-code/shared"
)

func CountSquares(lines []string) int {
	shared.Logger.Info("Count squares.", "line count", len(lines))
	yToX := readLines(lines)
	var count int
	for y, exes := range yToX {
		for i := 0; i < len(exes)-1; i++ {
			for j := i + 1; j < len(exes); j++ {
				if isSquare(yToX, y, i, j) {
					count++
				}
			}
		}
	}
	return count
}

func readLines(lines []string) [][]int {
	grid := make([][]int, len(lines))
	for i, each := range lines {
		y := len(lines) - 1 - i
		var x []int
		for j := range each {
			if each[j] == '#' {
				x = append(x, j)
			}
		}
		grid[y] = x
	}
	return grid
}

func isSquare(yToX [][]int, y, x1, x2 int) bool {
	bottom := yToX[y]
	xFrom, xTo := bottom[x1], bottom[x2]
	width := xTo - xFrom
	topIndex := y + width
	if topIndex >= len(yToX) {
		return false
	}
	top := yToX[topIndex]
	_, left := slices.BinarySearch(top, xFrom)
	if !left {
		return false
	}
	_, right := slices.BinarySearch(top, xTo)
	return right
}
