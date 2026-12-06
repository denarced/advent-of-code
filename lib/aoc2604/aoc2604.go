package aoc2604

import (
	"slices"
	"strings"

	"github.com/denarced/advent-of-code/shared"
)

func CountRequiredInstructions(lines []string, sumOfLines bool) int {
	shared.Logger.Info(
		"Count required instructions.",
		"sum", sumOfLines,
		"line count", len(lines),
	)
	var sum int
	if sumOfLines {
		for _, each := range lines {
			count := deriveMinInstructionForBarcode(each)
			shared.Logger.Info("Instructions derived for barcode.", "barcode", each, "count", count)
			sum += count
		}
	} else {
		joined := strings.Join(lines, "")
		sum = deriveMinInstructionForBarcode(joined)
	}
	shared.Logger.Info("Required instructions summed.", "sum", sum)
	return sum
}

func deriveMinInstructionForBarcode(barcode string) int {
	// I.e. is barcode filled with '?'.
	if !slices.ContainsFunc([]rune(barcode), func(r rune) bool {
		return r != '?'
	}) {
		return 1
	}
	glyphs := []rune(barcode)
	for l := 1; l < len(glyphs); l++ {
		if bubble(l, glyphs) {
			return l
		}
	}
	return len(glyphs)
}

func bubble(width int, barcodeRunes []rune) bool {
mainLoop:
	for i := range width {
		var joker *rune
		for j := i; j < len(barcodeRunes); j += width {
			r := barcodeRunes[j]
			if r != '?' {
				if joker == nil {
					joker = &r
				} else if *joker != r {
					break mainLoop
				}
			}
		}
		if i == width-1 {
			return true
		}
	}
	return false
}
