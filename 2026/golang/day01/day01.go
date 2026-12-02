package day01

import (
	"slices"

	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day01 struct {
	nums []int // sorted ascending
}

// Part1: sum of the top 3 numbers.
func (d *day01) Part1() any {
	return utils.Sum(d.nums[len(d.nums)-3:])
}

// Part2: sum of the least 3 numbers.
func (d *day01) Part2() any {
	return utils.Sum(d.nums[:3])
}

func Solve() *day01 {
	data, err := utils.GetInputDataFromAOC(2026, 1)
	if err != nil {
		panic(err)
	}

	// data = utils.GetInputDataFromFile("day01/example.txt")

	nums := utils.StringSliceToIntegerSlice(data)
	slices.Sort(nums)

	return &day01{
		nums: nums,
	}
}
