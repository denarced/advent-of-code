package main

import (
	"fmt"

	"github.com/denarced/advent-of-code/lib/aoc2604"
	"github.com/denarced/advent-of-code/shared"
)

func main() {
	shared.InitLogging()
	shared.Logger.Info("Start.")

	id := "2026-04"
	//revive:disable-next-line:defer
	defer shared.SetupCPUProfiling(fmt.Sprintf("%s.profile", id))()
	lines, err := shared.ReadLinesFromFile(fmt.Sprintf("data/%s.txt", id))
	shared.Die(err, "ReadLinesFromFile")

	fmt.Println("Required instructions:")
	fmt.Printf("    Sum:          %d\n", aoc2604.CountRequiredInstructions(lines, true))
	fmt.Printf("    Concatenated: %d\n", aoc2604.CountRequiredInstructions(lines, false))
	shared.Logger.Info("Done.")
}
