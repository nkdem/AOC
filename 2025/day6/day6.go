package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nkdem/AOC/2025/utils"
)

const (
	MULTIPLY = '*'
	ADD      = '+'
)

func part1(problems [][]int, operations string) int {
	total := 0
	for i, values := range problems {
		var subTotal int
		var multiply bool
		if operations[i] == MULTIPLY {
			multiply = true
			subTotal = 1
		} else {
			multiply = false
			subTotal = 0
		}

		// fmt.Printf("I have to %b %d\n", multiply, values)

		for _, x := range values {
			if multiply {
				subTotal *= x
			} else {
				subTotal += x
			}
		}

		total += subTotal
	}
	return total
}

func part2(lines []string) int {
	return 0
}

func main() {
	lines, err := utils.ReadLines("inputs/day6_input")
	operations := lines[len(lines)-1]
	operations = strings.Join(strings.Fields(operations), "")

	problems := make([][]int, len(operations))

	fmt.Printf("There are %d problems to calculate\n", len(problems))
	for _, line := range lines[:len(lines)-1] {
		numbers := strings.Join(strings.Fields(line), " ")
		values := strings.Split(numbers, " ")
		for j, x := range values {
			x, _ := strconv.Atoi(x)
			problems[j] = append(problems[j], x)
		}

	}
	if err != nil {
		panic(err)
	}

	fmt.Println("Part 1:", part1(problems, operations))
	fmt.Println("Part 2:", part2(lines))
}
