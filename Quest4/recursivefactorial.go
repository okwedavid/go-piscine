package piscine

func RecursiveFactorial(nb int) int {
	// 1. Handle non-possible values (negative) and overflows (> 20)
	if nb < 0 || nb > 20 {
		return 0
	}

	// 2. Base case: 0! and 1! are both 1
	if nb == 0 || nb == 1 {
		return 1
	}

	// 3. Recursive step: n * (n-1)!
	return nb * RecursiveFactorial(nb-1)
}
