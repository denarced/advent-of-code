package aoc2606

import (
	"slices"
	"testing"

	"github.com/denarced/advent-of-code/shared"
	"github.com/denarced/advent-of-code/shared/inr"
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
