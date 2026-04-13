package piscine

func LoafOfBread(str string) string {
	var result string
	var word string
	count := 0

	// Initial validation: count non-space characters
	total := 0
	for _, ch := range str {
		if ch != ' ' {
			total++
		}
	}

	if total == 0 {
		return "\n"
	}

	if total < 5 {
		return "Invalid Output\n"
	}

	// Main word building loop
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			word += string(str[i])
			count++
		}

		// When a 5-character word is formed
		if count == 5 {
			if result != "" {
				result += " "
			}
			result += word
			word = ""
			count = 0

			// Skip the next character as per image line 33
			i++
		}
	}

	// Append any remaining characters less than 5
	if word != "" {
		if result != "" {
			result += " "
		}
		result += word
	}

	return result + "\n"
}
