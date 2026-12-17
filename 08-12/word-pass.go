package main

import (
	"advent_of_code/lib"
	"strconv"
	"strings"
)

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

func solveTask1(input string) string {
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
	extendedSeed := extendString(seed, start + length + 1)
	password := extendedSeed[start - 1 : start + length - 1]
	return password
}

func solveTask2(input string) int {
	return 0
}

func extendString(seed string, minLength int) string {
	ret := seed
	i := 0
	for len(ret) < minLength {
		slice := reverse(ret[i : 2 * i + 1])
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
