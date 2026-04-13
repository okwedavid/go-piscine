package piscine

func IterativePower(nb int, power int) int {
	// 1. Negative powers return 0 per instructions
	if power < 0 {
		return 0
	}

	// 2. Base case: Any number to the power of 0 is 1
	if power == 0 {
		return 1
	}

	// 3. Iterative calculation
	result := 1
	for i := 0; i < power; i++ {
		result *= nb
	}

	return result
}
