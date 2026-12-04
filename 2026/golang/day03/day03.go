package day03

import (
	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day03 struct {
	trees [][]int // column indexes of '#' in each row
}

func (d *day03) Part1() any {
	squareCount := 0

	for lineIdx, line := range d.trees {
		for _, pair := range utils.Combinations(line, 2) {
			tree1, tree2 := pair[0], pair[1]
			distBetweenTrees := utils.Abs(tree1 - tree2)

			bottomIdx := lineIdx + distBetweenTrees
			if bottomIdx < len(d.trees) && utils.Contains(d.trees[bottomIdx], tree1) && utils.Contains(d.trees[bottomIdx], tree2) {
				squareCount++
			}
		}
	}

	return squareCount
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
		trees: utils.Map(func(line string) []int {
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
