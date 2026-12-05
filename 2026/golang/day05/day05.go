package day05

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day05 struct {
	buttons []string
}

// press returns the display after pushing button. With part2 on, a press
// that would show more than 4 digits does nothing.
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

func (d *day05) Calculator(buttons []string, part2 bool) int {
	currentVal := "0"
	for _, button := range buttons {
		currentVal = d.press(currentVal, button, part2)
	}

	res, _ := strconv.Atoi(currentVal)
	return res
}

func (d *day05) Part1() any {
	numMap := make(map[int]bool)
	for _, buttonPresses := range utils.Permutations(d.buttons, 3) {
		numMap[d.Calculator(buttonPresses, false)] = true
	}

	sortedKeys := slices.Sorted(maps.Keys(numMap))
	return utils.Sum(sortedKeys)
}

func (d *day05) Part2() any {
	// Every display reachable from "0" by any number of presses.
	seen := map[string]bool{"0": true}
	queue := []string{"0"}
	for len(queue) > 0 {
		currentVal := queue[0]
		queue = queue[1:]
		for _, button := range d.buttons {
			nextVal := d.press(currentVal, button, true)
			if !seen[nextVal] {
				seen[nextVal] = true
				queue = append(queue, nextVal)
			}
		}
	}

	numMap := make(map[int]bool)
	for displayVal := range seen {
		num, _ := strconv.Atoi(displayVal)
		numMap[num] = true
	}

	return utils.Sum(slices.Collect(maps.Keys(numMap)))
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
