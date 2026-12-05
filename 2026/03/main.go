package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func solvePart1(fieldMap [][]bool) int {
	squares := 0
	for rowIndex := 0; rowIndex < len(fieldMap)-1; rowIndex++ {
		for colIndex := 0; colIndex < len(fieldMap[rowIndex])-1; colIndex++ {
			cell := fieldMap[rowIndex][colIndex]
			if cell {
				for distance := 1; distance+colIndex < len(fieldMap[rowIndex]) && distance+rowIndex < len(fieldMap); distance++ {
					if isFieldTrue(rowIndex, distance+colIndex, fieldMap) &&
						isFieldTrue(rowIndex+distance, colIndex, fieldMap) &&
						isFieldTrue(rowIndex+distance, colIndex+distance, fieldMap) {
						squares++
					}
				}
			}
		}
	}
	return squares
}

func isFieldTrue(row int, column int, fieldMap [][]bool) bool {
	if row >= len(fieldMap) || row < 0 || column >= len(fieldMap[row]) || column < 0 {
		return false
	}
	return fieldMap[row][column]
}

func solvePart2(fieldMap [][]bool) int {
	squares := 0
	for rowIndex := 0; rowIndex < len(fieldMap)-1; rowIndex++ {
		for colIndex := 0; colIndex < len(fieldMap[rowIndex])-1; colIndex++ {
			cell := fieldMap[rowIndex][colIndex]
			if cell {
				for distanceVertical := 1; distanceVertical < len(fieldMap)-rowIndex; distanceVertical++ {
					for horizontalIndex := 0; horizontalIndex <= colIndex; horizontalIndex++ {
						if isFieldTrue(rowIndex+distanceVertical, horizontalIndex, fieldMap) &&
							isFieldTrue(rowIndex+(colIndex-horizontalIndex), colIndex+distanceVertical, fieldMap) &&
							isFieldTrue(rowIndex+distanceVertical+(colIndex-horizontalIndex), horizontalIndex+distanceVertical, fieldMap) {
							squares++
						}
					}
				}
			}
		}
	}
	return squares
}

func main() {
	file, err := os.Open("03/input.txt")
	if err != nil {
		log.Fatalf("opening input: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var fieldMap [][]bool
	for scanner.Scan() {
		line := scanner.Text()
		fieldLine := make([]bool, len(line))
		for charIndex, char := range line {
			fieldLine[charIndex] = char == '#'
		}
		fieldMap = append(fieldMap, fieldLine)
	}
	errScanner := scanner.Err()
	if errScanner != nil {
		log.Fatalf("reading input: %v", err)
	}

	fmt.Println("Part 1:", solvePart1(fieldMap))
	fmt.Println("Part 2:", solvePart2(fieldMap))
}
