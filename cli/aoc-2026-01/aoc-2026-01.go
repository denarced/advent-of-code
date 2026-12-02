package main

import (
	"fmt"

	"github.com/denarced/advent-of-code/lib/aoc2601"
	"github.com/denarced/advent-of-code/shared"
)

func main() {
	shared.InitLogging()
	shared.Logger.Info("Start.")

	id := "2026-01"
	//revive:disable-next-line:defer
	defer shared.SetupCPUProfiling(fmt.Sprintf("%s.profile", id))()
	lines, err := shared.ReadLinesFromFile(fmt.Sprintf("data/%s.txt", id))
	shared.Die(err, "ReadLinesFromFile")

	fmt.Printf("Most common: %d\n", aoc2601.DeriveExtreme(lines, true))
	fmt.Printf("Least common: %d\n", aoc2601.DeriveExtreme(lines, false))
	shared.Logger.Info("Done.")
}
