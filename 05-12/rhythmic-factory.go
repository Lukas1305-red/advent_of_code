package main

import (
	"advent_of_code/lib"
	"regexp"
	"strconv"
	"strings"
)

var (
	appendRegex  = regexp.MustCompile(`^\[(\d+)\]$`)
	mulRegex     = regexp.MustCompile(`^\[\*(\d+)\]$`)
	divRegex     = regexp.MustCompile(`^\[/(\d+)\]$`)
	replaceRegex = regexp.MustCompile(`^\[(\d+)->(\d+)\]$`)
)

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

func doOperation(input string, number int) int {
	ret := number
	if matches := appendRegex.FindStringSubmatch(input); matches != nil {
		// Append
		ret, _ = strconv.Atoi(strconv.Itoa(ret) + matches[1])
	} else if matches := mulRegex.FindStringSubmatch(input); matches != nil {
		// Multiply
		num, _ := strconv.Atoi(matches[1])
		ret *= num
	} else if matches := divRegex.FindStringSubmatch(input); matches != nil {
		// Divide
		num, _ := strconv.Atoi(matches[1])
		ret /= num
	} else if matches := replaceRegex.FindStringSubmatch(input); matches != nil {
		// Replace
		ret, _ = strconv.Atoi(strings.ReplaceAll(
			strconv.Itoa(ret),
			matches[1],
			matches[2],
		))
	} else if input == "[oct]" {
		ret, _ = strconv.Atoi(strconv.FormatInt(int64(ret), 8))
	} else if input == "[bksp]" {
		// Backspace
		ret /= 10
	} else {
		// Invalid input
	}
	return ret
}

func solveTask1(input string) int {
	operations := strings.Fields(input)
	cache := make(map[int]bool)
	dfs(operations, 0, 0, cache, 3)
	ret := 0
	for val := range cache {
		ret += val
	}
	return ret
}

func solveTask2(input string) int {
	operations := strings.Fields(input)
	cache := make(map[int]bool)
	dfs_no_limit(operations, 0, cache)
	ret := 0
	for val := range cache {
		ret += val
	}
	return ret
}

func dfs(operations []string, num_op int, acc int, cache map[int]bool, max_op int) {
	if num_op == max_op {
		return
	}

	for _, operation := range operations {
		displayed_num := doOperation(operation, acc)
		cache[displayed_num] = true
		dfs(operations, num_op + 1, displayed_num, cache, max_op)
	}
}

func dfs_no_limit(operations []string, acc int, cache map[int]bool) {
	for _, operation := range operations {
		displayed_num := doOperation(operation, acc)
		displayed_str := strconv.Itoa(displayed_num)
		if len(displayed_str) < 5 && !cache[displayed_num] {
			cache[displayed_num] = true
			dfs_no_limit(operations, displayed_num, cache)
		}
	}
}