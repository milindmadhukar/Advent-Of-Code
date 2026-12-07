package day07

import (
	"image"
	"image/color"
	"image/gif"
	"math"
	"os"
	"sync"
)

const (
	backgroundColour = iota
	relationColour
	solvedColour
	newestColour
	anchorColour
	shovelColour
	xColour
)

var palette = []color.Color{
	color.RGBA{0x0b, 0x0e, 0x1a, 0xff},
	color.RGBA{0x2a, 0x33, 0x52, 0xff},
	color.RGBA{0x3d, 0xd6, 0x8c, 0xff},
	color.RGBA{0xff, 0xd1, 0x4d, 0xff},
	color.RGBA{0xf5, 0xf5, 0xf5, 0xff},
	color.RGBA{0xff, 0x4d, 0x5e, 0xff},
	color.RGBA{0x4d, 0xc3, 0xff, 0xff},
}

type canvasMapper struct {
	minX, minY int
	scaleDown  float64
	margin     int
}

func (mapper canvasMapper) toPixel(position Point) image.Point {
	return image.Point{
		X: mapper.margin + int(float64(position.x-mapper.minX)/mapper.scaleDown),
		Y: mapper.margin + int(float64(position.y-mapper.minY)/mapper.scaleDown),
	}
}

func drawLine(canvas *image.Paletted, start, end image.Point, colourIndex uint8) {
	deltaX, deltaY := abs(end.X-start.X), -abs(end.Y-start.Y)
	stepX, stepY := sign(end.X-start.X), sign(end.Y-start.Y)
	errorTerm := deltaX + deltaY

	for current := start; ; {
		if canvas.ColorIndexAt(current.X, current.Y) == backgroundColour {
			canvas.SetColorIndex(current.X, current.Y, colourIndex)
		}
		if current == end {
			return
		}
		doubledError := 2 * errorTerm
		if doubledError >= deltaY {
			errorTerm += deltaY
			current.X += stepX
		}
		if doubledError <= deltaX {
			errorTerm += deltaX
			current.Y += stepY
		}
	}
}

func drawSquare(canvas *image.Paletted, centre image.Point, radius int, colourIndex uint8) {
	for offsetY := -radius; offsetY <= radius; offsetY++ {
		for offsetX := -radius; offsetX <= radius; offsetX++ {
			canvas.SetColorIndex(centre.X+offsetX, centre.Y+offsetY, colourIndex)
		}
	}
}

func abs(value int) int {
	return max(value, -value)
}

func sign(value int) int {
	switch {
	case value > 0:
		return 1
	case value < 0:
		return -1
	}
	return 0
}

func revealLayers(instructions []Instruction, positions map[string]Point) [][]string {
	neighbours := make(map[string][]string)
	for _, instruction := range instructions {
		for _, refID := range instruction.refs {
			neighbours[instruction.id] = append(neighbours[instruction.id], refID)
			neighbours[refID] = append(neighbours[refID], instruction.id)
		}
	}

	revealed := make(map[string]bool)
	var currentLayer []string
	for _, instruction := range instructions {
		if instruction.kind == "at" && !revealed[instruction.id] {
			revealed[instruction.id] = true
			currentLayer = append(currentLayer, instruction.id)
		}
	}

	var layers [][]string
	for len(currentLayer) > 0 {
		layers = append(layers, currentLayer)
		var nextLayer []string
		for _, id := range currentLayer {
			for _, neighbourID := range neighbours[id] {
				if _, solved := positions[neighbourID]; solved && !revealed[neighbourID] {
					revealed[neighbourID] = true
					nextLayer = append(nextLayer, neighbourID)
				}
			}
		}
		currentLayer = nextLayer
	}

	return layers
}

func renderFrame(instructions []Instruction, positions map[string]Point, layers [][]string, shownLayerCount int, highlightTargets bool, mapper canvasMapper, bounds image.Rectangle) *image.Paletted {
	canvas := image.NewPaletted(bounds, palette)

	layerOf := make(map[string]int)
	for layerIdx, layer := range layers[:shownLayerCount] {
		for _, id := range layer {
			layerOf[id] = layerIdx
		}
	}
	isShown := func(id string) bool {
		_, shown := layerOf[id]
		return shown
	}

	for _, instruction := range instructions {
		if !isShown(instruction.id) {
			continue
		}
		for _, refID := range instruction.refs {
			if isShown(refID) {
				drawLine(canvas, mapper.toPixel(positions[refID]), mapper.toPixel(positions[instruction.id]), relationColour)
			}
		}
	}

	for id, layerIdx := range layerOf {
		pointColour := uint8(solvedColour)
		switch {
		case layerIdx == 0:
			pointColour = anchorColour
		case layerIdx == shownLayerCount-1 && !highlightTargets:
			pointColour = newestColour
		}
		drawSquare(canvas, mapper.toPixel(positions[id]), 2, pointColour)
	}

	if highlightTargets {
		for targetID, targetColour := range map[string]uint8{"SHOVEL": shovelColour, "X": xColour} {
			if targetPosition, solved := positions[targetID]; solved {
				drawSquare(canvas, mapper.toPixel(targetPosition), 7, targetColour)
			}
		}
	}

	return canvas
}

func visualize(instructions []Instruction, positions map[string]Point, outputPath string) {
	minX, minY := math.MaxInt, math.MaxInt
	maxX, maxY := math.MinInt, math.MinInt
	for _, position := range positions {
		minX, maxX = min(minX, position.x), max(maxX, position.x)
		minY, maxY = min(minY, position.y), max(maxY, position.y)
	}

	targetSize := 900.0
	mapper := canvasMapper{
		minX:      minX,
		minY:      minY,
		scaleDown: max(float64(max(maxX-minX, maxY-minY))/targetSize, 1e-9),
		margin:    20,
	}
	bottomRight := mapper.toPixel(Point{maxX, maxY})
	bounds := image.Rect(0, 0, bottomRight.X+mapper.margin+1, bottomRight.Y+mapper.margin+1)

	layers := revealLayers(instructions, positions)
	frameCount := len(layers) + 1
	frames := make([]*image.Paletted, frameCount)
	delays := make([]int, frameCount)

	var wg sync.WaitGroup
	for frameIdx := range frameCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			shownLayerCount := min(frameIdx+1, len(layers))
			highlightTargets := frameIdx == frameCount-1
			frames[frameIdx] = renderFrame(instructions, positions, layers, shownLayerCount, highlightTargets, mapper, bounds)
			delays[frameIdx] = 40
			if highlightTargets {
				delays[frameIdx] = 400
			}
		}()
	}
	wg.Wait()

	outputFile, err := os.Create(outputPath)
	if err != nil {
		panic(err)
	}
	defer outputFile.Close()

	if err := gif.EncodeAll(outputFile, &gif.GIF{Image: frames, Delay: delays}); err != nil {
		panic(err)
	}
}
