package main

import (
	"fmt"
	"os"
)

func main() {
	// Get the arguments (skipping the program name at index 0)
	args := os.Args[1:]

	// Check each argument one by one
	for _, arg := range args {
		// If the word matches any of the three secret strings
		if arg == "01" || arg == "galaxy" || arg == "galaxy 01" {
			fmt.Println("Alert!!!")
			// We found a match, so we print once and stop the program
			return
		}
	}
}
