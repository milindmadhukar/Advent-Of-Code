package day03

import (
	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day03 struct {
	grid [][]byte
}

func (d *day03) Part1() any {
	return 0
}

func (d *day03) Part2() any {
	return 0
}

func Solve() *day03 {
	data, err := utils.GetInputDataFromAOC(2026, 3)
	if err != nil {
		panic(err)
	}

	// data = utils.GetInputDataFromFile("day03/example.txt")

	grid := make([][]byte, len(data))
	for row, line := range data {
		grid[row] = []byte(line)
	}

	return &day03{
		grid: grid,
	}
}
