package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"flag"
)

func main() {
		task := 1

		flag.Func("task", "Which task to run (1 or 2)", func(s string) error {
		switch s {
		case "1":
			task = 1
		case "2":
			task = 2
		default:
			return fmt.Errorf("task must be either 1 or 2")
		}
		return nil
	})

	flag.Parse()
	
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var possible_input_string strings.Builder
	for scanner.Scan() {
		possible_input_string.WriteString(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
	possible_inputs := strings.Fields(possible_input_string.String())

	if task == 1 {
		fmt.Println(solveTask1(possible_inputs))
	} else {
		fmt.Println(solveTask2(possible_inputs))
	}
	
}

func doOperation(input string, number int) int {
	var (
    appendRegex  = regexp.MustCompile(`^\[(\d+)\]$`)
    mulRegex     = regexp.MustCompile(`^\[\*(\d+)\]$`)
    divRegex     = regexp.MustCompile(`^\[/(\d+)\]$`)
    replaceRegex = regexp.MustCompile(`^\[(\d+)->(\d+)\]$`)
	)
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

func solveTask1(operations []string) int {
	cache := make(map[int]bool)
	dfs(operations, 0, 0, cache, 3)
	ret := 0
	for val := range cache {
		ret += val
	}
	return ret
}

func solveTask2(operations []string) int {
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

