package main

import (
	"fmt"
	"sort"

	"github.com/nkdem/AOC/2025/utils"
)

func part1(lines []string) int {
	counts := make(map[int]int)
	keys := make([]int, 0, len(lines))
	for _, element := range lines {
		x := utils.ParseInt(element)
		counts[x] += 1
	}
	for x := range counts {
		keys = append(keys, x)
	}
	sort.Slice(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})
	total := 1
	for _, x := range keys[0:3] {
		total *= x
	}

	return total
}

func part2(lines []string) int {
	counts := make(map[int]int)
	keys := make([]int, 0, len(lines))
	for _, element := range lines {
		x := utils.ParseInt(element)
		counts[x] += 1
	}
	for x := range counts {
		keys = append(keys, x)
	}
	sort.Slice(keys, func(i, j int) bool {
		return counts[keys[i]] < counts[keys[j]]
	})
	total := 1
	for _, x := range keys[0:3] {
		total *= x
	}

	return total
}

func main() {
	lines, err := utils.ReadLines("inputs/day1_input")
	if err != nil {
		panic(err)
	}

	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}
