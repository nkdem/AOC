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

type State struct {
	pos utils.Point
	dir rune // 'D' down, 'L' left, 'R' right
}

func part2(grid utils.Grid, startPos utils.Point) int {
	fmt.Println("Starting at ", startPos)

	memo := make(map[State]int)

	var countTimelines func(state State, visited map[State]bool) int
	countTimelines = func(state State, visited map[State]bool) int {
		// If outside grid, this is one complete timeline
		if state.pos.Row < 0 || state.pos.Row >= len(grid) || state.pos.Col < 0 || state.pos.Col >= len(grid[0]) {
			return 1
		}

		// Check for cycle - if we've seen this state in current path
		if visited[state] {
			return 0
		}

		if count, ok := memo[state]; ok {
			return count
		}

		visited[state] = true

		totalTimelines := 0

		switch grid[state.pos.Row][state.pos.Col] {
		case SPLITTER:
			leftState := State{pos: utils.Point{Row: state.pos.Row + 1, Col: state.pos.Col - 1}, dir: 'L'}
			rightState := State{pos: utils.Point{Row: state.pos.Row + 1, Col: state.pos.Col + 1}, dir: 'R'}

			leftVisited := make(map[State]bool)
			for k := range visited {
				leftVisited[k] = true
			}
			rightVisited := make(map[State]bool)
			for k := range visited {
				rightVisited[k] = true
			}

			totalTimelines = countTimelines(leftState, leftVisited) + countTimelines(rightState, rightVisited)

		case EMPTY:
			nextState := State{pos: utils.Point{Row: state.pos.Row + 1, Col: state.pos.Col}, dir: state.dir}
			totalTimelines = countTimelines(nextState, visited)
		}

		delete(visited, state)

		memo[state] = totalTimelines
		return totalTimelines
	}

	initialState := State{pos: utils.Point{Row: startPos.Row + 1, Col: startPos.Col}, dir: 'D'}
	return countTimelines(initialState, make(map[State]bool))
}

func main() {
	lines, err := utils.ReadLines("inputs/day7_input")
	grid := utils.ParseGrid(lines)
	if err != nil {
		panic(err)
	}

	startPos := utils.FindInGrid(grid, START)

	fmt.Println("Part 1:", part1(grid, *startPos))
	fmt.Println("Part 2:", part2(grid, *startPos))
}
