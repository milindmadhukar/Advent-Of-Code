package day01

import (
	"cmp"
	"slices"

	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day01 struct {
	ids []int // unique IDs, most frequent first
}

// Part1: product of the 3 most common IDs.
func (d *day01) Part1() any {
	return utils.Product(d.ids[:3])
}

// Part2: product of the 3 least common IDs.
func (d *day01) Part2() any {
	return utils.Product(d.ids[len(d.ids)-3:])
}

func Solve() *day01 {
	data, err := utils.GetInputDataFromAOC(2026, 1)
	if err != nil {
		panic(err)
	}

	// data = utils.GetInputDataFromFile("day01/example.txt")

	freq := utils.CountOfAll(utils.StringSliceToIntegerSlice(data))

	ids := make([]int, 0, len(freq))
	for id := range freq {
		ids = append(ids, id)
	}
	// Most frequent first; ties broken by ID so the order is deterministic.
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Or(cmp.Compare(freq[b], freq[a]), cmp.Compare(a, b))
	})

	return &day01{
		ids: ids,
	}
}
