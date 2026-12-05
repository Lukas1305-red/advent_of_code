package main

import (
	"advent_of_code/lib"
	"fmt"
)

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

func getColorValue(color rune) int {
	colorMap := map[rune]int{
		'r' : 0,
		'o' : 1,
		'y' : 2,
		'g' : 3,
		'b' : 4,
		'v' : 5,
	}
	return colorMap[color]
}

func solveTask1(input string) int {
	curr := 'r'
	ret := 0
	for _, next := range input {
		if getColorValue(curr) < getColorValue(next) {
			ret += (getColorValue(next) - getColorValue(curr))
		} else {
			ret += (getColorValue(next) + 6 - getColorValue(curr))
		}
		curr = next
	}
	return ret
}

func solveTask2(input string) int {
	counter := map[rune]int{}
	for _, char := range input {
		counter[char]++
	}
	order := [6]rune{
		'r', 'v', 'b', 'g', 'y', 'o',
	}
	fmt.Println(counter)
	ret := 0
	for i := 0; i < len(order); i++ {
		color := order[i]
		fmt.Println("Current color: ", color)
		ret += 6 * counter[color]
		fmt.Println("Current distance: ", ret)
		offset := 5
		for j := i+1; j < len(order); j++ {
			next_color := order[j]
			if counter[next_color] > 0 {
				fmt.Println("Next color: ", next_color)
				ret += offset
				counter[next_color]--
				i = j - 1
				break
			}
			fmt.Println("Next color in order does not have anything: ")
			offset--
			if offset == 0 {
				i = j - 1
			}
		}
	} 
	return ret
}