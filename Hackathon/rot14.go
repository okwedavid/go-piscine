package piscine

func Rot14(s string) string {
	result := []rune(s)
	for i, r := range result {
		if r >= 'a' && r <= 'z' {
			// Rotate lowercase: (current - 'a' + 14) % 26 + 'a'
			result[i] = (r-'a'+14)%26 + 'a'
		} else if r >= 'A' && r <= 'Z' {
			// Rotate uppercase: (current - 'A' + 14) % 26 + 'A'
			result[i] = (r-'A'+14)%26 + 'A'
		}
	}
	return string(result)
}
