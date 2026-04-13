package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) < 3 || args[0] != "-c" {
		return
	}

	byteCount := 0
	for _, char := range args[1] {
		if char < '0' || char > '9' {
			return
		}
		byteCount = byteCount*10 + int(char-'0')
	}

	files := args[2:]
	exitStatus := 0
	printedSomething := false

	for _, fileName := range files {
		content, err := os.ReadFile(fileName)
		if err != nil {
			fmt.Printf("%v\n", err)
			exitStatus = 1
			printedSomething = true // Mark that an error was printed
			continue
		}

		if len(files) > 1 {
			if printedSomething {
				fmt.Printf("\n")
			}
			fmt.Printf("==> %s <==\n", fileName)
		}

		start := len(content) - byteCount
		if start < 0 {
			start = 0
		}

		fmt.Print(string(content[start:]))
		printedSomething = true
	}

	if exitStatus != 0 {
		os.Exit(exitStatus)
	}
}
