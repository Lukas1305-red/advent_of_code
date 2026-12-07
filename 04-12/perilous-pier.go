package main

import (
	"advent_of_code/lib"
	"strings"
)

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

func solveTask1(input string) int {
	barcodes := strings.Fields(input)
	ret := 0
	for _, barcode := range barcodes {
		ret += getSolution(barcode)
	}
	return ret
}

func solveTask2(input string) int {
	barcodes := strings.Fields(input)
	var barcodesConcat strings.Builder
	for _, barcode := range barcodes {
		barcodesConcat.WriteString(barcode)
	}
	return getSolution(barcodesConcat.String())
}

func getSolution(barcode string) int {
	colors := map[byte]bool{}

	for i := 0; i < len(barcode); i++ {
		if barcode[i] != '?' {
			colors[barcode[i]] = true
		}
	}

	for k := max(1, len(colors)); k <= len(barcode); k++ {
		pattern := make([]byte, k)
		valid := true

		for i := 0; i < len(barcode); i++ {
			if barcode[i] == '?' {
				continue
			}

			j := i % k

			if pattern[j] == 0 {
				pattern[j] = barcode[i]
			} else if pattern[j] != barcode[i] {
				valid = false
				break
			}
		}

		if valid {
			return k
		}
	}

	return len(barcode)
}
