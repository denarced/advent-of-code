package main

import (
	"fmt"

	"github.com/denarced/advent-of-code/lib/aoc2602"
	"github.com/denarced/advent-of-code/shared"
)

func main() {
	shared.InitLogging()
	shared.Logger.Info("Start.")

	id := "2026-02"
	//revive:disable-next-line:defer
	defer shared.SetupCPUProfiling(fmt.Sprintf("%s.profile", id))()
	lines, err := shared.ReadLinesFromFile(fmt.Sprintf("data/%s.txt", id))
	shared.Die(err, "ReadLinesFromFile")

	fmt.Println("Steps:")
	fmt.Printf("    Direct:    %d\n", aoc2602.CountSteps(lines[0]))
	fmt.Printf("    Prolonged: %d\n", aoc2602.CountLongestSteps(lines[0]))
	shared.Logger.Info("Done.")
}
