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

func TestCountLongestSteps(t *testing.T) {
	run := func(program string, expected int) {
		t.Run(program, func(t *testing.T) {
			shared.InitTestLogging(t)
			require.Equal(t, expected, CountLongestSteps(program))
		})
	}

	run("rybryb", 32)
	run("vrvbvg", 33)
	run("groovyyoyo", 55)
	run("roygbvroygbvroygbv", 103)
}
