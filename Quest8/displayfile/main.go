package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	// Basic check for required arguments: -c <value> <file>
	if len(args) < 3 {
		return
	}

	// Parse the offset from the second argument (index 1)
	offset := 0
	for _, r := range args[1] {
		if r >= '0' && r <= '9' {
			offset = offset*10 + int(r-'0')
		}
	}

	files := args[2:]
	hasError := false
	multiple := len(files) > 1

	for i, fileName := range files {
		// If multiple files, print a blank line before every block except the first
		if multiple && i > 0 {
			fmt.Printf("\n")
		}

		file, err := os.Open(fileName)
		if err != nil {
			// Print the system error message directly
			fmt.Printf("%v\n", err)
			hasError = true
			continue
		}

		// Print the header if more than one file is being processed
		if multiple {
			fmt.Printf("==> %s <==\n", fileName)
		}

		// Calculate the tail position
		stat, _ := file.Stat()
		size := stat.Size()
		start := size - int64(offset)
		if start < 0 {
			start = 0
		}

		// Read and output the specific tail bytes
		data := make([]byte, size-start)
		_, readErr := file.ReadAt(data, start)
		if readErr == nil {
			os.Stdout.Write(data)
		}
		file.Close()
	}

	// Ensure the program exits with 1 if any file failed
	if hasError {
		os.Exit(1)
	}
}
