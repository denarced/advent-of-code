package main

import (
	"fmt"

	"github.com/denarced/advent-of-code/lib/aoc2605"
	"github.com/denarced/advent-of-code/shared"
)

func main() {
	shared.InitLogging()
	shared.Logger.Info("Start.")

	id := "2026-05"
	//revive:disable-next-line:defer
	defer shared.SetupCPUProfiling(fmt.Sprintf("%s.profile", id))()
	lines, err := shared.ReadLinesFromFile(fmt.Sprintf("data/%s.txt", id))
	shared.Die(err, "ReadLinesFromFile")

	fmt.Printf("Sum of reachable numbers: %d\n", aoc2605.SumReachableNumbers(lines[0]))
	shared.Logger.Info("Done.")
}
