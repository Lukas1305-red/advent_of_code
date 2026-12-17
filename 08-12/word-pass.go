package main

import (
	"advent_of_code/lib"
	"math"
	"strconv"
	"strings"
)

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

func parseInput(input string) (string, int, int) {
	var seed string
	var start, length int
	lines := strings.Split(input, "\n")
	for i, line := range lines {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			value := strings.TrimSpace(parts[1])
			switch i {
			case 0:
				seed = value
			case 1:
				start, _ = strconv.Atoi(value)
			case 2:
				length, _ = strconv.Atoi(value)
			}
		}
	}
	return seed, start, length
}

func solveTask1(input string) string {
	seed, start, length := parseInput(input)
	extendedSeed := extendString(seed, start+length+1)
	password := extendedSeed[start-1 : start+length-1]
	return password
}

func solveTask2(input string) string {
	seed, start, length := parseInput(input)
	var ret strings.Builder
	start += 100000000000000
	seedLen := len(seed)
	for i := range length {
		pos := start + i
		for pos > seedLen {
			extStep := getExtensionStep(seedLen, pos)
			pos = updatePosition(seedLen, pos, extStep)
		}
		ret.WriteString(string(seed[pos-1]))
	}
	return ret.String()
}

func getExtensionStep(seedLen int, pos int) int {
	// seedLen + (N(N + 1) / 2) >= pos
	// solve for N
	if pos <= seedLen {
		return 0
	}
	return int(math.Ceil(-0.5 + math.Sqrt(0.25+2*float64(pos-seedLen))))
}

func updatePosition(seedLen int, pos int, extStep int) int {
	// update position based on the reversed position in the "original" string it was copied over
	appendedStringLen := (extStep * (extStep + 1)) / 2
	currentSeedLen := appendedStringLen + seedLen
	return extStep + (currentSeedLen - pos)
}

func extendString(seed string, minLength int) string {
	ret := seed
	i := 0
	for len(ret) < minLength {
		slice := reverse(ret[i : 2*i+1])
		ret += slice
		i++
	}
	return ret
}

func reverse(s string) string {
	var ret strings.Builder
	for i := len(s) - 1; i >= 0; i-- {
		ret.WriteString(string(s[i]))
	}
	return ret.String()
}
