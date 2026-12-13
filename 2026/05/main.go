package main

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
)

// const input = "[9] [*9] [/2] [1->9] [oct] [bksp]"

const input = "[1->9] [*7] [oct] [0->9] [3] [bksp] [*9] [/2] [6]"

type OperationInstruction int

const (
	Number OperationInstruction = iota
	Multiplication
	Division
	Swap
	Octal
	Backspace
)

type Instruction struct {
	operation OperationInstruction
	value     int
	valueTo   int
}

func main() {
	instructions, err := parseInstructions(input)
	if err != nil {
		log.Fatalf("parsing instructions: %v", err)
	}

	fmt.Println("Part 1:", solve(instructions, 3, math.MaxInt))
	fmt.Println("Part 2:", solve(instructions, math.MaxInt, 10_000))
}

func parseInstructions(rawInput string) ([]Instruction, error) {
	fields := strings.Fields(rawInput)
	instructions := make([]Instruction, len(fields))

	for i, raw := range fields {
		token := strings.Trim(raw, "[]")

		if token == "bksp" {
			instructions[i] = Instruction{operation: Backspace}
		} else if token == "oct" {
			instructions[i] = Instruction{operation: Octal}
		} else if arg, ok := strings.CutPrefix(token, "*"); ok {
			n, err := strconv.Atoi(arg)
			if err != nil {
				return nil, fmt.Errorf("parsing %q: %w", raw, err)
			}
			instructions[i] = Instruction{operation: Multiplication, value: n}
		} else if arg, ok := strings.CutPrefix(token, "/"); ok {
			n, err := strconv.Atoi(arg)
			if err != nil {
				return nil, fmt.Errorf("parsing %q: %w", raw, err)
			}
			instructions[i] = Instruction{operation: Division, value: n}
		} else if before, after, ok := strings.Cut(token, "->"); ok {
			from, err := strconv.Atoi(before)
			if err != nil {
				return nil, fmt.Errorf("parsing %q: %w", raw, err)
			}
			to, err := strconv.Atoi(after)
			if err != nil {
				return nil, fmt.Errorf("parsing %q: %w", raw, err)
			}
			instructions[i] = Instruction{operation: Swap, value: from, valueTo: to}
		} else {
			n, err := strconv.Atoi(token)
			if err != nil {
				return nil, fmt.Errorf("parsing %q: %w", raw, err)
			}
			instructions[i] = Instruction{operation: Number, value: n}
		}
	}

	return instructions, nil
}

func solve(instructions []Instruction, maxIteration int, maxNumber int) int {
	possibleOutputs := map[int]struct{}{}
	possibleOutputs[0] = struct{}{}
	nextRound := map[int]struct{}{}
	nextRound[0] = struct{}{}
	for range maxIteration {
		newPossibilities := executeInstructions(instructions, nextRound)
		nextRound = map[int]struct{}{}
		for newPossibility := range newPossibilities {
			_, contains := possibleOutputs[newPossibility]
			if !contains && newPossibility < maxNumber {
				possibleOutputs[newPossibility] = struct{}{}
				nextRound[newPossibility] = struct{}{}
			}
		}
		if len(nextRound) == 0 {
			break
		}
	}

	result := 0
	for key := range possibleOutputs {
		result += key
	}
	return result
}

func executeInstructions(instructions []Instruction, possibleOutputs map[int]struct{}) map[int]struct{} {
	possibleOutputsCopy := map[int]struct{}{}
	for possibleOutput := range possibleOutputs {
		possibleOutputsCopy[possibleOutput] = struct{}{}
		for _, instruction := range instructions {
			if instruction.operation == Number {
				possibleOutputsCopy[possibleOutput*10+instruction.value] = struct{}{}
			} else if instruction.operation == Backspace {
				possibleOutputsCopy[possibleOutput/10] = struct{}{}
			} else if instruction.operation == Octal {
				poss, _ := strconv.Atoi(strconv.FormatInt(int64(possibleOutput), 8))
				possibleOutputsCopy[poss] = struct{}{}
			} else if instruction.operation == Swap {
				poss, _ := strconv.Atoi(
					strings.Replace(strconv.Itoa(possibleOutput), strconv.Itoa(instruction.value), strconv.Itoa(instruction.valueTo), -1))
				possibleOutputsCopy[poss] = struct{}{}
			} else if instruction.operation == Division {
				possibleOutputsCopy[possibleOutput/instruction.value] = struct{}{}
			} else if instruction.operation == Multiplication {
				possibleOutputsCopy[possibleOutput*instruction.value] = struct{}{}
			}
		}
	}
	return possibleOutputsCopy
}
