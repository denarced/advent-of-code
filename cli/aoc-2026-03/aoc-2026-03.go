package main

import (
	"fmt"

	"github.com/denarced/advent-of-code/lib/aoc2603"
	"github.com/denarced/advent-of-code/shared"
)

func main() {
	shared.InitLogging()
	shared.Logger.Info("Start.")

	id := "2026-03"
	//revive:disable-next-line:defer
	defer shared.SetupCPUProfiling(fmt.Sprintf("%s.profile", id))()
	lines, err := shared.ReadLinesFromFile(fmt.Sprintf("data/%s.txt", id))
	shared.Die(err, "ReadLinesFromFile")

	fmt.Println("Count:")
	fmt.Printf("    Squares:    %d\n", aoc2603.CountSquares(lines))
	fmt.Printf("    Rectangles: %d\n", aoc2603.CountRectangles(lines))
	shared.Logger.Info("Done.")
}
