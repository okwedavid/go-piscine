package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var board [8]int
	solve(board[:], 0)
}

func solve(board []int, col int) {
	if col == 8 {
		for i := 0; i < 8; i++ {
			z01.PrintRune(rune(board[i] + '0'))
		}
		z01.PrintRune('\n')
		return
	}

	for row := 1; row <= 8; row++ {
		if isSafe(board, col, row) {
			board[col] = row    // Place queen
			solve(board, col+1) // Move to next column
		}
	}
}

func isSafe(board []int, col int, row int) bool {
	for i := 0; i < col; i++ {
		prevRow := board[i]
		diff := col - i
		if prevRow == row || prevRow == row-diff || prevRow == row+diff {
			return false
		}
	}
	return true
}
