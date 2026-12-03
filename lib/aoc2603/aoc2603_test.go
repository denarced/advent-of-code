package aoc2603

import (
	"fmt"
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/denarced/advent-of-code/shared/inr"
	"github.com/stretchr/testify/require"
)

func TestCountSquares(t *testing.T) {
	for _, each := range []struct {
		filen    string
		expected int
	}{
		{"in.txt", 1},
		{"in2.txt", 1},
		{"in3.txt", 5},
		{"in4.txt", 30},
	} {
		t.Run(each.filen, func(t *testing.T) {
			shared.InitTestLogging(t)
			req := require.New(t)

			lines, err := inr.ReadPath(fmt.Sprintf("testdata/%s", each.filen))
			req.NoError(err, "failed to read test data")

			req.Equal(each.expected, CountSquares(lines))
		})
	}
}
