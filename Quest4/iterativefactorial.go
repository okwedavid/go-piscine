package piscine

func IterativeFactorial(nb int) int {
	// Factorials are not defined for negative numbers
	// Returning 0 per instructions
	if nb < 0 {
		return 0
	}

	// 0! and 1! are both 1
	if nb == 0 || nb == 1 {
		return 1
	}

	// Overflows start after 20 for 64-bit integers
	if nb > 20 {
		return 0
	}

	result := 1
	for i := 1; i <= nb; i++ {
		result *= i
	}

	return result
}
