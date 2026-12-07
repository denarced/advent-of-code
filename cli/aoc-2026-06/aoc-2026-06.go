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
	shared.Logger.Info("Done.")
}
