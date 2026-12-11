# Advent of Code
<p align="center">
  <img src="assets/readme-cover.png" alt="Advent of Code" width="800">
</p>
This repository holds my solutions for the Advent of Code Puzzles 2026 (for now, maybe this repo will be extended for future AoC as well). The main goal for this year's Advent of Code is to learn a new programming language, and I chose Go.
I had some first points of contact with Go in my Cloud Computing class, and found the language very elegant. That's why I wanted to follow through and get a proper introduction to this language. Have fun :)

(Note: Because of an upcoming exam, i am not doing them daily, but i will finish most of them before christmas!)

## Folder structure

Each puzzle has its own folder, named by date (`DD-12`), containing my solution and a local `input.txt` file:

```text
.
├── 01-12/
│   ├── most-common-ids.go
│   └── input.txt
├── 02-12/
│   ├── fulminating-farmland.go
│   └── input.txt
├── ...
├── assets/       # README images
├── lib/
│   └── common.go # Shared input loading and task selection
├── go.mod
└── new_day.sh    # Scaffold a new puzzle
```

Puzzle inputs (`*/input.txt`) are ignored by Git.

## Starting a new day

Run `new_day.sh` from the repository root with the folder name and puzzle name (without `.go`):

```bash
./new_day.sh 08-12 puzzle-name
```

This creates `08-12/puzzle-name.go` with `solveTask1` and `solveTask2` stubs, plus an empty `input.txt` if one does not already exist. The script refuses to overwrite an existing Go solution.

You can also supply the input as a quoted third argument or copy it from your clipboard:

```bash
./new_day.sh 08-12 puzzle-name 'puzzle input'
./new_day.sh 08-12 puzzle-name --clipboard
```

These are alternative ways to create the same puzzle. Supplying input replaces any existing `input.txt` in that folder. Clipboard support uses `pbpaste` on macOS, `wl-paste` or `xclip` on Linux, or `powershell.exe` where available.

## Running a solution

With Go 1.24.3 or later installed, run a solution from its puzzle folder so it can find `input.txt`:

```bash
cd 08-12
go run .          # Task 1 (default)
go run . -task 2  # Task 2
```
