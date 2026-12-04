package day04

import (
	"slices"
	"strings"
	"sync"

	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day04 struct {
	data     []string
	barcodes [][]string
	colours  []string
}

// fits reports whether an instruction list of instructionLen colours can
// print barcode: every position printed by the same instruction (idx, idx+len,
// idx+2*len, ...) must not disagree on a known colour.
func fits(colours []byte, instructionLen int) bool {
	for slot := range instructionLen {
		var slotColour byte
		for idx := slot; idx < len(colours); idx += instructionLen {
			char := colours[idx]
			if char == '?' {
				continue
			}

			if slotColour == 0 {
				slotColour = char
			} else if slotColour != char {
				return false
			}
		}
	}

	return true
}

func (d *day04) minInstructions(barcode []string) int {
	colours := []byte(strings.Join(barcode, ""))

	for instructionLen := 1; instructionLen < len(colours); instructionLen++ {
		if fits(colours, instructionLen) {
			return instructionLen
		}
	}

	return len(colours)
}

func (d *day04) Part1() any {
	instructionCounts := make([]int, len(d.barcodes))

	var wg sync.WaitGroup
	for barcodeIdx, barcode := range d.barcodes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			instructionCounts[barcodeIdx] = d.minInstructions(barcode)
		}()
	}
	wg.Wait()

	return utils.Sum(instructionCounts)
}

func (d *day04) Part2() any {
	return d.minInstructions(slices.Concat(d.barcodes...))
}

func Solve() *day04 {
	data, err := utils.GetInputDataFromAOC(2026, 4)
	if err != nil {
		panic(err)
	}

	// data = utils.GetInputDataFromFile("day04/example.txt")

	barcodes := utils.GetSplitData(data, "")

	return &day04{
		data:     data,
		barcodes: barcodes,
		colours:  []string{"r", "o", "y", "g", "b", "v"},
	}
}
