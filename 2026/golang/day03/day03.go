package day03

import (
	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day03 struct {
	hashes [][]int // column indexes of '#' in each row
}

func (d *day03) Part1() any {
	for _, line := range d.hashes {
		utils.Combinations(line, 2)
	}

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

	return &day03{
		hashes: utils.Map(func(line string) []int {
			var cols []int
			for col, char := range line {
				if char == '#' {
					cols = append(cols, col)
				}
			}
			return cols
		}, data),
	}
}
