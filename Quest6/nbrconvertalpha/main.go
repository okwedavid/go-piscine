package main

import (
	"os"

	"github.com/01-edu/z01"
)

// Atoi converts a string to an integer, returning -1 for invalid inputs
func Atoi(s string) int {
	res := 0
	if len(s) == 0 {
		return -1
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return -1
		}
		res = res*10 + int(r-'0')
	}
	return res
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	isUpper := false
	startIdx := 0

	// Check for the --upper flag as the first argument
	if args[0] == "--upper" {
		isUpper = true
		startIdx = 1
	}

	// Loop through the remaining numeric arguments
	for i := startIdx; i < len(args); i++ {
		n := Atoi(args[i])

		// Check if position is valid (1-26)
		if n >= 1 && n <= 26 {
			var r rune
			if isUpper {
				r = rune('A' + n - 1)
			} else {
				r = rune('a' + n - 1)
			}
			z01.PrintRune(r)
		} else {
			// Print space for invalid position or invalid integer
			z01.PrintRune(' ')
		}
	}

	// Print a newline only if there were arguments to process
	if len(args) > startIdx {
		z01.PrintRune('\n')
	}
}
