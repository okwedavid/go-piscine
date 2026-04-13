package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// 1. Get the raw program name from the first argument
	arguments := os.Args
	programPath := arguments[0]

	// 2. Find the last index of the '/' character
	lastSlash := 0
	for i, char := range programPath {
		if char == '/' {
			lastSlash = i + 1
		}
	}

	// 3. Extract the name after the last slash
	programName := programPath[lastSlash:]

	// 4. Print the name character by character
	for _, r := range programName {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
