package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// 1. Get the arguments
	args := os.Args

	// 2. Start from the last index (len - 1) and stop before index 0
	for i := len(args) - 1; i >= 1; i-- {
		// 3. Print each character of the current word
		for _, r := range args[i] {
			z01.PrintRune(r)
		}
		// 4. Print a newline after each word
		z01.PrintRune('\n')
	}
}
