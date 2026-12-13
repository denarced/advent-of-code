package aoc2607

import (
	"strings"

	"github.com/denarced/advent-of-code/shared"
)

type resolvable func() *shared.Loc

func FindShovel(lines []string) shared.Loc {
	shared.Logger.Info("Find shovel.", "line count", len(lines))
	root := map[string]resolvable{}
	for _, each := range lines {
		parseLine(root, each)
		if f, ok := root["SHOVEL"]; ok {
			value := f()
			if value != nil {
				shared.Logger.Info("Shovel found.", "loc", value)
				return *value
			}
		}
	}
	panic("consider bawling")
}

func parseLine(root map[string]resolvable, line string) {
	pieces := strings.Fields(line)
	getPiece := func(index int) string {
		if index < len(pieces) {
			return pieces[index]
		}
		return ""
	}
	parseLoc := func(s string) shared.Loc {
		s = strings.ReplaceAll(s, "+", "")
		s = strings.Replace(s, ",", " ", 1)
		return shared.ParseLoc(s)
	}
	sym := pieces[0]
	if getPiece(2) == "at" {
		loc := parseLoc(getPiece(3))
		root[sym] = func() *shared.Loc {
			return &loc
		}
	} else if getPiece(3) == "from" {
		delta := parseLoc(getPiece(2))
		otherID := getPiece(4)
		root[sym] = func() *shared.Loc {
			if otherFunc, ok := root[otherID]; ok {
				loc := otherFunc()
				if loc != nil {
					result := loc.Delta(delta)
					return &result
				}
			}
			return nil
		}
	} else if getPiece(2) == "between" {
		firstID, secondID := getPiece(3), getPiece(5)
		root[sym] = func() *shared.Loc {
			firstFunc := root[firstID]
			if firstFunc == nil {
				return nil
			}
			secondFunc := root[secondID]
			if secondFunc == nil {
				return nil
			}
			firstLoc := firstFunc()
			if firstLoc == nil {
				return nil
			}
			secondLoc := secondFunc()
			if secondLoc == nil {
				return nil
			}
			return deriveBetween(firstLoc, secondLoc)
		}
	}
}

func deriveBetween(a, b *shared.Loc) *shared.Loc {
	x := a.X + (b.X-a.X)/2
	y := a.Y + (b.Y-a.Y)/2
	return &shared.Loc{X: x, Y: y}
}
