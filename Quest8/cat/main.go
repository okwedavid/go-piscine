package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	// If no arguments, copy Stdin to Stdout
	if len(args) == 0 {
		io.Copy(os.Stdout, os.Stdin)
		return
	}

	for _, fileName := range args {
		file, err := os.Open(fileName)
		if err != nil {
			// Print the error and EXIT IMMEDIATELY to prevent further output
			printStr("ERROR: ")
			printStr(err.Error())
			z01.PrintRune('\n')
			os.Exit(1)
		}

		io.Copy(os.Stdout, file)
		file.Close()
	}
}

// Helper to print strings using z01.PrintRune
func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}
