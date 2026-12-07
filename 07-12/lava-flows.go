package main

import (
	"advent_of_code/lib"
	"regexp"
	"strconv"
	"strings"
)

type Point struct {
	X int
	Y int
}

type Entry interface {
	isEntry()
}

type CoordEntry struct {
	Point
}

type RelCoordEntry struct {
	Dx         int
	Dy         int
	RelativeTo string
}

type InBetweenEntry struct {
	ID1 string
	ID2 string
}

func (e CoordEntry) isEntry() {}

func (e RelCoordEntry) isEntry() {}

func (e InBetweenEntry) isEntry() {}

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

func solveTask1(input string) Point {
	entryMap := parseInput(input)
	shovelEntry := entryMap["SHOVEL"]
	point := dfs(entryMap, shovelEntry)
	return point
}

func solveTask2(input string) int {
	return 0
}

func dfs(entryMap map[string]Entry, currEntry Entry) Point {
	if currEntry, ok := currEntry.(CoordEntry); ok {
		return currEntry.Point
	}
	if currEntry, ok := currEntry.(RelCoordEntry); ok {
		relativePointEntry := entryMap[currEntry.RelativeTo]
		relativePoint := dfs(entryMap, relativePointEntry)
		dx := currEntry.Dx
		dy := currEntry.Dy
		return Point{X: relativePoint.X + dx, Y: relativePoint.Y + dy}
	}
	if currEntry, ok := currEntry.(InBetweenEntry); ok {
		point1Entry := entryMap[currEntry.ID1]
		point2Entry := entryMap[currEntry.ID2]
		point1 := dfs(entryMap, point1Entry)
		point2 := dfs(entryMap, point2Entry)
		x := (point1.X + point2.X) / 2
		y := (point1.Y + point2.Y) / 2
		return Point{X: x, Y: y}
	}
	return Point{X: -1, Y: -1}
}

var (
	coordRegex     = regexp.MustCompile(`^([A-Z]+) is at ([+-]?\d+),([+-]?\d+)$`)
	relCoordRegex  = regexp.MustCompile(`^([A-Z]+) is ([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`)
	inBetweenRegex = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)
)

func parseInput(input string) map[string]Entry {
	entries := strings.Split(input, "\n")
	entryMap := make(map[string]Entry)
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if matches := coordRegex.FindStringSubmatch(entry); matches != nil {
			id := matches[1]
			x, _ := strconv.Atoi(matches[2])
			y, _ := strconv.Atoi(matches[3])
			entryMap[id] = CoordEntry{Point: Point{X: x, Y: y}}
		} else if matches := relCoordRegex.FindStringSubmatch(entry); matches != nil {
			id := matches[1]
			dx, _ := strconv.Atoi(matches[2])
			dy, _ := strconv.Atoi(matches[3])
			relID := matches[4]
			entryMap[id] = RelCoordEntry{Dx: dx, Dy: dy, RelativeTo: relID}
		} else if matches := inBetweenRegex.FindStringSubmatch(entry); matches != nil {
			id := matches[1]
			pointA := matches[2]
			pointB := matches[3]
			entryMap[id] = InBetweenEntry{ID1: pointA, ID2: pointB}
		} else {
			panic("Invalid input: " + entry)
		}
	}
	return entryMap
}
