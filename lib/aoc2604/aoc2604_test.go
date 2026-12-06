package aoc2604

import (
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/denarced/advent-of-code/shared/inr"
	"github.com/stretchr/testify/require"
)

func TestCountRequiredInstructions(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	lines, err := inr.ReadPath("testdata/in.txt")
	req.NoError(err, "failed to read test data")

	req.Equal(16, CountRequiredInstructions(lines))
}

func TestDeriveMinInstructionForBarcode(t *testing.T) {
	var tests = []struct {
		barcode  string
		expected int
	}{
		{"?rv", 2},
		{"??b?????", 1},
	}
	for _, each := range tests {
		t.Run(each.barcode, func(t *testing.T) {
			shared.InitTestLogging(t)
			require.Equal(t, each.expected, deriveMinInstructionForBarcode(each.barcode))
		})
	}
}
