package main

import (
	"advent_of_code/lib"
	"regexp"
	"strings"
)

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

var (
	re = regexp.MustCompile(`^(\d+)-(\d+(?:,\d+)*)$`)
)

func solveTask1(input string) string {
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
	corners := [4]string{}
	idx := 0
	for id, neighbors := range graph {
		if len(neighbors) == 2 {
			corners[idx] = id
			idx++
		}
	}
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

func solveTask2(input string) int {
	return 0
}
