package main

import (
	"fmt"
	"math"
	"sort"

	"github.com/nkdem/AOC/2025/utils"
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

func part2(lines []string) int {
	return 0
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
	fmt.Println("Part 2:", part2(lines))
}
