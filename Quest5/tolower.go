package piscine

func ToLower(s string) string {
	// 1. Convert string to a slice of runes so we can modify individual characters
	r := []rune(s)

	for i := 0; i < len(r); i++ {
		// 2. Check if the character is an uppercase letter (A-Z)
		if r[i] >= 'A' && r[i] <= 'Z' {
			// 3. Add 32 to shift it to lowercase
			r[i] = r[i] + 32
		}
	}

	// 4. Convert the modified slice back into a string
	return string(r)
}
