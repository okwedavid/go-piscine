package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	tab := make([]rune, n)
	recursiveCombN(0, '0', n, tab)
	z01.PrintRune('\n')
}

func recursiveCombN(index int, start rune, n int, tab []rune) {
	if index == n {
		for i := 0; i < n; i++ {
			z01.PrintRune(tab[i])
		}
		// The last combination starts with '10-n'. Example: n=3, last is 789.
		if tab[0] != rune('9'-n+1) {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
		return
	}

	for i := start; i <= '9'; i++ {
		tab[index] = i
		recursiveCombN(index+1, i+1, n, tab)
	}
}
