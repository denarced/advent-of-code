package aoc2605

import (
	"fmt"
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/stretchr/testify/require"
)

func TestSumReachableNumbers(t *testing.T) {
	run := func(limit, maxValue int, expected int) {
		t.Run(fmt.Sprintf("limit:%d", limit), func(t *testing.T) {
			shared.InitTestLogging(t)
			require.Equal(
				t,
				expected,
				SumReachableNumbers("[9] [*9] [/2] [1->9] [oct] [bksp]", limit, maxValue),
			)
		})
	}
	run(3, -1, 4268)
	run(-1, 9999, 35332647)
}
