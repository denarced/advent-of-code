package aoc2602

import (
	"slices"
	"strings"

	"github.com/denarced/advent-of-code/shared"
)

func CountSteps(program string) int {
	shared.Logger.Info("Count steps.", "program length", len(program))
	waypoints := []rune("roygbv")
	var position int
	for _, r := range strings.TrimSpace(program) {
		offset := slices.Index(waypoints, r)
		startOffset := position % len(waypoints)
		if startOffset < offset {
			position += (offset - startOffset)
		} else {
			position += len(waypoints) - (startOffset - offset)
		}
	}
	shared.Logger.Info("Steps counted.", "count", position)
	return position
}
