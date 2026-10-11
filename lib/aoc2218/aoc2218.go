package aoc2218

import (
	"strconv"
	"strings"

	"github.com/denarced/advent-of-code/shared"
)

func DeriveSurfaceArea(lines []string, external bool) int {
	shared.Logger.Info("Derive surface area.", "line count", len(lines), "external", external)
	trips := parseLines(lines)
	cube := createIntCube(trips)
	var result int
	for _, each := range trips {
		result += cube.countFreeSides(each, external)
	}
	shared.Logger.Info("Surface area derived.", "area", result)
	return result
}

func parseLines(lines []string) [][3]int {
	trips := make([][3]int, 0, len(lines))
	for _, each := range lines {
		trimmed := strings.TrimSpace(each)
		if trimmed != "" {
			pieces := strings.Split(trimmed, ",")
			if len(pieces) != 3 {
				panic("invalid line (piece count != 3): " + trimmed)
			}
			var trip [3]int
			for i, piece := range pieces {
				parsed, err := strconv.ParseInt(piece, 10, 64)
				if err != nil {
					panic(err)
				}
				trip[i] = int(parsed)
			}
			trips = append(trips, trip)
		}
	}
	return trips
}

type intCube struct {
	matrix [][][]int
	seen   map[[3]int]struct{}
}

func createIntCube(trips [][3]int) *intCube {
	maxPuppets := make([]int, 3)
	for _, each := range trips {
		for i, val := range each {
			maxPuppets[i] = max(maxPuppets[i], val)
		}
	}
	shared.Logger.Debug("Got cube dimensions.", "dimensions", maxPuppets, "trips", trips)
	matrix := make([][][]int, maxPuppets[0]+2)
	for i := range matrix {
		matrix[i] = make([][]int, maxPuppets[1]+2)
		for j := range matrix[i] {
			matrix[i][j] = make([]int, maxPuppets[2]+2)
		}
	}
	for _, each := range trips {
		matrix[each[0]][each[1]][each[2]] = 1
	}
	return &intCube{matrix: matrix, seen: map[[3]int]struct{}{}}
}

func (v *intCube) countFreeSides(trip [3]int, external bool) int {
	alt := func(i, mod int) [3]int {
		cand := trip
		cand[i] += mod
		return cand
	}
	check := func(cand [3]int) int {
		if !v.isWithinBounds(cand) {
			return 1
		}
		air := v.matrix[cand[0]][cand[1]][cand[2]] == 0
		if air && (!external || v.touchesAir(cand, 0)) {
			return 1
		}
		return 0
	}

	var count int
	for i := range 3 {
		for _, mod := range []int{-1, 1} {
			count += check(alt(i, mod))
		}
	}
	shared.Logger.Debug("Free sides counted.", "coord", trip, "count", count)
	return count
}

func (v *intCube) touchesAir(trip [3]int, depth int) bool {
	if depth == 0 {
		clear(v.seen)
		v.seen[trip] = struct{}{}
	}
	if v.isUniqueX(trip[0]) || v.isUniqueY(trip[1]) || v.isUniqueZ(trip[2]) {
		return true
	}
	for _, each := range generateNearby(trip) {
		if _, ok := v.seen[each]; ok {
			continue
		}
		v.seen[each] = struct{}{}
		if !v.isWithinBounds(each) {
			return true
		}
		if v.matrix[each[0]][each[1]][each[2]] == 1 {
			continue
		}
		if v.touchesAir(each, depth+1) {
			return true
		}
	}
	return false
}

func (v *intCube) isUniqueX(xCoord int) bool {
	whys := v.matrix[xCoord]
	for _, yArr := range whys {
		for _, val := range yArr {
			if val == 1 {
				return false
			}
		}
	}
	return true
}

func (v *intCube) isUniqueY(yCoord int) bool {
	for _, xArr := range v.matrix {
		whys := xArr[yCoord]
		for _, val := range whys {
			if val == 1 {
				return false
			}
		}
	}
	return true
}

func (v *intCube) isUniqueZ(zCoord int) bool {
	for _, xArr := range v.matrix {
		for _, yArr := range xArr {
			if yArr[zCoord] == 1 {
				return false
			}
		}
	}
	return true
}

func (v *intCube) isWithinBounds(trip [3]int) bool {
	for i, coord := range trip {
		if coord < 0 {
			return false
		}
		switch i {
		case 0:
			if len(v.matrix) <= coord {
				return false
			}
		case 1:
			if len(v.matrix[0]) <= coord {
				return false
			}
		case 2:
			if len(v.matrix[0][0]) <= coord {
				return false
			}
		default:
			panic("impossible, compilation would have filed")
		}
	}
	return true
}

func generateNearby(trip [3]int) [][3]int {
	alt := func(i, mod int) [3]int {
		cand := trip
		cand[i] += mod
		return cand
	}
	nearby := make([][3]int, 6)
	var index int
	for dim := range 3 {
		for _, mod := range []int{-1, 1} {
			nearby[index] = alt(dim, mod)
			index++
		}
	}
	return nearby
}
