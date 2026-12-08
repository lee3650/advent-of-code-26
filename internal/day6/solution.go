package day6

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Node struct {
	ID          int
	Connections []*Node
}

func (this *Node) String() string {
	var cids []int
	for _, child := range this.Connections {
		cids = append(cids, child.ID)
	}
	return fmt.Sprintf("{ ID: %v, Connections: %v }", this.ID, cids)
}

func (this *Node) UnseenConnections(seen map[int]bool) int {
	result := 0
	for _, v := range this.Connections {
		if !seen[v.ID] {
			result += 1
		}
	}
	return result
}

func (this *Node) IsEdge(seen map[int]bool, previousColumn map[int]bool, isLast bool) bool {
	// edge = either:
	// directly connected to a node in the previous column and
	// unseen connections = 2
	// or previous column is empty and unseen = 2

	if isLast {
		return this.UnseenConnections(seen) == 1
	}

	if len(previousColumn) == 0 {
		// first
		return this.UnseenConnections(seen) == 2
	}

	// otherwise, must be a node connected to the previous column
	// and have at least 2 unseen connections
	for _, v := range this.Connections {
		if previousColumn[v.ID] && this.UnseenConnections(seen) == 2 {
			return true
		}
	}

	return false
}

func (this *Node) IsCorner(seen map[int]bool, previousColumn map[int]bool, isLast bool) bool {
	if isLast {
		return this.UnseenConnections(seen) == 0
	}

	if len(previousColumn) == 0 {
		// first row
		return this.UnseenConnections(seen) == 1
	}

	// otherwise must be connected to previous row and have exactly 1 unseen connection
	for _, v := range this.Connections {
		if previousColumn[v.ID] && this.UnseenConnections(seen) == 1 {
			return true
		}
	}

	return false
}

func checkInvariants(nodes map[int]*Node) {
	connectionCounts := make(map[int]int)
	for _, v := range nodes {
		connectionCounts[len(v.Connections)] += 1
	}
	fmt.Printf("connectionCounts: %v\n", connectionCounts)
}

func BuildGrid(nodes map[int]*Node) (grid [][]int, height int, width int) {
	/*
		find column:
			find start corner
			travel along edge until you reach another corner
			edge = has only 3 connections that have not been seen yet
			corner = has only 2 unseen connections
			add each node to seen as you see it
			return column

			this will lead to the columns being alternatively reversed...
	*/

	checkInvariants(nodes)

	var start *Node

	for _, v := range nodes {
		if len(v.Connections) == 2 {
			start = v
			break
		}
	}

	if start == nil {
		fmt.Printf("error: couldn't find starting corner\n")
		return nil, 0, 0
	}

	seen := make(map[int]bool)

	previousColumn := make(map[int]bool)

	for start != nil {
		next := start

		var col []int

		// last corner has only 1 unseen connection
		isLast := start.UnseenConnections(seen) == 1

		// build column
		for next != nil {
			// for invariant check
			ogNext := next
			seen[next.ID] = true
			col = append(col, next.ID)
			for _, v := range next.Connections {
				// don't go backwards
				if _, alreadySeen := seen[v.ID]; alreadySeen {
					continue
				}

				if v.IsEdge(seen, previousColumn, isLast) {
					// edge node
					next = v
					break
				} else if v.IsCorner(seen, previousColumn, isLast) {
					// finish - found corner
					seen[v.ID] = true
					col = append(col, v.ID)
					next = nil
					break
				}
			}
			if ogNext == next {
				// something went wrong - all next elements were already seen
				fmt.Printf("error: something went wrong, all of the next elements were already seen!\n")
				break
			}
		}

		// something went wrong if len of last column was different - should be a square
		if len(grid) > 0 && len(col) != len(grid[len(grid)-1]) {
			fmt.Printf("error: len of last column was %v, length of column was %v\n", len(col), len(grid[len(grid)-1]))
			fmt.Printf("last col: %v, last grid col: %v\n", col, grid[len(grid)-1])
			panic("failed invariants")
		}
		grid = append(grid, col)

		for _, v := range col {
			previousColumn[v] = true
		}

		col = nil

		var found *Node = nil

		for _, v := range start.Connections {
			// new start is the only unvisited connected node
			if !seen[v.ID] {
				found = v
				break
			}
		}

		if found == nil {
			break
		}

		start = found
	}

	return grid, len(grid), len(grid[0])
}

func ParseInput(input string) map[int]*Node {
	input = strings.TrimSpace(input)

	lines := strings.Split(input, "\n")
	connections := make(map[int][]int)

	for _, v := range lines {
		split := strings.Split(v, "-")
		if len(split) != 2 {
			fmt.Printf("warning: split line did not have length 2, line=%v\n", split)
			continue
		}

		id, err := strconv.Atoi(split[0])
		if err != nil {
			fmt.Printf("failed to parse split[0]=%v, err=%v\n", split[0], err)
			continue
		}
		csvs := strings.Split(split[1], ",")
		if len(csvs) == 0 {
			fmt.Printf("split csvs had length 0! split[1]=%v, err=%v\n", split[1], err)
			continue
		}

		for _, csv := range csvs {
			cid, err := strconv.Atoi(csv)
			if err != nil {
				fmt.Printf("failed to convert csv=%v into int! err=%v\n", csv, err)
				continue
			}

			if leftList, ok := connections[id]; ok {
				connections[id] = append(leftList, cid)
			} else {
				connections[id] = []int{cid}
			}

			if rightList, ok := connections[cid]; ok {
				connections[cid] = append(rightList, id)
			} else {
				connections[cid] = []int{id}
			}
		}
	}

	// deduplicate connections
	for k, v := range connections {
		var dedupe []int
		for _, inner := range v {
			if !slices.Contains(dedupe, inner) {
				dedupe = append(dedupe, inner)
			}
		}
		connections[k] = dedupe
	}

	// fmt.Printf("computed connections: %v\n", connections)

	// build nodes

	nodes := make(map[int]*Node)
	for nid := range connections {
		nodes[nid] = &Node{
			ID: nid,
		}
	}

	// fmt.Printf("nodes pre-connections: %v\n", nodes)

	for nid, ncs := range connections {
		node := nodes[nid]
		for _, cid := range ncs {
			childValue := nodes[cid]
			node.Connections = append(node.Connections, childValue)
		}
	}

	return nodes
}

func Solve(input string) int {
	// fmt.Printf("built nodes: %v\n", nodes)

	nodes := ParseInput(input)

	grid, height, width := BuildGrid(nodes)

	// fmt.Printf("found grid: %v\n", grid)

	return grid[height/2][width/2]
}

type Coord struct {
	A int
	B int
}

func FindLocalCoordinate(grid [][]int, key int) *Coord {
	for row, rv := range grid {
		for col, cv := range rv {
			if cv == key {
				return &Coord{
					A: row,
					B: col,
				}
			}
		}
	}

	return nil
}

// TransformGrid finds the world coordinates of `search`.
//
// Rotating, flipping and uniformly scaling the grid is a linear map M (2x2),
// and placing it in the world adds a translation t:
//
//	world = M * local + t
//
// That has 6 unknowns, and three anchor lights give 6 equations. Subtracting
// one anchor (p0) removes t:
//
//	M * (local_i - local_0) = world_i - world_0      for i = 1, 2
//
// Write the two local difference vectors as columns of D and the world ones
// as columns of E. Then M*D = E, so M = E * D^-1, and
//
//	world(search) = world_0 + E * D^-1 * (local(search) - local_0)
//
// D^-1 = adj(D) / det(D), so everything stays in integers until one exact
// division at the end. The anchors must not be collinear in the grid
// (det(D) != 0).
func TransformGrid(grid [][]int, anchors map[int]Coord, search int) (Coord, error) {
	if len(anchors) != 3 {
		return Coord{}, fmt.Errorf("need exactly 3 anchors, got %d", len(anchors))
	}

	// Sort the anchor IDs so the result does not depend on map iteration order.
	ids := make([]int, 0, 3)
	for id := range anchors {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	local := make([]Coord, 3)
	for i, id := range ids {
		c := FindLocalCoordinate(grid, id)
		if c == nil {
			return Coord{}, fmt.Errorf("anchor %d not in grid", id)
		}
		local[i] = *c
	}
	q := FindLocalCoordinate(grid, search)
	if q == nil {
		return Coord{}, fmt.Errorf("light %d not in grid", search)
	}
	w0, w1, w2 := anchors[ids[0]], anchors[ids[1]], anchors[ids[2]]

	// D = [d1 d2] (local differences), E = [e1 e2] (world differences)
	d1 := Coord{local[1].A - local[0].A, local[1].B - local[0].B}
	d2 := Coord{local[2].A - local[0].A, local[2].B - local[0].B}
	e1 := Coord{w1.A - w0.A, w1.B - w0.B}
	e2 := Coord{w2.A - w0.A, w2.B - w0.B}

	det := d1.A*d2.B - d2.A*d1.B
	if det == 0 {
		return Coord{}, fmt.Errorf("anchors are collinear in the grid")
	}

	// v = adj(D) * (q - local_0) = (coefficients of q in the d1,d2 basis) * det
	r := Coord{q.A - local[0].A, q.B - local[0].B}
	v1 := d2.B*r.A - d2.A*r.B
	v2 := -d1.B*r.A + d1.A*r.B

	// world offset * det = E * v
	xa := e1.A*v1 + e2.A*v2
	xb := e1.B*v1 + e2.B*v2
	if xa%det != 0 || xb%det != 0 {
		return Coord{}, fmt.Errorf("anchors don't map %d to integer coordinates", search)
	}

	return Coord{A: w0.A + xa/det, B: w0.B + xb/det}, nil
}

func Solve2(input string, anchors map[int]Coord, search int) (Coord, error) {
	nodes := ParseInput(input)

	grid, _, _ := BuildGrid(nodes)

	return TransformGrid(grid, anchors, search)
}
