package aoc2605

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/denarced/advent-of-code/shared"
	"github.com/denarced/gent"
)

func SumReachableNumbers(buttonLabel string) int {
	shared.Logger.Info("Sum reachable numbers.", "button label", buttonLabel)
	distinct := gent.NewSet(0)
	buttons := parseButtons(buttonLabel)
	shared.Logger.Info("Buttons parsed.", "count", len(buttons))
	dive(distinct, 0, 3, buttons)
	var sum int
	distinct.ForEachAll(func(i int) {
		sum += i
	})
	shared.Logger.Info("Reached numbers summed.", "sum", sum, "count", distinct.Count())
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

func dive(distinct *gent.Set[int], n, clicks int, buttons []buttonFunc) {
	distinct.Add(n)
	if clicks <= 0 {
		return
	}

	for _, btn := range buttons {
		newValue := btn(n)
		shared.Logger.Debug("Clicked.", "level", clicks, "from", n, "to", newValue)
		dive(distinct, newValue, clicks-1, buttons)
	}
}
