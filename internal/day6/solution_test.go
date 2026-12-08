package day6_test

import (
	"testing"

	"github.com/lee3650/advent-of-code-26/internal/day6"
)

func TestGivenCase(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

	solution := day6.Solve(input)
	if solution != 6 {
		t.Errorf("expected %v, received %v\n", 6, solution)
	}
}

func TestGivenCasePart2(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

	coords := map[int]day6.Coord{
		1: {A: 11, B: 20},
		2: {A: 10, B: 22},
		3: {A: 12, B: 20},
	}

	got, err := day6.Solve2(input, coords, 7)
	if err != nil {
		t.Fatal(err)
	}
	want := day6.Coord{A: 12, B: 22}
	if got != want {
		t.Errorf("expected %v, received %v", want, got)
	}
}

func TestLargerCase(t *testing.T) {
	input := `1-2,5
2-1,6,3
3-2,7,4
4-3,8
5-1,6,9
6-2,5,7,10
7-3,8,11,6
8-4,7,12
9-5,10,13
10-6,11,14,9
11-7,10,12,15
12-11,8,16
13-9,14
14-10,13,15
15-11,14,16
16-12,15
17-4,18
18-8,17,19
19-12,18,20
20-19,16
`

	solution := day6.Solve(input)
	if solution != 6 {
		t.Errorf("expected %v, received %v\n", 6, solution)
	}
}
