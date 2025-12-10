package main

import (
	"fmt"
	"math"
	"sort"

	"github.com/nkdem/AOC/2025/utils"
)

const (
	RED   = '#'
	GREEN = 'X'
)

type Pair struct {
	i    int
	j    int
	Area float64
}

func area(j1, j2 utils.Point) float64 {
	width := math.Abs(float64(j2.Col-j1.Col)) + 1
	height := math.Abs(float64(j2.Row-j1.Row)) + 1
	return width * height
}

func part1(pairs []Pair, redTiles []utils.Point) int {
	highest := pairs[0].Area
	return int(highest)
}

func isInsidePolygon(p utils.Point, polygon []utils.Point) bool {
	n := len(polygon)
	inside := false

	j := n - 1
	for i := 0; i < n; i++ {
		pi := polygon[i]
		pj := polygon[j]

		if ((pi.Row > p.Row) != (pj.Row > p.Row)) &&
			(p.Col < (pj.Col-pi.Col)*(p.Row-pi.Row)/(pj.Row-pi.Row)+pi.Col) {
			inside = !inside
		}
		j = i
	}

	return inside
}

func isOnEdge(p utils.Point, redTiles []utils.Point) bool {
	for i := 0; i < len(redTiles); i++ {
		start := redTiles[i]
		end := redTiles[(i+1)%len(redTiles)]

		if start.Row == end.Row && start.Row == p.Row {
			minCol := min(start.Col, end.Col)
			maxCol := max(start.Col, end.Col)
			if p.Col >= minCol && p.Col <= maxCol {
				return true
			}
		} else if start.Col == end.Col && start.Col == p.Col {
			minRow := min(start.Row, end.Row)
			maxRow := max(start.Row, end.Row)
			if p.Row >= minRow && p.Row <= maxRow {
				return true
			}
		}
	}
	return false
}

func isPointValid(p utils.Point, redTiles []utils.Point) bool {
	return isOnEdge(p, redTiles) || isInsidePolygon(p, redTiles)
}

func isValidRectangle(redTiles []utils.Point, p1, p2 utils.Point) bool {
	minRow := min(p1.Row, p2.Row)
	maxRow := max(p1.Row, p2.Row)
	minCol := min(p1.Col, p2.Col)
	maxCol := max(p1.Col, p2.Col)

	width := maxCol - minCol + 1
	height := maxRow - minRow + 1

	// For very large rectangles, sample edge points instead of checking all
	sampleRate := 1
	if width > 1000 || height > 1000 {
		sampleRate = max(width/100, height/100)
		if sampleRate < 10 {
			sampleRate = 10
		}
	}

	// Check top and bottom edges (sampled)
	for c := minCol; c <= maxCol; c += sampleRate {
		if !isPointValid(utils.Point{Row: minRow, Col: c}, redTiles) {
			return false
		}
		if !isPointValid(utils.Point{Row: maxRow, Col: c}, redTiles) {
			return false
		}
	}
	// Always check last column
	if maxCol%sampleRate != 0 {
		if !isPointValid(utils.Point{Row: minRow, Col: maxCol}, redTiles) {
			return false
		}
		if !isPointValid(utils.Point{Row: maxRow, Col: maxCol}, redTiles) {
			return false
		}
	}

	// Check left and right edges (sampled, excluding corners)
	for r := minRow + sampleRate; r < maxRow; r += sampleRate {
		if !isPointValid(utils.Point{Row: r, Col: minCol}, redTiles) {
			return false
		}
		if !isPointValid(utils.Point{Row: r, Col: maxCol}, redTiles) {
			return false
		}
	}

	return true
}

func part2(redTiles []utils.Point, pairs []Pair) int {
	maxArea := 0
	checked := 0

	for _, pair := range pairs {
		checked++
		if checked%1000 == 0 {
			fmt.Printf("Checked %d/%d pairs, current max: %d\n", checked, len(pairs), maxArea)
		}

		if int(pair.Area) <= maxArea {
			fmt.Printf("Early termination at pair %d, remaining area too small\n", checked)
			break
		}

		if isValidRectangle(redTiles, redTiles[pair.i], redTiles[pair.j]) {
			a := int(pair.Area)
			if a > maxArea {
				maxArea = a
				fmt.Printf("Found new max area: %d (pair %d,%d)\n", maxArea, pair.i, pair.j)
			}
		}
	}

	return maxArea
}

func main() {
	lines, err := utils.ReadLines("inputs/day9_input")
	redTiles := []utils.Point{}
	for _, line := range lines {
		redTile := utils.Point{}
		fmt.Sscanf(line, "%d,%d", &redTile.Col, &redTile.Row)
		redTiles = append(redTiles, redTile)
	}
	pairs := make([]Pair, 0)
	for i := 0; i < len(redTiles); i++ {
		for j := i + 1; j < len(redTiles); j++ {
			pairs = append(pairs, Pair{i, j, area(redTiles[i], redTiles[j])})
		}
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Area > pairs[j].Area
	})

	if err != nil {
		panic(err)
	}

	fmt.Println("Part 1:", part1(pairs, redTiles))
	fmt.Println("Part 2:", part2(redTiles, pairs))
}
