package aoc2602

import (
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/stretchr/testify/require"
)

func TestCountSteps(t *testing.T) {
	run := func(program string, expected int) {
		t.Run(program, func(t *testing.T) {
			shared.InitTestLogging(t)
			require.Equal(t, expected, CountSteps(program))
		})
	}

	run("obbvb", 16)
	run("roygbv", 11)
	run("vbgyor", 30)
	run("vvvvvv", 35)
}
