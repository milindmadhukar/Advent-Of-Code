package day09

import (
	"fmt"

	"slices"

	"github.com/milindmadhukar/Advent-Of-Code/2025/golang/utils"
)

type day09 struct {
	data     []string
	redTiles []Point
}

type Point struct {
	x int
	y int
}

func (d *day09) Part1() any {
	largestArea := 0
	for pointPair := range utils.GenerateCombinations(d.redTiles, 2) {
		pointA := pointPair[0]
		pointB := pointPair[1]
		area := (utils.Abs(pointA.x-pointB.x) + 1) * (utils.Abs(pointA.y-pointB.y) + 1)
		if area > largestArea {
			largestArea = area
		}
	}
	return largestArea
}

func PrintGrid(redTiles, greenTiles []Point, width, height int) {
	grid := make([][]rune, height)
	for i := range grid {
		grid[i] = make([]rune, width)
		for j := range grid[i] {
			grid[i][j] = '.'
		}
	}

	for _, point := range redTiles {
		grid[point.y][point.x] = '#'
	}

	for _, point := range greenTiles {
		grid[point.y][point.x] = 'X'
	}

	for _, row := range grid {
		fmt.Println(string(row))
	}
}

func isPointInPolygon(point Point, vertices []Point) bool {
	intersections := 0
	n := len(vertices)
	for i := range n-1 {
		v1 := vertices[i]
		v2 := vertices[i+1]
		if (v1.y > point.y) != (v2.y > point.y) {
			xIntersect := v1.x + (point.y-v1.y)*(v2.x-v1.x)/(v2.y-v1.y)
			if point.x < xIntersect {
				intersections++
			}
		}
	}
	return intersections%2 == 1
}

func (d *day09) Part2() any {
	d.redTiles = append(d.redTiles, d.redTiles[0])
	greenTiles := []Point{}
	
	for i := range len(d.redTiles) - 1 {
		start := d.redTiles[i]
		end := d.redTiles[i+1]
		if start.x == end.x {
			minY := utils.Min(start.y, end.y)
			maxY := utils.Max(start.y, end.y)
			for y := minY + 1; y <= maxY-1; y++ {
				greenTiles = append(greenTiles, Point{x: start.x, y: y})
			}
		} else if start.y == end.y {
			minX := utils.Min(start.x, end.x)
			maxX := utils.Max(start.x, end.x)
			for x := minX + 1; x <= maxX-1; x++ {
				greenTiles = append(greenTiles, Point{x: x, y: start.y})
			}
		}
	}
	
	d.redTiles = slices.Delete(d.redTiles, len(d.redTiles)-1, len(d.redTiles))
	validPoints := append(d.redTiles, greenTiles...)
	
	boundaryMap := make(map[Point]bool)
	for _, p := range validPoints {
		boundaryMap[p] = true
	}
	
	polygonVertices := append(d.redTiles, d.redTiles[0])
	
	//PrintGrid(d.redTiles, greenTiles, 14, 9)
	
	largestArea := 0
	
	for pointPair := range utils.GenerateCombinations(d.redTiles, 2) {
		pointA := pointPair[0]
		pointB := pointPair[1]
		minX := utils.Min(pointA.x, pointB.x)
		maxX := utils.Max(pointA.x, pointB.x)
		minY := utils.Min(pointA.y, pointB.y)
		maxY := utils.Max(pointA.y, pointB.y)
		
		valid := true
		for y := minY; y <= maxY && valid; y++ {
			for x := minX; x <= maxX; x++ {
				p := Point{x: x, y: y}
				if !boundaryMap[p] && !isPointInPolygon(p, polygonVertices) {
					valid = false
					break
				}
			}
		}
		
		if valid {
			area := (maxX - minX + 1) * (maxY - minY + 1)
			if area > largestArea {
				largestArea = area
			}
		}
	}
	
	return largestArea
}

func Solve() *day09 {
	data, err := utils.GetInputDataFromAOC(2025, 9)
	if err != nil {
		panic(err)
	}

	// data = utils.GetInputDataFromFile("day09/example.txt")

	parsedData := utils.Map(func(s []string) Point {
		data := utils.StringSliceToIntegerSlice(s)
		return Point{x: data[0], y: data[1]}
	}, utils.GetSplitData(data, ","))

	return &day09{
		data:     data,
		redTiles: parsedData,
	}
}
