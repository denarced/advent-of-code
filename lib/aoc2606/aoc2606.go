package aoc2606

import (
	"slices"
	"strings"

	"github.com/denarced/advent-of-code/shared"
)

func DeriveMiddleLightID(lines []string) int {
	idToNode := parseLines(lines)
	shared.Logger.Info("Derive middle light ID.", "node count", len(idToNode))
	for len(idToNode) > 1 {
		ids := findOuterIDs(idToNode)
		shared.Logger.Info(
			"Drop outer layer.",
			"current node count", len(idToNode),
			"dropped ID count", len(ids),
		)
		for _, each := range ids {
			removeNode(idToNode, each)
		}
	}
	for id := range idToNode {
		shared.Logger.Info("Middle light ID derived.", "ID", id)
		return id
	}
	panic("impossible, idToNode should have exactly one key-value")
}

func parseLines(lines []string) map[int]*node {
	idToNode := map[int]*node{}
	for _, each := range lines {
		trimmed := strings.TrimSpace(each)
		if trimmed == "" {
			continue
		}
		pieces := strings.Split(trimmed, "-")
		if len(pieces) != 2 {
			shared.Logger.Error("Corrupted line.", "line", each, "pieces", pieces)
			panic("invalid line: " + each)
		}
		rootNodeID := shared.ParseIntOrDie(pieces[0])
		rootNode, ok := idToNode[rootNodeID]
		if !ok {
			rootNode = &node{ID: rootNodeID}
			idToNode[rootNodeID] = rootNode
		}
		for _, each := range strings.Split(pieces[1], ",") {
			nodeID := shared.ParseIntOrDie(each)
			nod, ok := idToNode[nodeID]
			if !ok {
				nod = &node{ID: nodeID}
				idToNode[nodeID] = nod
			}
			idToNode[nodeID].links = append(idToNode[nodeID].links, rootNode)
			rootNode.links = append(rootNode.links, nod)
		}
	}
	return idToNode
}

type node struct {
	ID    int
	links []*node
}

func findOuterIDs(idToNode map[int]*node) []int {
	var ids []int
	for i, each := range idToNode {
		linkCount := len(each.links)
		if linkCount == 2 || linkCount == 3 {
			ids = append(ids, i)
		}
	}
	slices.Sort(ids)
	return ids
}

func removeNode(idToNode map[int]*node, id int) {
	nod := idToNode[id]
	delete(idToNode, id)
	for _, each := range nod.links {
		reduced := slices.DeleteFunc(each.links, func(near *node) bool {
			return near == nod
		})
		each.links = reduced
	}
}
