package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	b := []rune(base)
	nBase := len(b)

	// 1. Check if base is valid
	if nBase < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	for i := 0; i < nBase; i++ {
		if b[i] == '+' || b[i] == '-' {
			z01.PrintRune('N')
			z01.PrintRune('V')
			return
		}
		for j := i + 1; j < nBase; j++ {
			if b[i] == b[j] {
				z01.PrintRune('N')
				z01.PrintRune('V')
				return
			}
		}
	}

	// 2. Handle negative numbers
	if nbr < 0 {
		z01.PrintRune('-')
	} else {
		nbr = -nbr // Work with negative numbers to avoid overflow of MinInt
	}

	// 3. Recursive conversion
	display(nbr, b, nBase)
}

func display(n int, b []rune, nBase int) {
	if n <= -nBase {
		display(n/nBase, b, nBase)
	}
	// Use negative modulo to get the correct index
	z01.PrintRune(b[-(n % nBase)])
}
