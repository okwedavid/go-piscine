package piscine

func Join(strs []string, sep string) string {
	// 1. If the slice is empty, return an empty string
	if len(strs) == 0 {
		return ""
	}

	// 2. Start the result with the first string
	result := strs[0]

	// 3. Loop through the rest of the strings (starting from index 1)
	for i := 1; i < len(strs); i++ {
		// 4. Add the separator followed by the next string
		result += sep + strs[i]
	}

	return result
}
