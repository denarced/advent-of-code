package aoc2603

import (
	"fmt"
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/denarced/advent-of-code/shared/inr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCountSquares(t *testing.T) {
	for _, each := range []struct {
		filen    string
		expected int
	}{
		{"square_01.txt", 1},
		{"square_02.txt", 1},
		{"square_03.txt", 5},
		{"square_04.txt", 30},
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

func TestCountRectangles(t *testing.T) {
	for _, each := range []struct {
		filen    string
		expected int
	}{
		{"rect_01.txt", 1},
		{"rect_02.txt", 1},
		{"rect_03.txt", 1},
		{"rect_04.txt", 6},
		{"rect_05.txt", 6},
		{"rect_06.txt", 196},
	} {
		t.Run(each.filen, func(t *testing.T) {
			shared.InitTestLogging(t)
			req := require.New(t)

			lines, err := inr.ReadPath(fmt.Sprintf("testdata/%s", each.filen))
			req.NoError(err, "failed to read test data")

			req.Equal(each.expected, CountRectangles(lines))
		})
	}
}

func TestReflect(t *testing.T) {
	run := func(a, b shared.Loc, ok bool, m, n shared.Loc) {
		t.Run(fmt.Sprintf("%v and %v", a, b), func(t *testing.T) {
			ass := assert.New(t)

			possible, r, s := reflect(a, b)

			ass.Equal(ok, possible, "ok")
			ass.Equal(m, r, "m == r")
			ass.Equal(n, s, "n == s")
		})
	}

	lo := func(x, y int) shared.Loc { return shared.Loc{X: x, Y: y} }
	run(lo(4, 0), lo(6, 1), true, lo(3, 2), lo(5, 3))
	run(lo(2, 0), lo(0, 2), true, lo(4, 2), lo(2, 4))
	run(lo(0, 0), lo(0, 1), false, lo(0, 0), lo(0, 0))
	run(lo(0, 0), lo(1, 1), false, lo(0, 0), lo(0, 0))
	run(lo(1, 0), lo(3, 2), false, lo(0, 0), lo(0, 0))
}
