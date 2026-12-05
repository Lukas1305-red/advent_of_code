package main

import (
	"advent_of_code/lib"
	"strconv"
	"strings"
)

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

func solveTask1(input string) int {
	m := getMapFromInput(input)
	mostCommonIds := getSolution(m, true)
	
	return getOutput(mostCommonIds)
}

func solveTask2(input string) int {
	m := getMapFromInput(input)
	mostCommonIds := getSolution(m, false)
	
	return getOutput(mostCommonIds)
}

func getMapFromInput(input string) map[string]int {
	m := make(map[string]int)

	for _, id := range strings.Fields(input) {
		m[id]++
	}
	return m
}

func getOutput(idsToMul [3]string) int {
	product := 1
	for i := 0; i < len(idsToMul); i++ {
		idValue, err := strconv.Atoi(idsToMul[i])
		if err == nil {
			product = product * idValue
		} else {
			panic(err)
		}
	}
	return product
}

func getSolution(m map[string]int, mostCommon bool) [3]string {
	ret := [3]string{}

	for id := range m {
    for i := 0; i < len(ret); i++ {
      if ret[i] == "" || (mostCommon && m[id] > m[ret[i]]) || (!mostCommon && m[id] < m[ret[i]]) {
          id, ret[i] = ret[i], id
      }
    }
	}

	return ret
}
