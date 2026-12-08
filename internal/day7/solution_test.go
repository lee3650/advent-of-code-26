package day7_test

import (
	"testing"

	"github.com/lee3650/advent-of-code-26/internal/day7"
)

func TestGivenCase(t *testing.T) {
	input := `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`

	solution := day7.Solve(input, "SHOVEL")
	if solution.X != 10185 || solution.Y != 13797 {
		t.Errorf("expected %v, received %v\n", day7.Coord{
			X: 10185,
			Y: 13797,
		}, solution)
	}
}

func TestCase2(t *testing.T) {
	input := `A is at 0,0
E is between X and D
B is between D and C
C is +1,+1 from A
B is between E and C
B is +2,+2 from C
D is between B and C
`
	/*
		   Answer:
		   C = 1,1
		   B = 3,3
		   D = 2,2
			 E = 2,2
			 X = 0,0
	*/

	solution := day7.Solve(input, "X")
	if solution.X != 1 || solution.Y != 1 {
		t.Errorf("expected %v, received %v\n", day7.Coord{
			X: 10185,
			Y: 13797,
		}, solution)
	}
}
