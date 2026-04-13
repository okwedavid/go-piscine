package piscine

func Join(strs []string, sep string) string {
	result := ""

	for i := 0; i < len(strs); i++ {
		// Add the word from the list
		result += strs[i]

		// If it's NOT the last word, add the separator
		if i < len(strs)-1 {
			result += sep
		}
	}

	return result
}
