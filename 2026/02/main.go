package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const field = "roygbv"

func main() {
	data, err := os.ReadFile("02/input.txt")
	if err != nil {
		log.Fatalf("reading input: %v", err)
	}
	instructions := strings.TrimSpace(string(data))

	part1, visitCounts, err := solve1(instructions)
	if err != nil {
		log.Fatalf("solving part 1: %v", err)
	}
	part2 := solve2(visitCounts)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}

func solve1(instructions string) (int, []int, error) {
	visitCounts := make([]int, len(field))
	currentPos := 0
	totalSteps := 0

	for _, color := range instructions {
		nextPos := strings.IndexRune(field, color)
		if nextPos < 0 {
			return 0, nil, fmt.Errorf("unknown color %q", color)
		}

		totalSteps += stepsBetween(currentPos, nextPos)
		visitCounts[nextPos]++
		currentPos = nextPos
	}

	return totalSteps, visitCounts, nil
}

func solve2(visitCounts []int) int {
	longestPath := visitCounts[0] * len(field)
	previousPos := 0

	for pos := len(field) - 1; pos > 0; pos-- {
		visits := visitCounts[pos]
		if visits == 0 {
			continue
		}
		longestPath += stepsBetween(previousPos, pos)
		longestPath += (visits - 1) * len(field)
		previousPos = pos
	}

	return longestPath
}

func stepsBetween(from, to int) int {
	steps := (to - from + len(field)) % len(field)
	if steps == 0 {
		return len(field)
	}
	return steps
}
