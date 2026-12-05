#!/bin/bash

read_clipboard() {
	if command -v pbpaste &>/dev/null; then
		pbpaste
	elif command -v wl-paste &>/dev/null; then
		wl-paste
	elif command -v xclip &>/dev/null; then
		xclip -selection clipboard -o
	elif command -v powershell.exe &>/dev/null; then
		powershell.exe -NoProfile -Command 'Get-Clipboard -Raw'
	else
		echo "No supported clipboard tool found!" >&2
		return 1
	fi
}

if [ "$#" -lt 2 ] || [ "$#" -gt 3 ]; then
	echo "Usage: $0 <day> <task-name> [input | --clipboard]"
	exit 1
fi

day="$1"
name="$2"

mkdir -p "$day"

if [ -e "$day/$name.go" ]; then
	echo "File already exists!"
	exit 1
fi

if [ "$#" -eq 3 ]; then
	if [ "$3" = "--clipboard" ]; then
		read_clipboard > "$day/input.txt" || exit 1
	else
		printf '%s\n' "$3" > "$day/input.txt"
	fi
else
	touch "$day/input.txt"
fi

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