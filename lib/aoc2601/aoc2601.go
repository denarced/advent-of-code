package aoc2601

import (
	"slices"
	"strconv"
	"strings"

	"github.com/denarced/advent-of-code/shared"
)

func DeriveMostCommon(lines []string) int64 {
	shared.Logger.Info("Derive most common values.", "line count", len(lines))
	values := make([]int64, 0, len(lines))
	for _, each := range lines {
		tripped := strings.TrimSpace(each)
		if tripped == "" {
			continue
		}
		n, err := strconv.ParseInt(tripped, 10, 64)
		if err != nil {
			shared.Logger.Error("Failed to parse int.", "str", tripped, "err", err)
			panic(err)
		}
		values = append(values, n)
	}
	slices.Sort(values)
	freq := map[int64]int{}
	for _, each := range values {
		freq[each]++
	}
	trip := deriveHighestFrequencies(freq, 3)
	result := trip[0]
	for _, each := range trip[1:] {
		next := result * each
		if result > 0 && each > 0 && (next < result || next < each) {
			panic("integer overflow")
		}
		result = next
	}

	shared.Logger.Info("Most common derived.", "product", result, "values", trip)
	return result
}

func deriveHighestFrequencies(freq map[int64]int, count int) []int64 {
	var sorted []int
	for _, each := range freq {
		sorted = append(sorted, each)
	}
	slices.Sort(sorted)
	var topFreqs []int
	for i := len(sorted) - 1; i >= len(sorted)-count; i-- {
		topFreqs = append(topFreqs, sorted[i])
	}
	var result []int64
	for value, freq := range freq {
		if slices.Contains(topFreqs, freq) {
			result = append(result, value)
		}
	}
	return result
}
