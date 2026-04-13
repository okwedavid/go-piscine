package piscine

func JumpOver(str string) string {
	// If the string is empty or has no 3rd character
	if len(str) < 3 {
		return "\n"
	}

	result := ""
	// Start at index 2 (the 3rd character) and jump by 3
	for i := 2; i < len(str); i += 3 {
		result += string(str[i])
	}

	// Always add the newline at the end of our collected characters
	return result + "\n"
}
