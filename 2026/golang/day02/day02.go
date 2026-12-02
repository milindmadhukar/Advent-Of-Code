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
	numWaypoints := len(d.waypoints)
	totalDistance := 0
	counts := utils.CountOfAll(d.program)
	idx := 0

	for remainingCodes := len(d.program); remainingCodes > 0; {
		for stepsBack := 0; stepsBack < numWaypoints; stepsBack++ {
			newIdx := (idx - stepsBack + numWaypoints) % numWaypoints
			programCode := d.waypoints[newIdx]
			if counts[programCode] == 0 {
				continue
			}

			if stepsBack == 0 {
				// Staying on our colour: use all of them, numWaypoints each.
				totalDistance += numWaypoints * counts[programCode]
				remainingCodes -= counts[programCode]
				counts[programCode] = 0
			} else {
				totalDistance += numWaypoints - stepsBack
				counts[programCode]--
				remainingCodes--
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
