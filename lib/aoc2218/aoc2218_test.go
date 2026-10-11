package aoc2218

import (
	"slices"
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/denarced/advent-of-code/shared/inr"
	"github.com/denarced/gent"
	"github.com/stretchr/testify/require"
)

func TestDeriveSurfaceArea(t *testing.T) {
	run := func(external bool, expected int) {
		t.Run(gent.Tri(external, "external", "all"), func(t *testing.T) {
			shared.InitTestLogging(t)
			req := require.New(t)

			lines, err := inr.ReadPath("testdata/in.txt")
			req.NoError(err, "failed to read test data")

			req.Equal(expected, DeriveSurfaceArea(lines, external))
		})
	}

	run(false, 64)
	// run(true, 58)
}

func TestTouchesAir(t *testing.T) {
	run := func(trip [3]int, expected bool, name string) {
		t.Run(name, func(t *testing.T) {
			shared.InitTestLogging(t)
			req := require.New(t)

			// From all sides: X,Y,Z.
			// 2| ⊞
			// 1|⊞ ⊞
			// 0| ⊞
			allTrips := [][3]int{
				// Bottom point.
				{1, 1, 0},
				// Top point.
				{1, 1, 2},
				// Left most point from X POV.
				{0, 1, 1},
				// Right most point from X POV.
				{2, 1, 1},
				// Left most point from Y POV.
				{1, 0, 1},
				// Right most point from Y POV.
				{1, 2, 1},
				{9, 9, 9},
			}
			cube := createIntCube(allTrips)

			// EXERCISE
			airTouched := cube.touchesAir(trip, 0)

			// VERIFY
			req.Equal(expected, airTouched)
		})
	}

	run([3]int{1, 1, 1}, false, "immediately surrounded")
	run([3]int{3, 1, 1}, true, "unique x")
	run([3]int{1, 3, 1}, true, "unique y")
	run([3]int{1, 1, 3}, true, "unique z")
	run([3]int{1, 0, 0}, true, "near bottom middle on X side")
	run([3]int{0, 1, 0}, true, "near bottom middle on Y side")
	run([3]int{1, 2, 0}, true, "far bottom middle on X side")
	run([3]int{2, 1, 0}, true, "far bottom middle on Y side")
	run([3]int{0, 0, 1}, true, "middle Z near left on X side")
	run([3]int{2, 2, 1}, true, "middle Z far right on X side")
}

func TestTouchesAirWithBiggerStar(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	center := [3]int{5, 5, 5}
	cube := createIntCube(createStar(center, 2))
	// EXERCISE & VERIFY
	req.False(cube.touchesAir(center, 0))
}

func TestTouchesAirWithLeakingStar(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	center := [3]int{5, 5, 5}
	star := createStar(center, 3)
	// Poke a hole for air to get through.
	star = star[:len(star)-1]
	cube := createIntCube(star)
	// EXERCISE & VERIFY
	req.True(cube.touchesAir(center, 0))
}

func createStar(center [3]int, radius int) [][3]int {
	var star [][3]int
	for x := center[0] - radius; x <= center[0]+radius; x++ {
		for y := center[1] - radius; y <= center[1]+radius; y++ {
			for z := center[2] - radius; z <= center[2]+radius; z++ {
				if shared.Abs(
					center[0]-x,
				)+shared.Abs(
					center[1]-y,
				)+shared.Abs(
					center[2]-z,
				) == radius {
					point := center
					point[0] = x
					point[1] = y
					point[2] = z
					star = append(star, point)
				}
			}
		}
	}
	slices.SortFunc(star, func(a, b [3]int) int {
		for i := range 3 {
			d := a[i] - b[i]
			if d != 0 {
				return d
			}
		}
		return 0
	})
	return star
}
