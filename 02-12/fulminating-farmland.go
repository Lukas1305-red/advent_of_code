package main

import (
	"flag"
	"fmt"
)

func main() {
	var input string
	flag.StringVar(&input, "input", "roygbv", "Robot's program input")
	flag.Parse()

	colorMap := map[rune]int{
		'r' : 0,
		'o' : 1,
		'y' : 2,
		'g' : 3,
		'b' : 4,
		'v' : 5,
	}
	curr := 'r'
	ret := 0
	for _, next := range input {
		if colorMap[curr] < colorMap[next] {
			ret += (colorMap[next] - colorMap[curr])
		} else {
			ret += (colorMap[next] + 6 - colorMap[curr])
		}
		curr = next
	}

	fmt.Println(ret)
}