package piscine

import "github.com/01-edu/z01"

func PrintWordsTables(a []string) {
	for _, word := range a {
		// Print each character of the word
		for _, r := range word {
			z01.PrintRune(r)
		}
		// Print the newline after the word
		z01.PrintRune('\n')
	}
}
