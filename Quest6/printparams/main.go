package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// 1. Get all command-line arguments
	args := os.Args

	// 2. Loop through arguments starting from the second one (index 1)
	for i := 1; i < len(args); i++ {
		// 3. Print each character of the current argument
		for _, r := range args[i] {
			z01.PrintRune(r)
		}
		// 4. Print a newline after each argument
		z01.PrintRune('\n')
	}
}
