package main

import (
	"fmt"

	"github.com/denarced/advent-of-code/lib/aoc2606"
	"github.com/denarced/advent-of-code/shared"
)

func main() {
	shared.InitLogging()
	shared.Logger.Info("Start.")

	id := "2026-06"
	//revive:disable-next-line:defer
	defer shared.SetupCPUProfiling(fmt.Sprintf("%s.profile", id))()
	lines, err := shared.ReadLinesFromFile(fmt.Sprintf("data/%s.txt", id))
	shared.Die(err, "ReadLinesFromFile")

	fmt.Printf("Middle light ID: %d\n", aoc2606.DeriveMiddleLightID(lines))
	coord := aoc2606.DeriveCoordinate(
		lines,
		map[int]shared.Loc{
			1: {X: 47, Y: 30},
			2: {X: 29, Y: 59},
			3: {X: 56, Y: 35},
		},
		2026,
	)
	fmt.Printf("Coordinate:      %d,%d\n", coord.X, coord.Y)
	shared.Logger.Info("Done.")
}
