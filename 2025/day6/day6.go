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
	if len(lines) == 0 {
		return 0
	}

	maxLen := 0
	for _, line := range lines {
		if len(line) > maxLen {
			maxLen = len(line)
		}
	}

	total := 0
	currentProblem := []int{}
	var operator rune

	for col := maxLen - 1; col >= 0; col-- {
		allSpaces := true
		digitStr := ""

		for row := 0; row < len(lines)-1; row++ {
			if col < len(lines[row]) {
				ch := rune(lines[row][col])
				if ch != ' ' {
					allSpaces = false
					digitStr += string(ch)
				}
			}
		}

		if col < len(lines[len(lines)-1]) {
			opChar := rune(lines[len(lines)-1][col])
			if opChar == MULTIPLY || opChar == ADD {
				operator = opChar
				allSpaces = false
			}
		}

		if !allSpaces && digitStr != "" {
			num, _ := strconv.Atoi(digitStr)
			currentProblem = append(currentProblem, num)
		}

		if allSpaces && len(currentProblem) > 0 {
			var subTotal int
			if operator == MULTIPLY {
				subTotal = 1
				for _, x := range currentProblem {
					subTotal *= x
				}
			} else {
				subTotal = 0
				for _, x := range currentProblem {
					subTotal += x
				}
			}
			total += subTotal
			currentProblem = []int{}
		}
	}

	if len(currentProblem) > 0 {
		var subTotal int
		if operator == MULTIPLY {
			subTotal = 1
			for _, x := range currentProblem {
				subTotal *= x
			}
		} else {
			subTotal = 0
			for _, x := range currentProblem {
				subTotal += x
			}
		}
		total += subTotal
	}

	return total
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
