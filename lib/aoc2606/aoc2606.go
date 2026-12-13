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

func DeriveCoordinate(lines []string, locs map[int]shared.Loc, id int) shared.Loc {
	shared.Logger.Info("Derive coordinate.", "line count", len(lines), "ID", id)
	idToNode := parseLines(lines)
	pivotID := gridify(idToNode)
	head, tail := splitHeadAndTail(locs)
	for flip := range 4 {
		idToNodeCopy := copyMapping(idToNode)
		switch flip {
		case 0:
		case 1:
			flipHorizontal(idToNodeCopy, pivotID)
		case 2:
			flipVertical(idToNodeCopy, pivotID)
		case 3:
			flipHorizontal(idToNodeCopy, pivotID)
			flipVertical(idToNodeCopy, pivotID)
		default:
			panic("no such flip")
		}

	rotateLoop:
		for rotateIndex := range 4 {
			if rotateIndex > 0 {
				rotate(idToNodeCopy, pivotID)
			}
			lineUp(idToNodeCopy, head, locs[head])
			for _, each := range tail {
				if locs[each] != *idToNodeCopy[each].loc {
					continue rotateLoop
				}
			}
			result := *idToNodeCopy[id].loc
			shared.Logger.Info("Coordinate found.", "ID", id, "loc", result)
			return result
		}
	}

	panic("consider crying")
}

func splitHeadAndTail(locs map[int]shared.Loc) (head int, tail []int) {
	first := true
	for each := range locs {
		if first {
			head = each
			first = false
		} else {
			tail = append(tail, each)
		}
	}
	return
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
			if slices.Contains(idToNode[nodeID].links, rootNode) {
				continue
			}
			idToNode[nodeID].links = append(idToNode[nodeID].links, rootNode)
			rootNode.links = append(rootNode.links, nod)
		}
	}
	for _, each := range idToNode {
		each.dirs = make([]shared.Direction, len(each.links))
	}
	return idToNode
}

type node struct {
	ID    int
	links []*node
	dirs  []shared.Direction
	loc   *shared.Loc
}

func findIDs(idToNode map[int]*node, includedLinkCounts ...int) []int {
	var ids []int
	for i, each := range idToNode {
		linkCount := len(each.links)
		var countMatches bool
		for _, count := range includedLinkCounts {
			if linkCount == count {
				countMatches = true
				break
			}
		}
		if countMatches {
			ids = append(ids, i)
		}
	}
	slices.Sort(ids)
	shared.Logger.Debug("FindIds.", "result", ids)
	return ids
}

func findOuterIDs(idToNode map[int]*node) []int {
	return findIDs(idToNode, 2, 3)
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

func gridify(idToNode map[int]*node) int {
	cornerIDs := findIDs(idToNode, 2)
	topLeftID := pickMinimum(cornerIDs)
	eastOfFirstID, southOfFirstID := deriveCornerAdjacent(idToNode[topLeftID])
	shared.Logger.Info(
		"Gridify.",
		"top left", topLeftID,
		"east", eastOfFirstID,
		"south", southOfFirstID,
	)
	pairSide(idToNode, topLeftID, eastOfFirstID, shared.RealEast)
	pairSide(idToNode, topLeftID, southOfFirstID, shared.RealSouth)

	linked := true
	for linked {
		linked = false

		for id := range idToNode {
			if defineDirections(idToNode, id) {
				linked = true
			}
		}
	}

	topLeftNode := idToNode[topLeftID]
	topLeftNode.loc = &shared.Loc{}
	nodes := []*node{topLeftNode}
	for len(nodes) > 0 {
		var nextNodes []*node
		for _, each := range nodes {
			for i, adj := range each.links {
				if adj.loc == nil {
					next := each.loc.Delta(shared.Loc(each.dirs[i]))
					adj.loc = &next
					nextNodes = append(nextNodes, adj)
				}
			}
		}
		nodes = nextNodes
	}
	return topLeftID
}

func pickMinimum(values []int) int {
	minimum := values[0]
	for _, each := range values[1:] {
		minimum = min(minimum, each)
	}
	return minimum
}

func getLinkIndex(links []*node, sought *node) int {
	for i, each := range links {
		if each == sought {
			return i
		}
	}
	panic("didn't find second index")
}

func pairNodes(idToNode map[int]*node, first, second int, dir shared.Direction) {
	secondInFirstIndex := getLinkIndex(idToNode[first].links, idToNode[second])
	firstInSecondIndex := getLinkIndex(idToNode[second].links, idToNode[first])
	idToNode[first].dirs[secondInFirstIndex] = dir
	idToNode[second].dirs[firstInSecondIndex] = dir.TurnRight().TurnRight()
}

type joint struct {
	nod *node
	dir shared.Direction
}

type loop struct {
	dirs []shared.Direction
	ids  []int
}

func defineDirections(idToNode map[int]*node, id int) (linked bool) {
	nod := idToNode[id]
	for dirIndex, dir := range nod.dirs {
		if isZeroDir(dir) {
			continue
		}
		head := shared.AddLink(nil, joint{
			nod: nod.links[dirIndex],
			dir: dir,
		})
		var loops []loop
		dive(
			idToNode,
			head,
			3,
			func(link *shared.Link[joint]) {
				if link.Item.nod == nod {
					var dirs []shared.Direction
					var ids []int
					for link != nil {
						dirs = slices.Insert(dirs, 0, link.Item.dir)
						ids = slices.Insert(ids, 0, link.Item.nod.ID)
						link = link.Parent
					}
					aLoop := loop{dirs: dirs, ids: ids}
					loops = append(loops, aLoop)
				}
			},
		)
		if loops == nil {
			continue
		}
		for _, aLoop := range loops {
			for i, dir := range aLoop.dirs {
				if !isZeroDir(dir) {
					continue
				}

				direction := aLoop.dirs[shared.ModForIndex(i-2, len(aLoop.dirs))].Reverse()
				if isZeroDir(direction) {
					continue
				}
				fromID := aLoop.ids[shared.ModForIndex(i-1, len(aLoop.ids))]
				toID := aLoop.ids[i]
				pairNodes(idToNode, fromID, toID, direction)
				linked = true
			}
		}
	}
	return
}

func dive(
	idToNode map[int]*node,
	head *shared.Link[joint],
	remaining int,
	cb func(*shared.Link[joint]),
) {
	if remaining == 0 {
		cb(head)
		return
	}

	for i, each := range head.Item.nod.links {
		if hasBeenStepped(head, each) {
			continue
		}
		dive(
			idToNode,
			shared.AddLink(
				head,
				joint{
					nod: each,
					dir: head.Item.nod.dirs[i],
				},
			),
			remaining-1,
			cb,
		)
	}
}

func hasBeenStepped(head *shared.Link[joint], nod *node) bool {
	for head != nil {
		if head.Item.nod == nod {
			return true
		}
		head = head.Parent
	}
	return false
}

func isZeroDir(dir shared.Direction) bool {
	return dir.X == 0 && dir.Y == 0
}

func deriveCornerAdjacent(nod *node) (east, south int) {
	if len(nod.links) != 2 {
		panic("invalid corner node")
	}
	east, south = nod.links[0].ID, nod.links[1].ID
	if east > south {
		east, south = south, east
	}
	return
}

func pairSide(idToNode map[int]*node, firstID, secondID int, dir shared.Direction) {
	startID := firstID
	nod := idToNode[firstID]
	sideNodeCount := 1
	for nod != nil {
		pairNodes(idToNode, firstID, secondID, dir)
		sideNodeCount++
		previousFirstID := firstID
		firstID = secondID
		nod = idToNode[secondID]
		var tripFound bool
		for _, each := range nod.links {
			if len(each.links) == 3 && each.ID != previousFirstID {
				secondID = each.ID
				tripFound = true
				break
			}
		}
		if !tripFound {
			break
		}
	}
	for _, each := range nod.links {
		if len(each.links) == 2 && each.ID != startID {
			pairNodes(idToNode, firstID, each.ID, dir)
			sideNodeCount++
			shared.Logger.Info("Side node count derived.", "count", sideNodeCount)
			return
		}
	}
	panic("impossible x9")
}

func copyMapping(idToNode map[int]*node) map[int]*node {
	copied := make(map[int]*node, len(idToNode))
	for id, nod := range idToNode {
		loc := *nod.loc
		copied[id] = &node{loc: &loc}
	}
	return copied
}

func flipHorizontal(idToNode map[int]*node, nodeID int) {
	loc := *idToNode[nodeID].loc
	for _, nod := range idToNode {
		nod.loc.X = loc.X - nod.loc.X - loc.X
	}
}

func flipVertical(idToNode map[int]*node, nodeID int) {
	loc := *idToNode[nodeID].loc
	for _, nod := range idToNode {
		nod.loc.Y = loc.Y - nod.loc.Y - loc.Y
	}
}

func rotate(idToNode map[int]*node, nodeID int) {
	loc := *idToNode[nodeID].loc
	shared.Logger.Debug("Rotate.", "pivot loc", loc)
	for _, nod := range idToNode {
		x := nod.loc.X - loc.X
		y := nod.loc.Y - loc.Y
		rotated := shared.Loc{X: loc.X + y, Y: loc.Y - x}
		shared.Logger.Debug("Rotate.", "from", *nod.loc, "to", rotated, "x", x, "y", y)
		nod.loc = &rotated
	}
}

func lineUp(idToNode map[int]*node, nodeID int, loc shared.Loc) {
	fixPointLoc := *idToNode[nodeID].loc
	delta := shared.Loc{X: fixPointLoc.X - loc.X, Y: fixPointLoc.Y - loc.Y}
	shared.Logger.Debug("Line up point.", "focus point ID", nodeID, "delta", delta)
	for _, nod := range idToNode {
		nod.loc.X -= delta.X
		nod.loc.Y -= delta.Y
	}
}
