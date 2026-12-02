package day01

import (
	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day01 struct {
	data      []string
}

func (d *day01) Part1() any {
	return 0
}

func (d *day01) Part2() any {
	return 0
}

func Solve() *day01 {
	data, err := utils.GetInputDataFromAOC(2026, 1)
	if err != nil {
		panic(err)
	}

	// data = utils.GetInputDataFromFile("day01/example.txt")

	return &day01{
		data:      data,
	}
}

