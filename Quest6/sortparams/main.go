package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// 1. Get arguments excluding the program name
	args := os.Args[1:]
	n := len(args)

	// 2. Bubble Sort: Compare and swap strings based on ASCII value
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if args[j] > args[j+1] {
				// Swap the elements
				args[j], args[j+1] = args[j+1], args[j]
			}
		}
	}

	// 3. Print each sorted argument
	for _, word := range args {
		for _, r := range word {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
