package day06

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/milindmadhukar/Advent-Of-Code/2026/golang/utils"
)

type day06 struct {
	graph map[int][]int
}

type Point struct {
	x, y int
}

var orientations = []func(Point) Point{
	func(p Point) Point { return Point{p.x, p.y} },
	func(p Point) Point { return Point{-p.y, p.x} },
	func(p Point) Point { return Point{-p.x, -p.y} },
	func(p Point) Point { return Point{p.y, -p.x} },
	func(p Point) Point { return Point{-p.x, p.y} },
	func(p Point) Point { return Point{p.y, p.x} },
	func(p Point) Point { return Point{p.x, -p.y} },
	func(p Point) Point { return Point{-p.y, -p.x} },
}

func (d *day06) buildGrid() [][]int {
	edgeCounts := utils.CountOfAll(utils.Map(func(neighbours []int) int { return len(neighbours) }, slices.Collect(maps.Values(d.graph))))

	innerSum := edgeCounts[3] / 2
	innerProduct := edgeCounts[4]
	root := int(math.Sqrt(float64(innerSum*innerSum - 4*innerProduct)))
	width := (innerSum+root)/2 + 2
	height := (innerSum-root)/2 + 2
	grid := make([][]int, height)
	for y := range grid {
		grid[y] = make([]int, width)
	}

	expectedEdges := func(x, y int) int {
		edges := 4
		if x == 0 || x == width-1 {
			edges--
		}
		if y == 0 || y == height-1 {
			edges--
		}
		return edges
	}

	corners := utils.Filter(func(piece int) bool { return len(d.graph[piece]) == 2 }, slices.Collect(maps.Keys(d.graph)))
	used := make(map[int]bool)

	var place func(cellIdx int) bool
	place = func(cellIdx int) bool {
		if cellIdx == width*height {
			return true
		}

		x, y := cellIdx%width, cellIdx/width
		candidates := corners
		if x > 0 {
			candidates = d.graph[grid[y][x-1]]
		} else if y > 0 {
			candidates = d.graph[grid[y-1][x]]
		}

		for _, piece := range candidates {
			if used[piece] || len(d.graph[piece]) != expectedEdges(x, y) {
				continue
			}
			if y > 0 && !utils.Contains(d.graph[piece], grid[y-1][x]) {
				continue
			}

			grid[y][x] = piece
			used[piece] = true
			if place(cellIdx + 1) {
				return true
			}
			used[piece] = false
		}

		return false
	}

	place(0)

	return grid
}

func (d *day06) locate(anchors map[int]Point, light int) Point {
	positions := make(map[int]Point)
	for y, row := range d.buildGrid() {
		for x, piece := range row {
			positions[piece] = Point{x, y}
		}
	}

	for _, orient := range orientations {
		var offset Point
		offsetSet := false
		fits := true

		for anchor, target := range anchors {
			pos := orient(positions[anchor])
			if !offsetSet {
				offset = Point{target.x - pos.x, target.y - pos.y}
				offsetSet = true
			} else if (Point{pos.x + offset.x, pos.y + offset.y}) != target {
				fits = false
				break
			}
		}

		if fits {
			pos := orient(positions[light])
			return Point{pos.x + offset.x, pos.y + offset.y}
		}
	}

	panic("no orientation fits")
}

func (d *day06) Part1() any {
	grid := d.buildGrid()
	return grid[len(grid)/2][len(grid[0])/2]
}

func (d *day06) Part2() any {
	light := d.locate(map[int]Point{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}, 2026)
	return fmt.Sprintf("%d,%d", light.x, light.y)
}

func Solve() *day06 {
	data, err := utils.GetInputDataFromAOC(2026, 6)
	if err != nil {
		panic(err)
	}

	// data = utils.GetInputDataFromFile("day06/example.txt")

	graph := make(map[int][]int)
	for _, line := range utils.GetSplitData(data, "-") {
		from, _ := strconv.Atoi(line[0])
		for _, to := range utils.StringSliceToIntegerSlice(strings.Split(line[1], ",")) {
			if !utils.Contains(graph[from], to) {
				graph[from] = append(graph[from], to)
				graph[to] = append(graph[to], from)
			}
		}
	}

	return &day06{
		graph: graph,
	}
}
