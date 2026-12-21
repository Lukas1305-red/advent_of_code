package main

import (
	"advent_of_code/lib"
	"slices"
	"strings"
)

func main() {
	lib.Solve("input.txt", solveTask1, solveTask2)
}

type Direction int

const (
	Up Direction = 1 << iota
	Down
	Left
	Right
)

var printTimes = map[byte]int{
  '|': 2,
  '-': 3,
  'F': 5,
  '7': 7,
  'L': 11,
  'J': 13,
}

func solveTask1(input string) int {
	mainBoard := getMainBoardFromInput(input)
	deduceTraceShapes(mainBoard)
	return computePrintTime(mainBoard)
}

func solveTask2(input string) int {
	mainBoard := getMainBoardFromInput(input)
	deduceTraceShapes(mainBoard)
	closeCircuit(mainBoard)
	return computePrintTime(mainBoard)
}

func closeCircuit(mainBoard [][]byte) {
	// Use Backtracking
	// If encountering a dot, get all candidate shapes
	// Then copy the mainBoard and run a recursion; continue closeCircuit for that shape
	// Recursion stop conditions:
	//     no valid candidates left (failed)
	//     the circuit is closed and does not cover the whole mainBoard (failed)
	//     neighboring tiles are not compatible (failed)
	//     no damaged tiles remain (success)
}

func deduceTraceShapes(mainBoard [][]byte) {
	for {
		mainBoardChanged := false
		for i := range mainBoard {
			for j := range mainBoard[i] {
				currSymbol := mainBoard[i][j]
				if currSymbol == '.' {
					if shape, ok := getTraceShape(mainBoard, i, j); ok {
						mainBoard[i][j] = shape
						mainBoardChanged = true
					}
				}
			}
		}
		if !mainBoardChanged {
			break
		}
	}
}

func getTraceShape(mainBoard [][]byte, rowIdx int, colIdx int) (byte, bool) {
	blockedDirections := []Direction{}
	requiredDirections := []Direction{}
	// left neighbor
	if colIdx != 0 {
		leftNeighbor := mainBoard[rowIdx][colIdx - 1]
		switch leftNeighbor {
    case '-', 'F', 'L':
      requiredDirections = append(requiredDirections, Left)
    case '.':
      // Connection is possible but not required
    default:
      blockedDirections = append(blockedDirections, Left)
    }
	} else {
		blockedDirections = append(blockedDirections, Left)
	}
	// right neighbor
	if colIdx != len(mainBoard[0]) - 1 {
		rightNeighbor := mainBoard[rowIdx][colIdx + 1]
		switch rightNeighbor {
		case '-', 'J', '7':
			requiredDirections = append(requiredDirections, Right)
		case '.':
			// Connection is possible but not required
		default:
			blockedDirections = append(blockedDirections, Right)
		}
	} else {
		blockedDirections = append(blockedDirections, Right)
	}
	// upper neighbor
	if rowIdx != 0 {
		upperNeighbor := mainBoard[rowIdx - 1][colIdx]
		switch upperNeighbor {
		case '|', 'F', '7':
			requiredDirections = append(requiredDirections, Up)
		case '.':
			// Connection is possible but not required
		default:
			blockedDirections = append(blockedDirections, Up)
		}
	} else {
		blockedDirections = append(blockedDirections, Up)
	}
	// lower neighbor
	if rowIdx != len(mainBoard) - 1 {
		lowerNeighbor := mainBoard[rowIdx + 1][colIdx]
		switch lowerNeighbor {
		case '|', 'J', 'L':
			requiredDirections = append(requiredDirections, Down)
		case '.':
			// Connection is possible but not required
		default:
			blockedDirections = append(blockedDirections, Down)
		}
	} else {
		blockedDirections = append(blockedDirections, Down)
	}
	if len(requiredDirections) == 2 {
		return getShape(requiredDirections)
	}

	if len(blockedDirections) == 2 {
    remainingDirections := []Direction{}

    for _, dir := range []Direction{Up, Down, Left, Right} {
      if !slices.Contains(blockedDirections, dir) {
        remainingDirections = append(remainingDirections, dir)
      }
    }
    return getShape(remainingDirections)
	}
	return '.', false
}

func getShape(directions []Direction) (byte, bool) {
	up := slices.Contains(directions, Up)
	down := slices.Contains(directions, Down)
	left := slices.Contains(directions, Left)
	right := slices.Contains(directions, Right)
	switch {
	case up && down:
		return '|', true
	case left && right:
		return '-', true
	case down && right:
		return 'F', true
	case down && left:
		return '7', true
	case up && right:
		return 'L', true
	case up && left:
		return 'J', true
	}
	return '.', false
}

func computePrintTime(mainBoard [][]byte) int {
	ret := 0
	for i := range mainBoard {
		for j := range mainBoard[i]{
			ret += getPrintTime(mainBoard[i][j], i, j)
		}
	}
	return ret
}

func getMainBoardFromInput(input string) [][]byte {
	board := [][]byte{}

	for line := range strings.FieldsSeq(input) {
		board = append(board, []byte(line))
	}
	return board
}

func getPrintTime(trace byte, rowIdx int, colIdx int) int {
	positionFactor := 1 + rowIdx + 1000 * colIdx
	return printTimes[trace] * positionFactor
}