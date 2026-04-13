package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	// 1. Handle the 0 case immediately
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// 2. Create a frequency map for digits 0-9
	var counts [10]int

	// 3. Extract digits and increment their counts
	temp := n
	for temp > 0 {
		digit := temp % 10
		counts[digit]++
		temp /= 10
	}

	// 4. Print each digit the number of times it appeared
	for i := 0; i <= 9; i++ {
		for j := 0; j < counts[i]; j++ {
			z01.PrintRune(rune(i + '0'))
		}
	}
}
