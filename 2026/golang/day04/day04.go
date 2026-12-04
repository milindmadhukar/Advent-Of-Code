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

func shortestRepeatingKMP(s string) string {
	n := len(s)
	if n == 0 {
		return ""
	}

	lps := make([]int, n)
	length := 0
	i := 1

	for i < n {
		if s[i] == s[length] {
			length++
			lps[i] = length
			i++
		} else if length != 0 {
			length = lps[length-1]
		} else {
			lps[i] = 0
			i++
		}
	}

	longestBorder := lps[n-1]
	blockLen := n - longestBorder

	if longestBorder > 0 {
		return s[:blockLen]
	}

	return s
}

func (d *day04) minInstructions(barcode []string) int {
	minLength := len(barcode)
	var unknownIdxs []int
	for idx, char := range barcode {
		if char == "?" {
			unknownIdxs = append(unknownIdxs, idx)
		}
	}

	filled := slices.Clone(barcode)
	for fill := range utils.GeneratePermutations(d.colours, len(unknownIdxs)) {
		for i, idx := range unknownIdxs {
			filled[idx] = fill[i]
		}
		candidate := strings.Join(filled, "")
		shortestSubstr := shortestRepeatingKMP(candidate)
		if len(shortestSubstr) < minLength {
			minLength = len(shortestSubstr)
		}
	}

	return minLength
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
	return 0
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
