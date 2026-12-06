package aoc2605

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/denarced/advent-of-code/shared"
	"github.com/denarced/gent"
)

func SumReachableNumbers(buttonLabel string, limit, maxValue int) int {
	shared.Logger.Info(
		"Sum reachable numbers.",
		"button label", buttonLabel,
		"limit", limit,
		"max value", maxValue,
	)
	distinct := gent.NewSet(0)
	buttons := parseButtons(buttonLabel)
	shared.Logger.Info("Buttons parsed.", "count", len(buttons))
	var seen [][]int
	if limit < 0 {
		seen = make([][]int, len(buttons))
	}
	var skipCount int
	dive(distinct, seen, 0, limit, maxValue, buttons, &skipCount)
	var sum int
	distinct.ForEachAll(func(i int) {
		sum += i
	})
	shared.Logger.Info(
		"Reached numbers summed.",
		"sum", sum,
		"count", distinct.Count(),
		"skip count", skipCount,
	)
	return sum
}

func parseButtons(buttonLabel string) []buttonFunc {
	labels := strings.Fields(buttonLabel)
	var buttons []buttonFunc
	for _, each := range labels {
		if each == "" {
			continue
		}
		btn := parseButton(each)
		buttons = append(buttons, btn)
	}
	return buttons
}

type buttonFunc func(int) int

func parseButton(label string) buttonFunc {
	nested := label[1 : len(label)-1]
	if nested[0] == '*' {
		value := parseIntOrPanic(nested[1:])
		return func(i int) int {
			return i * value
		}
	}
	if nested[0] == '/' {
		value := parseIntOrPanic(nested[1:])
		return func(i int) int {
			return i / value
		}
	}
	if nested == "oct" {
		return func(i int) int {
			octal := fmt.Sprintf("%#o", i)
			return parseIntOrPanic(octal)
		}
	}
	if nested == "bksp" {
		return func(i int) int {
			return i / 10
		}
	}
	if strings.Contains(nested, "->") {
		pieces := strings.Split(nested, "->")
		from, to := []rune(pieces[0])[0], []rune(pieces[1])[0]
		return func(i int) int {
			s := strconv.Itoa(i)
			var swapped []rune
			for _, c := range s {
				if c == from {
					swapped = append(swapped, to)
				} else {
					swapped = append(swapped, c)
				}
			}
			return parseIntOrPanic(string(swapped))
		}
	}
	value := parseIntOrPanic(nested)
	return func(i int) int {
		if i == 0 {
			return value
		}
		return i*10 + value
	}
}

func parseIntOrPanic(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(fmt.Sprintf("int parse failed, value: %s, err: %s", s, err))
	}
	return i
}

func dive(
	distinct *gent.Set[int],
	seen [][]int,
	n, clicks, maxValue int,
	buttons []buttonFunc,
	skipCount *int,
) {
	distinct.Add(n)
	if clicks == 0 {
		return
	}

	for i, btn := range buttons {
		seenIndex := -1
		if seen != nil {
			var exists bool
			seenIndex, exists = slices.BinarySearch(seen[i], n)
			if exists {
				*skipCount++
				continue
			}
		}
		newValue := btn(n)
		if maxValue > 0 && newValue > maxValue {
			continue
		}
		if seenIndex >= 0 {
			seen[i] = slices.Insert(seen[i], seenIndex, n)
		}
		shared.Logger.Debug("Clicked.", "level", clicks, "from", n, "to", newValue)
		dive(distinct, seen, newValue, clicks-1, maxValue, buttons, skipCount)
	}
}
