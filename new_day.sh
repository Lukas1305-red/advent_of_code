#!/bin/bash

if [ "$#" -ne 2 ]; then
	echo "Usage: $0 <day> <task-name>"
	exit 1
fi

day="$1"
name="$2"

mkdir -p "$day"

if [ -e "$day/$name.go" ]; then
	echo "File already exists!"
	exit 1
fi

touch "$day/input.txt"

cat > "$day/$name.go" <<'EOF'
package main

import "advent_of_code/lib"

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

func solveTask1(input string) int {
	return 0
}

func solveTask2(input string) int {
	return 0
}
EOF