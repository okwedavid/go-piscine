package piscine

func SplitWhiteSpaces(s string) []string {
	var result []string
	word := ""

	for _, r := range s {
		// Check for space, tab, or newline
		if r == ' ' || r == '\t' || r == '\n' {
			if word != "" {
				result = append(result, word)
				word = ""
			}
		} else {
			word += string(r)
		}
	}

	// Append the last word if the string didn't end with whitespace
	if word != "" {
		result = append(result, word)
	}

	return result
}
