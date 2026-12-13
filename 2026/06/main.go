package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {

	file, err := os.Open("06/input.txt")
	if err != nil {
		log.Fatalf("opening input: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	nodes := make(map[int][]int)

	for scanner.Scan() {
		line := scanner.Text()
		currentNodes := strings.Split(line, "-")
		fromNode, _ := strconv.Atoi(currentNodes[0])

		for part := range strings.SplitSeq(currentNodes[1], ",") {
			toNode, _ := strconv.Atoi(part)
			nodes[fromNode] = append(nodes[fromNode], toNode)
			nodes[toNode] = append(nodes[toNode], fromNode)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("reading input: %v", err)
	}

	distance := int(math.Sqrt(float64(len(nodes)))) - 1

	var candidates []int
	for nodeKey, nodeValue := range nodes {
		if len(nodeValue) == 2 {
			availableNodes := traverseGraph(nodes, nodeKey, distance)
			if len(candidates) == 0 {
				for _, availableNode := range availableNodes {
					candidates = append(candidates, availableNode)
				}
			} else {
				var newCandidates []int
				for _, availableNode := range availableNodes {
					if slices.Contains(candidates, availableNode) {
						newCandidates = append(newCandidates, availableNode)
					}
				}
				candidates = newCandidates
			}
			if len(candidates) == 1 {
				break
			}
		}
	}

	fmt.Println("Part 1:", candidates[0])

}

func traverseGraph(nodes map[int][]int, startNode int, maxDepth int) []int {
	visited := map[int]bool{startNode: true}
	nodesToVisit := []int{startNode}
	for range maxDepth {
		var newNodesToVisit []int
		for _, currentNode := range nodesToVisit {
			for _, neighbour := range nodes[currentNode] {
				if visited[neighbour] {
					continue
				}
				visited[neighbour] = true
				newNodesToVisit = append(newNodesToVisit, neighbour)
			}
		}
		nodesToVisit = newNodesToVisit
	}

	return nodesToVisit
}
