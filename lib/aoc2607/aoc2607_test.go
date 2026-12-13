package aoc2607

import (
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/denarced/advent-of-code/shared/inr"
	"github.com/stretchr/testify/require"
)

func TestFindShovel(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	lines, err := inr.ReadPath("testdata/in.txt")
	req.NoError(err, "failed to read test data")

	req.Equal(shared.Loc{X: 10185, Y: 13797}, FindShovel(lines))
}

func TestDeriveBetween(t *testing.T) {
	req := require.New(t)

	expected := shared.Loc{X: 6, Y: 8}
	a := &shared.Loc{X: 3, Y: 12}
	b := &shared.Loc{X: 9, Y: 4}
	req.Equal(expected, *deriveBetween(a, b))
	req.Equal(expected, *deriveBetween(b, a))
}
