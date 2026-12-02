package day02

import (
	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day02 struct {
	program   []byte
	waypoints string
}

func (d *day02) Part1() any {
	distance := 0
	idx := 0

	for _, programCode := range d.program {
		for delta := 1; delta < len(d.waypoints)+1; delta++ {
			newIdx := (idx + delta) % len(d.waypoints)
			if d.waypoints[newIdx] == programCode {
				distance += delta
				idx = newIdx
				break
			}
		}
	}

	return distance
}

func (d *day02) Part2() any {
	n := len(d.waypoints)
	totalDistance := 0
	counts := utils.CountOfAll(d.program)
	idx := 0

	remaining := 0
	for i := range n {
		remaining += counts[d.waypoints[i]]
	}

	for remaining > 0 {
		// Going back k waypoints = moving forward n-k, so the nearest
		// colour behind us (k=0 is the current one) that still has
		// instructions left is the furthest move.
		for k := 0; k < n; k++ {
			newIdx := (idx - k + n) % n
			c := d.waypoints[newIdx]
			if counts[c] == 0 {
				continue
			}

			if k == 0 {
				// Staying on our colour: use all of them, n each.
				totalDistance += n * counts[c]
				remaining -= counts[c]
				counts[c] = 0
			} else {
				totalDistance += n - k
				counts[c]--
				remaining--
				idx = newIdx
			}
			break
		}
	}

	return totalDistance
}

func Solve() *day02 {
	data, err := utils.GetInputDataFromAOC(2026, 2)
	if err != nil {
		panic(err)
	}

	waypoints := "roygbv"

	return &day02{
		program:   []byte(data[0]),
		waypoints: waypoints,
	}
}
