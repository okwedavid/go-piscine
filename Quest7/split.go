package piscine

func Split(s, sep string) []string {
	var result []string
	n := len(sep)
	start := 0

	// Loop through the string, stopping before we run out of room for a separator
	for i := 0; i <= len(s)-n; i++ {
		// Check if the current slice matches the separator
		if s[i:i+n] == sep {
			result = append(result, s[start:i])
			start = i + n
			i = start - 1 // Move index forward
		}
	}

	// Append the remaining part of the string
	result = append(result, s[start:])
	return result
}
