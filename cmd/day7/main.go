package main

import (
	"fmt"

	"github.com/lee3650/advent-of-code-26/internal/common"
	"github.com/lee3650/advent-of-code-26/internal/day7"
)

func main() {
	input := common.ReadInputFile()
	result := day7.Solve(input, "SHOVEL")
	fmt.Printf("answer: %v\n", result)

	result = day7.Solve(input, "GRBTK")
	fmt.Printf("answer part 2: %v\n", result)
}
