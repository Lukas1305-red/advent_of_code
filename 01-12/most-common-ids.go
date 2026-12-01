package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
)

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

func main() {
	// CLI definitions
	mostCommon := flag.Bool("mostCommon", true, "Defines whether the three most common or three least common ids are multiplied together (defaults to true)")
	flag.Parse()

	file, _ := os.Open("input.txt")
	defer file.Close()

	r := bufio.NewReader(file)
	m := map[string]int{}

	for {
		line, _, err := r.ReadLine()
		if len(line) > 0 {
			s := string(line)
			_, ok := m[s]
			if ok == true {
				m[s]++
			} else {
				m[s] = 1
			}
		}
		if err != nil {
			break
		}
	}

	ret := getSolution(m, *mostCommon)

	product := 1
	for i := 0; i < len(ret); i++ {
		idValue, err := strconv.Atoi(ret[i])
		if err == nil {
			product = product * idValue
		} else {
			fmt.Println(err)		
		}
		
	}
	fmt.Println(ret)
	fmt.Println(product)
}