package day05

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day05 struct {
	buttons []string
}

func (d *day05) press(currentVal string, button string, part2 bool) string {
	prevVal := currentVal

	if len(button) == 1 {
		if currentVal == "0" {
			currentVal = button
		} else {
			currentVal += button
		}
	} else if strings.HasPrefix(button, "*") {
		currentValInt, _ := strconv.Atoi(currentVal)
		buttonInt, _ := strconv.Atoi(button[1:])
		currentValInt *= buttonInt
		currentVal = strconv.Itoa(currentValInt)
	} else if strings.HasPrefix(button, "/") {
		currentValInt, _ := strconv.Atoi(currentVal)
		buttonInt, _ := strconv.Atoi(button[1:])
		currentValInt /= buttonInt
		currentVal = strconv.Itoa(currentValInt)
	} else if strings.Contains(button, "->") {
		operators := strings.Split(button, "->")
		currentVal = strings.ReplaceAll(currentVal, operators[0], operators[1])
	} else if button == "oct" {
		currentValInt, _ := strconv.ParseInt(currentVal, 10, 64)
		currentVal = strconv.FormatInt(currentValInt, 8)
	} else if button == "bksp" {
		if len(currentVal) == 1 {
			currentVal = "0"
		} else {
			currentVal = currentVal[:len(currentVal)-1]
		}
	}

	if part2 && len(currentVal) > 4 {
		return prevVal
	}
	return currentVal
}

func (d *day05) reachable(maxPresses int, part2 bool) map[string]bool {
	displays := map[string]bool{"0": true}
	newDisplays := displays

	for presses := 0; presses < maxPresses && len(newDisplays) > 0; presses++ {
		nextDisplays := make(map[string]bool)
		for currentVal := range newDisplays {
			for _, button := range d.buttons {
				nextVal := d.press(currentVal, button, part2)
				if !part2 || !displays[nextVal] {
					nextDisplays[nextVal] = true
				}
			}
		}

		if part2 {
			maps.Copy(displays, nextDisplays)
		} else {
			displays = nextDisplays
		}
		newDisplays = nextDisplays
	}

	return displays
}

func sumDistinct(displays map[string]bool) int {
	numMap := make(map[int]bool)
	for displayVal := range displays {
		num, _ := strconv.Atoi(displayVal)
		numMap[num] = true
	}

	return utils.Sum(slices.Collect(maps.Keys(numMap)))
}

func (d *day05) Part1() any {
	return sumDistinct(d.reachable(3, false))
}

func (d *day05) Part2() any {
	return sumDistinct(d.reachable(math.MaxInt, true))
}

func Solve() *day05 {
	data, err := utils.GetInputDataFromAOC(2026, 5)
	if err != nil {
		panic(err)
	}

	// data = utils.GetInputDataFromFile("day05/example.txt")

	return &day05{
		buttons: utils.Map(func(button string) string { return strings.Trim(button, "[]") }, strings.Fields(data[0])),
	}
}
