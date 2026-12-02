package day02

import (
	"strings"

	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day02 struct {
	chars []string
}

func (d *day02) Part1() any {
	return 0
}

func (d *day02) Part2() any {
	return 0
}

func Solve() *day02 {
	data, err := utils.GetInputDataFromAOC(2026, 2)
	if err != nil {
		panic(err)
	}

	// data = utils.GetInputDataFromFile("day02/example.txt")

	return &day02{
		chars: strings.Split(data[0], ""),
	}
}
