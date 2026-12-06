package aoc2605

import (
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/stretchr/testify/require"
)

func TestSumReachableNumbers(t *testing.T) {
	shared.InitTestLogging(t)
	require.Equal(t, 4268, SumReachableNumbers("[9] [*9] [/2] [1->9] [oct] [bksp]"))
}
