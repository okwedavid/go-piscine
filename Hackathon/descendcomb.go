package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	firstPair := true

	for i := 99; i >= 0; i-- {
		for j := i - 1; j >= 0; j-- {
			// Print the separator before every pair except the very first one
			if !firstPair {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}

			// Print first number (tens then units)
			z01.PrintRune(rune(i/10 + 48))
			z01.PrintRune(rune(i%10 + 48))

			// Print space between the two numbers
			z01.PrintRune(' ')

			// Print second number (tens then units)
			z01.PrintRune(rune(j/10 + 48))
			z01.PrintRune(rune(j%10 + 48))

			firstPair = false
		}
	}
}
