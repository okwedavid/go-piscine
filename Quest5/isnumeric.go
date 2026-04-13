package piscine

func IsNumeric(s string) bool {
	// Loop through each character (rune) in the string
	for _, r := range s {
		// If the character is NOT between '0' and '9', return false
		if r < '0' || r > '9' {
			return false
		}
	}
	// If the loop finishes, everything was numeric
	return true
}
