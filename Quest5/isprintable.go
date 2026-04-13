package piscine

func IsPrintable(s string) bool {
	// Loop through each character (rune) in the string
	for _, r := range s {
		// Printable ASCII characters range from 32 (space) to 126 (~)
		if r < 32 || r > 126 {
			return false
		}
	}

	// If the loop finishes, all characters are printable
	return true
}
