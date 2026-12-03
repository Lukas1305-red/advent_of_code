package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

func solveTask1() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	forest := [][]byte{}

	for scanner.Scan() {
		forest = append(forest, []byte(scanner.Text()))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	ret := 0

	for i := 0; i < len(forest); i++ {
		for j := 0; j < len(forest); j++ {
			if forest[i][j] == '#' {
				// search for a tree in the same row
				for k := j + 1; k < len(forest[i]); k++ {
					offset := k - j
					if forest[i][k] == '#' && i+offset < len(forest) {
						if forest[i+offset][j] == '#' && forest[i+offset][k] == '#' {
							ret++
						}
					}
				}
			}
		}
	}
	fmt.Println("Number of trees in the forest: ", ret)
}

func solveTask2() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	forest := [][]byte{}

	for scanner.Scan() {
		forest = append(forest, []byte(scanner.Text()))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	ret := 0

	for i := 0; i < len(forest); i++ {
		for j := 0; j < len(forest); j++ {
			if forest[i][j] == '#' {
				// search for a tree in the same row (square)
				for k := j + 1; k < len(forest[i]); k++ {
					offset := k - j
					if forest[i][k] == '#' && i+offset < len(forest) {
						if forest[i+offset][j] == '#' && forest[i+offset][k] == '#' {
							ret++
						}
					}
					// Search for rotated squares
					for l := i + 1; l < len(forest); l++ {
						if forest[l][k] == '#' {
							dx := k - j
							dy := l - i

							row1 := i + dx
							col1 := j - dy

							row2 := l + dx
							col2 := k - dy

							if row1 >= 0 && row1 < len(forest) &&
								row2 >= 0 && row2 < len(forest) &&
								col1 >= 0 && col1 < len(forest[row1]) &&
								col2 >= 0 && col2 < len(forest[row2]) {

								if forest[row1][col1] == '#' &&
									forest[row2][col2] == '#' {
									ret++
								}
							}
						}
					}
				}
			}
		}
	}
	fmt.Println("Number of trees in the forest: ", ret)
}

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

	if task == 1 {
		fmt.Println("Task 1")
		solveTask1()
	} else {
		fmt.Println("Task 2")
		solveTask2()
	}
}
