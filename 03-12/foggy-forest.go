package main

import (
	"advent_of_code/lib"
	"strings"
)

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

func solveTask1(input string) int {
	forest := getForestFromInput(input)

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
	return ret
}

func solveTask2(input string) int {
	forest := getForestFromInput(input)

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
	return ret
}

func getForestFromInput(input string) [][]byte {
	forest := [][]byte{}

	for _, line := range strings.Fields(input) {
		forest = append(forest, []byte(line))
	}
	return forest
}
