package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func isValidSeries(field map[rune][]int, candidateAmount int) bool {
	colourTrack := make([]rune, candidateAmount)
	for colour, colorOccurrenceArray := range field {
		for _, colorOccurrence := range colorOccurrenceArray {
			trackPosition := colorOccurrence % candidateAmount
			if colourTrack[trackPosition] != 0 && colourTrack[trackPosition] != colour {
				return false
			}
			colourTrack[trackPosition] = colour
		}
	}
	return true
}

func solve(fields []map[rune][]int) int {
	instructions := 0
	for _, field := range fields {
		if len(field) <= 1 {
			instructions++
		} else {
			candidateAmount := len(field)
			for !isValidSeries(field, candidateAmount) {
				candidateAmount++
			}
			instructions += candidateAmount
		}
	}
	return instructions
}

func main() {
	file, err := os.Open("04/input.txt")
	if err != nil {
		log.Fatalf("opening input: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var fieldPart1 []map[rune][]int

	countsPart2 := make(map[rune][]int)
	runningCharIndex := 0

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		counts := make(map[rune][]int)

		for charIndex, char := range line {
			runningCharIndex++
			if char == '?' {
				continue
			}
			counts[char] = append(counts[char], charIndex)
			countsPart2[char] = append(countsPart2[char], runningCharIndex)
		}
		fieldPart1 = append(fieldPart1, counts)
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("reading input: %v", err)
	}

	fmt.Println("Part 1:", solve(fieldPart1))
	fmt.Println("Part 2:", solve([]map[rune][]int{countsPart2}))
}
