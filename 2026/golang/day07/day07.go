package day07

import (
	"fmt"
	"math"
	"strings"

	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type Point struct {
	x, y int
}

type Instruction struct {
	id    string
	kind  string
	point Point
	refs  []string
}

type day07 struct {
	instructions []Instruction
	dependencies map[string][]string
}

func parsePoint(coords string) Point {
	nums := utils.StringSliceToIntegerSlice(strings.Split(coords, ","))
	return Point{nums[0], nums[1]}
}

func (d *day07) solveAllPositions() map[string]Point {
	columnOf := make(map[string]int)
	var idOfColumn []string
	addUnknown := func(id string) {
		if _, seen := columnOf[id]; !seen {
			columnOf[id] = len(idOfColumn)
			idOfColumn = append(idOfColumn, id)
		}
	}
	for _, instruction := range d.instructions {
		addUnknown(instruction.id)
		for _, refID := range instruction.refs {
			addUnknown(refID)
		}
	}

	unknownCount := len(idOfColumn)
	rhsX, rhsY := unknownCount, unknownCount+1
	var equations [][]float64
	for _, instruction := range d.instructions {
		equation := make([]float64, unknownCount+2)
		switch instruction.kind {
		case "at":
			equation[columnOf[instruction.id]] = 1
			equation[rhsX], equation[rhsY] = float64(instruction.point.x), float64(instruction.point.y)
		case "from":
			equation[columnOf[instruction.id]] += 1
			equation[columnOf[instruction.refs[0]]] -= 1
			equation[rhsX], equation[rhsY] = float64(instruction.point.x), float64(instruction.point.y)
		case "between":
			equation[columnOf[instruction.id]] += 2
			equation[columnOf[instruction.refs[0]]] -= 1
			equation[columnOf[instruction.refs[1]]] -= 1
		}
		equations = append(equations, equation)
	}

	const epsilon = 1e-9
	pivotRowOfColumn := make(map[int]int)
	pivotRow := 0
	for column := 0; column < unknownCount && pivotRow < len(equations); column++ {
		bestRow := pivotRow
		for row := pivotRow + 1; row < len(equations); row++ {
			if math.Abs(equations[row][column]) > math.Abs(equations[bestRow][column]) {
				bestRow = row
			}
		}
		if math.Abs(equations[bestRow][column]) < epsilon {
			continue
		}
		equations[pivotRow], equations[bestRow] = equations[bestRow], equations[pivotRow]

		pivotValue := equations[pivotRow][column]
		for entry := range equations[pivotRow] {
			equations[pivotRow][entry] /= pivotValue
		}
		for row := range equations {
			factor := equations[row][column]
			if row == pivotRow || math.Abs(factor) < epsilon {
				continue
			}
			for entry := range equations[row] {
				equations[row][entry] -= factor * equations[pivotRow][entry]
			}
		}

		pivotRowOfColumn[column] = pivotRow
		pivotRow++
	}

	positions := make(map[string]Point)
	for column, row := range pivotRowOfColumn {
		dependsOnFreeUnknown := false
		for otherColumn := 0; otherColumn < unknownCount; otherColumn++ {
			if otherColumn != column && math.Abs(equations[row][otherColumn]) > epsilon {
				dependsOnFreeUnknown = true
				break
			}
		}
		if !dependsOnFreeUnknown {
			positions[idOfColumn[column]] = Point{int(math.Round(equations[row][rhsX])), int(math.Round(equations[row][rhsY]))}
		}
	}

	return positions
}

func (d *day07) Part1() any {
	shovelPosition := d.solveAllPositions()["SHOVEL"]
	return fmt.Sprintf("%d,%d", shovelPosition.x, shovelPosition.y)
}

func (d *day07) Part2() any {
	positions := d.solveAllPositions()
	visualize(d.instructions, positions, "day07/locations.gif")

	xPosition := positions["X"]
	return fmt.Sprintf("%d,%d", xPosition.x, xPosition.y)
}

func parseInstructions(data []string) *day07 {
	var instructions []Instruction
	for _, line := range utils.GetSplitData(data, " is ") {
		id, rest := line[0], line[1]

		if coords, ok := strings.CutPrefix(rest, "at "); ok {
			instructions = append(instructions, Instruction{id: id, kind: "at", point: parsePoint(coords)})
		} else if refs, ok := strings.CutPrefix(rest, "between "); ok {
			instructions = append(instructions, Instruction{id: id, kind: "between", refs: strings.Split(refs, " and ")})
		} else {
			offset, ref, _ := strings.Cut(rest, " from ")
			instructions = append(instructions, Instruction{id: id, kind: "from", point: parsePoint(offset), refs: []string{ref}})
		}
	}

	dependencies := make(map[string][]string)
	for _, instruction := range instructions {
		dependencies[instruction.id] = append(dependencies[instruction.id], instruction.refs...)
	}

	return &day07{
		instructions: instructions,
		dependencies: dependencies,
	}
}

func Solve() *day07 {
	data, err := utils.GetInputDataFromAOC(2026, 7)
	if err != nil {
		panic(err)
	}

	// data = utils.GetInputDataFromFile("day07/example.txt")

	return parseInstructions(data)
}
