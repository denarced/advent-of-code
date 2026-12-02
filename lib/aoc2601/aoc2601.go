package aoc2601

import (
	"slices"
	"strconv"
	"strings"

	"github.com/denarced/advent-of-code/shared"
)

func DeriveExtreme(lines []string, mostCommon bool) int64 {
	shared.Logger.Info("Derive extreme end of values.", "line count", len(lines))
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
	trip := deriveExtremeEndOfFrequencies(freq, 3, mostCommon)
	result := trip[0]
	for _, each := range trip[1:] {
		next := result * each
		if result > 0 && each > 0 && (next < result || next < each) {
			panic("integer overflow")
		}
		result = next
	}

	shared.Logger.Info(
		"Extreme derived.",
		"most common", mostCommon,
		"product", result,
		"values", trip,
	)
	return result
}

func deriveExtremeEndOfFrequencies(freq map[int64]int, count int, mostCommon bool) []int64 {
	var sorted []int
	for _, each := range freq {
		sorted = append(sorted, each)
	}
	slices.SortFunc(sorted, func(a, b int) int {
		if mostCommon {
			return a - b
		}
		return b - a
	})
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
