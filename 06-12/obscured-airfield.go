package main

import (
	"advent_of_code/lib"
	"regexp"
	"strings"
	"strconv"
)

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

var (
	re = regexp.MustCompile(`^(\d+)-(\d+(?:,\d+)*)$`)
)

func solveTask1(input string) string {
	graph := makeGraph(input)
	corners := getCorners(graph)
	for id := range graph {
		distanceToCorners := -1
		center := true
		for i := range len(corners) {
			currCorner := corners[i]
			distToCurrCorner := shortestPathBfs(graph, id, currCorner)
			if distanceToCorners == -1 {
				distanceToCorners = distToCurrCorner
			} else if distToCurrCorner != distanceToCorners {
				center = false
				break
			}
		}
		if center {
			return id
		}
	}
	return "Not found"
}

func getRelativeCoord(
	graph map[string][]string,
	id string, 
	a string, 
	b string, 
	L int,
	) [2]int {
	dA := shortestPathBfs(graph, id, a)
	dB := shortestPathBfs(graph, id, b)

	x := (dA - dB + L) / 2
	y := dA - x

	return [2]int{x, y}
}

func solveTask2(input string) string {
	graph := makeGraph(input)
	corners := getCorners(graph)
	startId := "2026"
	coord1 := [2]int{47, 30}
	coord2 := [2]int{29, 59}
	coord3 := [2]int{56, 35}

	L := 0
	for _, corner := range corners[1:] {
		d := shortestPathBfs(graph, corners[0], corner)
		if L == 0 || d < L {
			L = d
		}
	}

	for _, a := range corners {
		for _, b := range corners {
			if shortestPathBfs(graph, a, b) != L {
				continue
			}

			p1 := getRelativeCoord(graph, "1", a, b, L)
			p2 := getRelativeCoord(graph, "2", a, b, L)
			p3 := getRelativeCoord(graph, "3", a, b, L)

			dx := coord1[0] - p1[0]
			dy := coord1[1] - p1[1]

			if [2]int{p2[0] + dx, p2[1] + dy} == coord2 &&
				[2]int{p3[0] + dx, p3[1] + dy} == coord3 {
				target := getRelativeCoord(graph, startId, a, b, L)
				x := target[0] + dx
				y := target[1] + dy
				return strconv.Itoa(x) + "," + strconv.Itoa(y)
			}
		}
	}
	return "not found"
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func manhattanDistance(p1, p2 [2]int) int {
  return abs(p1[0]-p2[0]) + abs(p1[1]-p2[1])
}

func getCorners(graph map[string][]string) [4]string {
	corners := [4]string{}
	idx := 0
	for id, neighbors := range graph {
		if len(neighbors) == 2 {
			corners[idx] = id
			idx++
		}
	}
	return corners
}

func makeGraph(input string) map[string][]string {
	rules := strings.Fields(input)
	graph := make(map[string][]string)
	for _, rule := range rules {
		matches := re.FindStringSubmatch(rule)
		id := matches[1]
		neighbors := strings.Split(matches[2], ",")
		graph[id] = append(graph[id], neighbors...)
		for _, neighbor := range neighbors {
			graph[neighbor] = append(graph[neighbor], id)
		}
	}
	return graph
}

func shortestPathBfs(graph map[string][]string, start string, goal string) int {
	queue := []string{}
	queue = append(queue, start)
	visited := map[string]bool{start: true}
  distances := map[string]int{start: 0}
	for len(queue) > 0 {
		nodeId := queue[0]
		queue = queue[1:]
		if nodeId == goal {
			return distances[nodeId]
		}
		for _, neighbor := range graph[nodeId] {
			if !visited[neighbor] {
				visited[neighbor] = true
				distances[neighbor] = distances[nodeId] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	return -1
}
