package main

import (
	"fmt"

	"github.com/lee3650/advent-of-code-26/internal/common"
	"github.com/lee3650/advent-of-code-26/internal/day6"
)

func main() {
	input := common.ReadInputFile()
	result := day6.Solve(input)
	fmt.Printf("answer: %v\n", result)

	coords := map[int]day6.Coord{
		1: {
			A: 47,
			B: 30,
		},
		2: {
			A: 29,
			B: 59,
		},
		3: {
			A: 56,
			B: 35,
		},
	}

	pos, err := day6.Solve2(input, coords, 2026)
	if err != nil {
		fmt.Printf("part 2 error: %v\n", err)
		return
	}
	fmt.Printf("part 2: %v,%v\n", pos.A, pos.B)
}
