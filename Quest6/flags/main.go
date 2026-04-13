package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	// 1. Help / No Arguments check
	if len(args) == 0 || hasHelp(args) {
		fmt.Print("--insert\n  -i\n\t This flag inserts the string into the string passed as argument.\n")
		fmt.Print("--order\n  -o\n\t This flag will behave like a boolean, if it is called it will order the argument.\n")
		return
	}

	var baseStr string
	var insertStr string
	var shouldOrder bool

	// 2. Parse arguments
	for _, arg := range args {
		// Check for --insert= (length 9) or -i= (length 3)
		if len(arg) >= 9 && arg[:9] == "--insert=" {
			insertStr = arg[9:]
		} else if len(arg) >= 3 && arg[:3] == "-i=" {
			insertStr = arg[3:]
		} else if arg == "-o" || arg == "--order" {
			shouldOrder = true
		} else {
			// If it's not a flag starting with '-' or '--', it's our base string
			// We only take the first non-flag argument as our base string
			if baseStr == "" {
				baseStr = arg
			}
		}
	}

	// 3. Combine strings
	result := baseStr + insertStr

	// 4. Sort if needed (ASCII order)
	runes := []rune(result)
	if shouldOrder {
		for i := 0; i < len(runes)-1; i++ {
			for j := 0; j < len(runes)-i-1; j++ {
				if runes[j] > runes[j+1] {
					runes[j], runes[j+1] = runes[j+1], runes[j]
				}
			}
		}
	}

	// 5. Final Output
	fmt.Println(string(runes))
}

func hasHelp(args []string) bool {
	for _, a := range args {
		if a == "-h" || a == "--help" {
			return true
		}
	}
	return false
}
