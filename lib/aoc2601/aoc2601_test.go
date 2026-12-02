package aoc2601

import (
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/denarced/advent-of-code/shared/inr"
	"github.com/stretchr/testify/require"
)

func TestDeriveExtreme(t *testing.T) {
	run := func(name string, mostCommon bool, expected int64) {
		t.Run(name, func(t *testing.T) {
			shared.InitTestLogging(t)
			req := require.New(t)

			lines, err := inr.ReadPath("testdata/in.txt")
			req.NoError(err, "failed to read test data")

			req.Equal(expected, DeriveExtreme(lines, mostCommon))
		})
	}

	run("most common", true, 186276)
	run("least common", false, 193050)
}
