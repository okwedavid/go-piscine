package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	if n < 0 {
		z01.PrintRune('-')
	}
	recursivePrint(n)
}

func recursivePrint(n int) {
	if n == 0 {
		return
	}
	if n > 0 {
		recursivePrint(n / 10)
		z01.PrintRune(rune(n%10) + '0')
	} else {
		recursivePrint(n / 10)
		z01.PrintRune(rune(-(n % 10)) + '0')
	}
}
