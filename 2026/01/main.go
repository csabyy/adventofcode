package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

type entry struct {
	key   int
	count int
}

func main() {
	file, err := os.Open("01/input.txt")
	if err != nil {
		log.Fatalf("opening input: %v", err)
	}
	defer file.Close()

	result1, result2, err := solve(file)
	if err != nil {
		log.Fatalf("solving puzzle: %v", err)
	}

	fmt.Println("Result 1:", result1)
	fmt.Println("Result 2:", result2)
}

func solve(r io.Reader) (int, int, error) {
	counts := make(map[int]int)
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		val, err := strconv.Atoi(line)
		if err != nil {
			return 0, 0, fmt.Errorf("parsing %q: %w", line, err)
		}
		counts[val]++
	}
	if err := scanner.Err(); err != nil {
		return 0, 0, fmt.Errorf("scanning input: %w", err)
	}

	if len(counts) < 3 {
		return 0, 0, fmt.Errorf("expected at least 3 distinct values, got %d", len(counts))
	}

	top3 := [3]entry{{0, -1}, {0, -1}, {0, -1}}
	bottom3 := [3]entry{{0, math.MaxInt}, {0, math.MaxInt}, {0, math.MaxInt}}

	for k, v := range counts {
		if v > top3[0].count {
			top3[2] = top3[1]
			top3[1] = top3[0]
			top3[0] = entry{key: k, count: v}
		} else if v > top3[1].count {
			top3[2] = top3[1]
			top3[1] = entry{key: k, count: v}
		} else if v > top3[2].count {
			top3[2] = entry{key: k, count: v}
		}

		if v < bottom3[0].count {
			bottom3[2] = bottom3[1]
			bottom3[1] = bottom3[0]
			bottom3[0] = entry{key: k, count: v}
		} else if v < bottom3[1].count {
			bottom3[2] = bottom3[1]
			bottom3[1] = entry{key: k, count: v}
		} else if v < bottom3[2].count {
			bottom3[2] = entry{key: k, count: v}
		}
	}

	result1 := top3[0].key * top3[1].key * top3[2].key
	result2 := bottom3[0].key * bottom3[1].key * bottom3[2].key
	return result1, result2, nil
}
