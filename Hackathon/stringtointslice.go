package piscine

func StringToIntSlice(str string) []int {
	var result []int

	// Using 'range' tells Go to look at the full character (rune)
	// instead of just the tiny pieces (bytes)
	for _, char := range str {
		// Convert the full character directly to an int
		result = append(result, int(char))
	}

	return result
}
