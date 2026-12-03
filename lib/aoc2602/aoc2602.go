package aoc2602

import (
	"slices"
	"strings"

	"github.com/denarced/advent-of-code/shared"
)

var waypoints = []rune("roygbv")

func CountSteps(program string) int {
	shared.Logger.Info("Count steps.", "program length", len(program))
	var position int
	for _, r := range strings.TrimSpace(program) {
		offset := slices.Index(waypoints, r)
		startOffset := position % len(waypoints)
		position += deriveIncrease(startOffset, offset)
	}
	shared.Logger.Info("Steps counted.", "count", position)
	return position
}

func CountLongestSteps(program string) int {
	shared.Logger.Info("Count prolonged steps.", "program length", len(program))
	counts := map[rune]int{}
	var position int
	for _, r := range strings.TrimSpace(program) {
		counts[r]++
	}
	for len(counts) > 0 {
		startOffset := position % len(waypoints)
		currentWaypoint := waypoints[startOffset]
		var chosenWaypoint rune
		var chosenIncrease int
		if _, ok := counts[currentWaypoint]; ok {
			chosenWaypoint = currentWaypoint
			chosenIncrease = len(waypoints)
		} else {
			var chosen rune
			var increase int
			for waypoint := range counts {
				cand := deriveIncrease(startOffset, slices.Index(waypoints, waypoint))
				if cand > increase {
					increase = cand
					chosen = waypoint
				}
			}
			chosenWaypoint = chosen
			chosenIncrease = increase
		}
		if shared.IsDebugEnabled() {
			shared.Logger.Debug(
				"Take a step.",
				"pos-src", position,
				"pos-dst", position+chosenIncrease,
				"way-src", string(currentWaypoint),
				"way-dst", string(chosenWaypoint),
				"increase", chosenIncrease,
			)
		}
		counts[chosenWaypoint]--
		if counts[chosenWaypoint] <= 0 {
			delete(counts, chosenWaypoint)
		}
		position += chosenIncrease
	}
	shared.Logger.Info("Prolonged steps counted.", "count", position)
	return position
}

func deriveIncrease(start, end int) int {
	if start < end {
		return (end - start)
	}
	return len(waypoints) - (start - end)
}
