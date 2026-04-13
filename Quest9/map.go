package piscine

func Map(f func(int) bool, a []int) []bool {
	// Create a result slice with the same length as the input
	res := make([]bool, len(a))

	for i, v := range a {
		// Apply the function and store the boolean result
		res[i] = f(v)
	}

	return res
}
