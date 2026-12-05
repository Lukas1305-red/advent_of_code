package lib

import (
	"flag"
	"fmt"
	"os"
)

func Solve[T any, U any](
	filepath string,
	task1 func(string) T,
	task2 func(string) U,
) {
	task := flag.Int("task", 1, "Task to solve")
	flag.Parse()

	data, err := os.ReadFile(filepath)
	if err != nil {
		panic(err)
	}

	input := string(data)

	switch *task {
	case 1:
		fmt.Println(task1(input))
	case 2:
		fmt.Println(task2(input))
	default:
		panic("Invalid task")
	}
}
