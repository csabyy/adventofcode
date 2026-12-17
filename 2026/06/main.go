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

func getOriginalDistances(arrangements []Point) []PointsDistance {
	var pointDistance []PointsDistance
	for i := range arrangements {
		for j := i + 1; j < len(arrangements); j++ {
			p1 := arrangements[i]
			p2 := arrangements[j]

			pointDistance = append(pointDistance, PointsDistance{p1, p2, int(math.Abs(float64(p1.x - p2.x))), int(math.Abs(float64(p1.y - p2.y)))})
		}
	}
	return pointDistance
}

func isValidArrangement(originalDistances []PointsDistance, candidatePoints []Point) bool {
	candidateDistances := getOriginalDistances(candidatePoints)

	allValid := true

	for i := range originalDistances {
		originalDistance := originalDistances[i]
		isValid := slices.ContainsFunc(candidateDistances, func(candidateDistance PointsDistance) bool {
			return originalDistance.p1.value == candidateDistance.p1.value && originalDistance.p2.value == candidateDistance.p2.value &&
				originalDistance.xDistance == candidateDistance.xDistance && originalDistance.yDistance == candidateDistance.yDistance
		})

		allValid = allValid && isValid

		if !isValid {
			break
		}
	}

	return allValid
}

func main() {
	arrangements := []Point{
		{47, 30, 1},
		{29, 59, 2},
		{56, 35, 3},
	}

	distances := getOriginalDistances(arrangements)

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

	var candidates []int
	var point2026Coordinates Point
	for nodeKey, nodeValue := range nodes {
		if len(nodeValue) == 2 {
			availableNodes, points := traverseGraph(nodes, nodeKey)
			ok := isValidArrangement(distances, points)
			fmt.Println(nodeKey, nodeValue, ok)
			if ok {
				point2026Coordinates = Point{0, 0, 0}
			}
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
		}
	}

	fmt.Println("Part 1:", candidates[0])
	fmt.Println("Part 2:", point2026Coordinates)
}

func toCoordinates(depth int, currentValue int, currentIndex int, maxSide int) Point {
	x := 0
	if depth <= maxSide {
		x = currentIndex
	} else {
		x = depth - maxSide + currentIndex
	}
	y := int(math.Min(float64(depth), float64(maxSide))) - currentIndex

	return Point{x, y, currentValue}
}

type Point struct {
	x, y, value int
}

type PointsDistance struct {
	p1        Point
	p2        Point
	xDistance int
	yDistance int
}

func traverseGraph(nodes map[int][]int, startNode int) ([]int, []Point) {
	middleDistance := int(math.Sqrt(float64(len(nodes)))) - 1
	var diagonalNodes []int

	var points []Point

	visited := map[int]bool{startNode: true}
	nodesToVisit := []int{startNode}
	for currentDepth := 0; len(nodesToVisit) > 0; currentDepth++ {
		var newNodesToVisit []int
		for currentNodeIndex, currentNode := range nodesToVisit {
			if currentNode == 2026 || currentNode == 1 || currentNode == 2 || currentNode == 3 {
				points = append(points, toCoordinates(currentDepth, currentNode, currentNodeIndex, middleDistance))
			}

			for _, neighbour := range nodes[currentNode] {
				if visited[neighbour] {
					continue
				}
				visited[neighbour] = true
				newNodesToVisit = append(newNodesToVisit, neighbour)
			}
		}

		if n := len(newNodesToVisit); n > 2 {
			if len(nodes[newNodesToVisit[0]]) > len(nodes[newNodesToVisit[1]]) {
				newNodesToVisit[0], newNodesToVisit[1] = newNodesToVisit[1], newNodesToVisit[0]
			}
			if len(nodes[newNodesToVisit[n-2]]) < len(nodes[newNodesToVisit[n-1]]) {
				newNodesToVisit[n-2], newNodesToVisit[n-1] = newNodesToVisit[n-1], newNodesToVisit[n-2]
			}
		}

		if currentDepth == middleDistance-1 {
			diagonalNodes = newNodesToVisit
		}
		nodesToVisit = newNodesToVisit
	}

	return diagonalNodes, points
}
