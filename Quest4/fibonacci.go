package piscine

func Fibonacci(index int) int {
	// 1. Negative index returns -1 per instructions
	if index < 0 {
		return -1
	}

	// 2. Base Case: Index 0 is 0
	if index == 0 {
		return 0
	}

	// 3. Base Case: Index 1 is 1
	if index == 1 {
		return 1
	}

	// 4. Recursive Step: Sum of the two previous Fibonacci numbers
	return Fibonacci(index-1) + Fibonacci(index-2)
}
