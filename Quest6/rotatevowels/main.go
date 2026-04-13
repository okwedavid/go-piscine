package main

import (
	"os"

	"github.com/01-edu/z01"
)

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

func main() {
	args := os.Args[1:]

	// 1. If no arguments, print a newline and exit
	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	// 2. Collect all vowels in order from all arguments
	var vowels []rune
	for _, s := range args {
		for _, r := range s {
			if isVowel(r) {
				vowels = append(vowels, r)
			}
		}
	}

	// 3. Mirror the vowels back into the strings
	vIdx := len(vowels) - 1
	for i, s := range args {
		runes := []rune(s)
		for j, r := range runes {
			if isVowel(r) {
				// Replace with the vowel from the opposite end
				runes[j] = vowels[vIdx]
				vIdx--
			}
		}

		// 4. Print the modified word character by character
		for _, r := range runes {
			z01.PrintRune(r)
		}

		// 5. Print a space between arguments, but not after the last one
		if i < len(args)-1 {
			z01.PrintRune(' ')
		}
	}

	// 6. Final newline
	z01.PrintRune('\n')
}
