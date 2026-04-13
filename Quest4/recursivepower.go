package piscine

func RecursivePower(nb int, power int) int {
	// 1. Negative powers return 0 per instructions
	if power < 0 {
		return 0
	}

	// 2. Base case: Any number to the power of 0 is 1
	if power == 0 {
		return 1
	}

	// 3. Recursive step: nb * RecursivePower(nb, power-1)
	return nb * RecursivePower(nb, power-1)
}
