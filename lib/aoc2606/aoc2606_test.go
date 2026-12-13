package aoc2606

import (
	"fmt"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/denarced/advent-of-code/shared/inr"
	"github.com/denarced/gent"
	"github.com/stretchr/testify/require"
)

func TestDeriveMiddleLightID(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	lines, err := inr.ReadPath("testdata/in.txt")
	req.NoError(err, "failed to read test data")

	req.Equal(6, DeriveMiddleLightID(lines))
}

func TestParseLines(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	// EXERCISE
	idToNode := parseLines(
		[]string{
			"1-2",
			"3-4,2",
			"4-1",
			"5-1",
		},
	)

	// VERIFY
	req.Len(idToNode, 5, "node count")

	verifyNode := func(nodeID int, linkIDs []int, message string) {
		actualID, actualLinkIDs := extractNode(idToNode[nodeID])
		req.Equalf(nodeID, actualID, "%s ID", nodeID)
		req.Equalf(linkIDs, actualLinkIDs, "%s link IDs", message)
	}
	verifyNode(1, []int{2, 4, 5}, "first")
	verifyNode(2, []int{1, 3}, "second")
	verifyNode(3, []int{2, 4}, "third")
	verifyNode(4, []int{1, 3}, "fourth")
	verifyNode(5, []int{1}, "fifth")
}

func extractNode(nod *node) (int, []int) {
	var linkIDs []int
	for _, each := range nod.links {
		linkIDs = append(linkIDs, each.ID)
	}
	slices.Sort(linkIDs)
	return nod.ID, linkIDs
}

func TestGridify(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	createLines := func() []string {
		var lines []string
		addLine := func(root int, linkIDs ...int) {
			strIDs := make([]string, len(linkIDs))
			for i, each := range linkIDs {
				strIDs[i] = strconv.Itoa(each)
			}
			joined := strings.Join(strIDs, ",")
			lines = append(lines, fmt.Sprintf("%d-%s", root, joined))
		}
		// Center
		addLine(11, 7, 10, 12, 15)
		// Middle: nw, ne, se, sw
		addLine(6, 7, 10, 5, 2)
		addLine(8, 12, 18, 4, 7)
		addLine(16, 12, 20, 22, 15)
		addLine(14, 15, 24, 13, 10)
		// Corners: nw, ne, se, sw
		addLine(1, 2, 5)
		addLine(17, 4, 18)
		addLine(21, 20, 22)
		addLine(25, 24, 13)
		// Middle cross to the sides: n, w, s, e
		addLine(3, 2, 4, 7)
		addLine(9, 5, 10, 13)
		addLine(23, 24, 15, 22)
		addLine(19, 18, 12, 20)

		return lines
	}

	idToNode := parseLines(createLines())
	gridify(idToNode)

	expected := []string{
		"1-2 1 -> 2 east",
		"1-2 2 -> 1 west",

		"1-5 1 -> 5 south",
		"1-5 5 -> 1 north",

		"13-14 13 -> 14 east",
		"13-14 14 -> 13 west",

		"17-18 17 -> 18 south",
		"17-18 18 -> 17 north",

		"2-6 2 -> 6 south",
		"2-6 6 -> 2 north",

		"24-25 24 -> 25 west",
		"24-25 25 -> 24 east",

		"3-7 3 -> 7 south",
		"3-7 7 -> 3 north",

		"4-8 4 -> 8 south",
		"4-8 8 -> 4 north",

		"5-6 5 -> 6 east",
		"5-6 6 -> 5 west",

		"9-10 10 -> 9 west",
		"9-10 9 -> 10 east",

		"10-11 10 -> 11 east",
		"10-11 11 -> 10 west",

		"10-14 10 -> 14 south",
		"10-14 14 -> 10 north",

		"11-12 11 -> 12 east",
		"11-12 12 -> 11 west",

		"11-15 11 -> 15 south",
		"11-15 15 -> 11 north",

		"12-16 12 -> 16 south",
		"12-16 16 -> 12 north",

		"12-19 12 -> 19 east",
		"12-19 19 -> 12 west",

		"13-25 13 -> 25 south",
		"13-25 25 -> 13 north",

		"14-15 14 -> 15 east",
		"14-15 15 -> 14 west",

		"14-24 14 -> 24 south",
		"14-24 24 -> 14 north",

		"15-16 15 -> 16 east",
		"15-16 16 -> 15 west",

		"15-23 15 -> 23 south",
		"15-23 23 -> 15 north",

		"16-20 16 -> 20 east",
		"16-20 20 -> 16 west",

		"16-22 16 -> 22 south",
		"16-22 22 -> 16 north",

		"18-19 18 -> 19 south",
		"18-19 19 -> 18 north",

		"19-20 19 -> 20 south",
		"19-20 20 -> 19 north",

		"2-3 2 -> 3 east",
		"2-3 3 -> 2 west",

		"20-21 20 -> 21 south",
		"20-21 21 -> 20 north",

		"21-22 21 -> 22 west",
		"21-22 22 -> 21 east",

		"22-23 22 -> 23 west",
		"22-23 23 -> 22 east",

		"23-24 23 -> 24 west",
		"23-24 24 -> 23 east",

		"3-4 3 -> 4 east",
		"3-4 4 -> 3 west",

		"4-17 17 -> 4 west",
		"4-17 4 -> 17 east",

		"5-9 5 -> 9 south",
		"5-9 9 -> 5 north",

		"6-10 10 -> 6 north",
		"6-10 6 -> 10 south",

		"6-7 6 -> 7 east",
		"6-7 7 -> 6 west",

		"7-11 11 -> 7 north",
		"7-11 7 -> 11 south",

		"7-8 7 -> 8 east",
		"7-8 8 -> 7 west",

		"8-12 12 -> 8 north",
		"8-12 8 -> 12 south",

		"8-18 18 -> 8 west",
		"8-18 8 -> 18 east",

		"9-13 13 -> 9 north",
		"9-13 9 -> 13 south",
	}
	slices.Sort(expected)
	req.Equal(expected, reportGrid(idToNode))

	req.Equal(shared.Loc{X: 0, Y: -1}, *idToNode[5].loc)
	req.Equal(shared.Loc{X: 1, Y: -2}, *idToNode[10].loc)
	req.Equal(shared.Loc{X: 4, Y: -3}, *idToNode[20].loc)
	req.Equal(shared.Loc{X: 4, Y: -4}, *idToNode[21].loc)
}

func TestGridifyWithExample(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	lines, err := inr.ReadPath("testdata/in.txt")
	req.NoError(err, "failed to read test data")

	idToNode := parseLines(lines)
	gridify(idToNode)

	gridLines := reportGrid(idToNode)
	req.Equal(
		[]string{
			"1-3 1 -> 3 east",
			"1-3 3 -> 1 west",

			"1-4 1 -> 4 west",
			"1-4 4 -> 1 east",

			"1-6 1 -> 6 north",
			"1-6 6 -> 1 south",

			"2-5 2 -> 5 east",
			"2-5 5 -> 2 west",

			"2-9 2 -> 9 south",
			"2-9 9 -> 2 north",

			"3-8 3 -> 8 north",
			"3-8 8 -> 3 south",

			"4-9 4 -> 9 north",
			"4-9 9 -> 4 south",

			"5-6 5 -> 6 south",
			"5-6 6 -> 5 north",

			"5-7 5 -> 7 east",
			"5-7 7 -> 5 west",

			"6-8 6 -> 8 east",
			"6-8 8 -> 6 west",

			"6-9 6 -> 9 west",
			"6-9 9 -> 6 east",

			"7-8 7 -> 8 south",
			"7-8 8 -> 7 north",
		},
		gridLines,
	)
}

func reportGrid(idToNode map[int]*node) []string {
	var lines []string
	for _, each := range idToNode {
		for i, dir := range each.dirs {
			if isZeroDir(dir) {
				continue
			}
			to := each.links[i]
			fromID, toID := each.ID, to.ID
			low, high := fromID, toID
			if low > high {
				low, high = high, low
			}
			lines = append(
				lines,
				fmt.Sprintf("%d-%d %d -> %d %s", low, high, fromID, toID, dirToString(dir)),
			)
		}
	}
	slices.Sort(lines)
	return lines
}

func dirToString(dir shared.Direction) string {
	switch dir {
	case shared.RealEast:
		return "east"
	case shared.RealSouth:
		return "south"
	case shared.RealWest:
		return "west"
	case shared.RealNorth:
		return "north"
	case shared.Direction{}:
		return "none"
	default:
		return "unknown"
	}
}

func TestPairNodes(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	firstNode := &node{ID: 1, dirs: []shared.Direction{{}}}
	secondNode := &node{ID: 2, dirs: []shared.Direction{{}}}
	firstNode.links = append(firstNode.links, secondNode)
	secondNode.links = append(secondNode.links, firstNode)

	pairNodes(
		map[int]*node{1: firstNode, 2: secondNode},
		1,
		2,
		shared.RealEast,
	)

	req.Equal(shared.RealEast, firstNode.dirs[0])
	req.Equal(shared.RealWest, secondNode.dirs[0])
}

func TestDeriveCoordinates(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	lines, err := inr.ReadPath("testdata/in.txt")
	req.NoError(err, "failed to read test data")

	coord := DeriveCoordinate(
		lines,
		map[int]shared.Loc{
			1: {X: 11, Y: 20},
			2: {X: 10, Y: 22},
			3: {X: 12, Y: 20},
		},
		7,
	)
	req.Equal(shared.Loc{X: 12, Y: 22}, coord)
}

func TestFlipHorizontal(t *testing.T) {
	req := require.New(t)

	ids := map[int]*node{
		1: &node{loc: &shared.Loc{X: 0, Y: 0}},
		2: &node{loc: &shared.Loc{X: 1, Y: 0}},
		3: &node{loc: &shared.Loc{X: 0, Y: 1}},
		4: &node{loc: &shared.Loc{X: 1, Y: 1}},
	}
	flipHorizontal(ids, 1)

	req.Equal(shared.Loc{X: 0, Y: 0}, *ids[1].loc)
	req.Equal(shared.Loc{X: -1, Y: 0}, *ids[2].loc)
	req.Equal(shared.Loc{X: 0, Y: 1}, *ids[3].loc)
	req.Equal(shared.Loc{X: -1, Y: 1}, *ids[4].loc)
}

func TestFlipVertical(t *testing.T) {
	req := require.New(t)

	ids := map[int]*node{
		1: &node{loc: &shared.Loc{X: 0, Y: 0}},
		2: &node{loc: &shared.Loc{X: -1, Y: 0}},
		3: &node{loc: &shared.Loc{X: 0, Y: -1}},
		4: &node{loc: &shared.Loc{X: -1, Y: -1}},
	}
	flipVertical(ids, 1)

	req.Equal(shared.Loc{X: 0, Y: 0}, *ids[1].loc)
	req.Equal(shared.Loc{X: -1, Y: 0}, *ids[2].loc)
	req.Equal(shared.Loc{X: 0, Y: 1}, *ids[3].loc)
	req.Equal(shared.Loc{X: -1, Y: 1}, *ids[4].loc)
}

func TestRotate(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	ids := generate4By4()
	rotate(ids, 6)

	req.Equal(shared.Loc{X: 1, Y: 1}, *ids[6].loc, "1st 6")
	req.Equal(shared.Loc{X: 3, Y: -1}, *ids[16].loc, "1st 16")
	req.Equal(shared.Loc{X: 3, Y: 2}, *ids[13].loc, "1st 13")

	rotate(ids, 6)

	req.Equal(shared.Loc{X: 1, Y: 1}, *ids[6].loc, "2nd 6")
	req.Equal(shared.Loc{X: -1, Y: -1}, *ids[16].loc, "2nd 16")
	req.Equal(shared.Loc{X: 2, Y: -1}, *ids[13].loc, "2nd 13")
}

func TestLineUp(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)

	ids := generate4By4()
	point := shared.Loc{X: 666, Y: -666}
	lineUp(ids, 6, point)

	req.Equal(point, *ids[6].loc)
	req.Equal(shared.Loc{X: 667, Y: -664}, *ids[15].loc)
}

// 13 14 15 16
//
//	9 10 11 12
//	5  6  7  8
//	1  2  3  4
func generate4By4() map[int]*node {
	ids := map[int]*node{}
	for y := range 4 {
		for x := range 4 {
			loc := shared.Loc{X: x, Y: y}
			id := y*4 + x + 1
			ids[id] = &node{loc: &loc}
		}
	}
	return ids
}

func TestGridifyNotNilLoc(t *testing.T) {
	shared.InitTestLogging(t)
	req := require.New(t)
	size := 21

	maxID := 2 * size * size
	randSource := rand.NewSource(13)
	rnd := rand.New(randSource)
	seen := gent.NewSet[int]()
	genID := func() int {
		id := rnd.Intn(maxID)
		for !seen.Add(id) {
			id = rnd.Intn(maxID)
		}
		return id
	}

	ids := make([][]int, size)
	for y := range size {
		line := make([]int, size)
		for x := range line {
			line[x] = genID()
		}
		ids[y] = line
	}

	var lines []string
	for y := range size {
		south := y < (size - 1)
		north := y > 0
		for x := range size {
			east := x < (size - 1)
			west := x > 0
			id := ids[y][x]
			var linkedIDs []int
			if east {
				linkedIDs = append(linkedIDs, ids[y][x+1])
			}
			if south {
				linkedIDs = append(linkedIDs, ids[y+1][x])
			}
			if west {
				linkedIDs = append(linkedIDs, ids[y][x-1])
			}
			if north {
				linkedIDs = append(linkedIDs, ids[y-1][x])
			}
			line := fmt.Sprintf("%d-%s", id, strings.Join(gent.Map(linkedIDs, strconv.Itoa), ","))
			lines = append(lines, line)
		}
	}
	idToNode := parseLines(lines)

	// EXERCISE
	topLeftID := gridify(idToNode)

	// Just a snapshot value, not verified.
	req.Equal(94, topLeftID)
	for id, nod := range idToNode {
		req.NotNilf(nod.loc, "nil loc in node: %d", id)
	}
}
