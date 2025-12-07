package main

import (
	"fmt"

	"github.com/nkdem/AOC/2025/utils"
)

const (
	START    = 'S'
	SPLITTER = '^'
	EMPTY    = '.'
)

func part1(grid utils.Grid, startPos utils.Point) int {
	fmt.Println("Starting at ", startPos)
	beams := []utils.Point{}
	visited := make(map[utils.Point]bool)
	beams = append(beams, utils.Point{Row: startPos.Row + 1, Col: startPos.Col})
	splitted := 0
	// pop
	for {
		if len(beams) == 0 {
			break
		}
		beam := beams[len(beams)-1]
		// fmt.Println("Popping beam:", beam)
		beams = beams[:len(beams)-1]

		// if outside grid
		if beam.Row < 0 || beam.Row >= len(grid) || beam.Col < 0 || beam.Col >= len(grid[0]) {
			continue
		}

		if _, ok := visited[beam]; ok {
			continue
		}
		visited[beam] = true
		switch grid[beam.Row][beam.Col] {
		case SPLITTER:
			beams = append(beams, utils.Point{Row: beam.Row, Col: beam.Col - 1})
			beams = append(beams, utils.Point{Row: beam.Row, Col: beam.Col + 1})
			splitted++
		case EMPTY:
			beams = append(beams, utils.Point{Row: beam.Row + 1, Col: beam.Col})
		}
	}
	return splitted
}

func part2(lines []string) int {
	return 0
}

func main() {
	lines, err := utils.ReadLines("inputs/day7_input")
	grid := utils.ParseGrid(lines)
	if err != nil {
		panic(err)
	}

	startPos := utils.FindInGrid(grid, START)

	fmt.Println("Part 1:", part1(grid, *startPos))
	fmt.Println("Part 2:", part2(lines))
}
