package piscine

func IsAlphanumeric(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

func Capitalize(s string) string {
	r := []rune(s)
	newWord := true

	for i := 0; i < len(r); i++ {
		if IsAlphanumeric(r[i]) {
			if newWord {
				// Capitalize if it's the start of a word
				if r[i] >= 'a' && r[i] <= 'z' {
					r[i] = r[i] - 32
				}
				newWord = false
			} else {
				// Lowercase if it's in the middle of a word
				if r[i] >= 'A' && r[i] <= 'Z' {
					r[i] = r[i] + 32
				}
			}
		} else {
			// If not alphanumeric, the next alphanumeric character starts a new word
			newWord = true
		}
	}

	return string(r)
}
