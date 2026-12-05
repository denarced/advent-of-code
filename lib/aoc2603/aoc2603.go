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
	shared.Logger.Info("Squares counted.", "count", count)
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

func CountRectangles(lines []string) int {
	shared.Logger.Info("Count rectangles.", "line count", len(lines))
	yToX := readLines(lines)
	width := len(lines[0])
	count := CountSquares(lines)
	for y, exes := range yToX {
		for i := range exes {
			if local := countRectanglesOnRootPoint(width, yToX, y, i); local > 0 {
				if shared.IsDebugEnabled() {
					shared.Logger.Debug(
						"Found rectangles.",
						"loc", shared.Loc{X: exes[i], Y: y},
						"count", local,
					)
				}
				count += local
			}
		}
	}
	shared.Logger.Info("Rectangles and squares counted.", "count", count)
	return count
}

func countRectanglesOnRootPoint(width int, yToX [][]int, y, xIndex int) (totalCount int) {
	yLimit := y + (len(yToX)-y+1)/2
	bottomLine := yToX[y]
	bottomX := bottomLine[xIndex]
	if bottomX == 0 || width <= bottomX+1 {
		return
	}
	var pins [][]shared.Loc
	for i := y + 1; i < yLimit; i++ {
		line := yToX[i]
		for _, x := range line {
			bottom1 := shared.Loc{X: bottomX, Y: y}
			bottom2 := shared.Loc{X: x, Y: i}
			ok, top1, top2 := reflect(bottom1, bottom2)
			if !ok {
				continue
			}
			if exists(yToX, top1) && exists(yToX, top2) {
				cand := sortLocs(bottom1, bottom2, top1, top2)
				if !containsLocs(pins, cand) {
					pins = append(pins, cand)
					totalCount++
					if shared.IsDebugEnabled() {
						shared.Logger.Debug("Found.", "pin", cand)
					}
				}
			}
		}
	}
	return
}

func exists(yToX [][]int, loc shared.Loc) bool {
	if loc.Y >= len(yToX) {
		return false
	}
	line := yToX[loc.Y]
	_, ok := slices.BinarySearch(line, loc.X)
	return ok
}

func reflect(a, b shared.Loc) (ok bool, m, n shared.Loc) {
	if a.X <= 0 {
		ok = false
		return
	}
	wDelta := b.X - a.X
	ok = wDelta != 0
	if !ok {
		return
	}
	hDelta := b.Y - a.Y
	m.Y = a.Y + shared.Abs(wDelta)
	m.X = a.X - (wDelta/shared.Abs(wDelta))*hDelta
	n.Y = b.Y + shared.Abs(wDelta)
	n.X = b.X - (wDelta/shared.Abs(wDelta))*hDelta
	if m.X < 0 || n.X < 0 {
		ok = false
		m = shared.Loc{}
		n = m
	}
	return
}

func sortLocs(locs ...shared.Loc) []shared.Loc {
	slices.SortFunc(locs, func(a, b shared.Loc) int {
		d := a.Y - b.Y
		if d != 0 {
			return d
		}
		return a.X - b.X
	})
	return locs[:2]
}

func containsLocs(pairs [][]shared.Loc, cand []shared.Loc) bool {
	for _, each := range pairs {
		if each[0] == cand[0] && each[1] == cand[1] {
			return true
		}
	}
	return false
}
