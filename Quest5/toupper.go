package piscine

func ToUpper(s string) string {
	// Convert the string to a slice of runes so we can change them
	r := []rune(s)

	for i := 0; i < len(r); i++ {
		// If the character is a lowercase letter (between 'a' and 'z')
		if r[i] >= 'a' && r[i] <= 'z' {
			// Subtract 32 to turn it into an uppercase letter
			r[i] = r[i] - 32
		}
	}

	// Convert the slice back into a string and return it
	return string(r)
}
