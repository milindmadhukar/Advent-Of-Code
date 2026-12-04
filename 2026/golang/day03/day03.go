package day03

import (
	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day03 struct {
	trees [][]int // column indexes of '#' in each row
}

type Point struct {
	x, y int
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
	var treePoints []Point
	treeSet := make(map[Point]bool)
	for lineIdx, line := range d.trees {
		for _, col := range line {
			tree := Point{col, lineIdx}
			treePoints = append(treePoints, tree)
			treeSet[tree] = true
		}
	}

	squareCount := 0

	// Each pair of trees is one side of a square; the other two corners sit
	// one perpendicular step away, on either side of that side.
	for pair := range utils.GenerateCombinations(treePoints, 2) {
		tree1, tree2 := pair[0], pair[1]
		perpX, perpY := -(tree2.y - tree1.y), tree2.x-tree1.x

		for _, sign := range []int{1, -1} {
			corner3 := Point{tree1.x + sign*perpX, tree1.y + sign*perpY}
			corner4 := Point{tree2.x + sign*perpX, tree2.y + sign*perpY}
			if treeSet[corner3] && treeSet[corner4] {
				squareCount++
			}
		}
	}

	// Every square has 4 sides, so it was found 4 times.
	return squareCount / 4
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
