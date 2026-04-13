package piscine

func AtoiBase(s string, base string) int {
	b := []rune(base)
	nBase := len(b)

	// 1. Validate the base
	if nBase < 2 {
		return 0
	}

	for i := 0; i < nBase; i++ {
		if b[i] == '+' || b[i] == '-' {
			return 0
		}
		for j := i + 1; j < nBase; j++ {
			if b[i] == b[j] {
				return 0
			}
		}
	}

	// 2. Convert string s to integer
	res := 0
	sr := []rune(s)

	for i := 0; i < len(sr); i++ {
		// Find the index of the current rune in the base
		val := -1
		for index, char := range b {
			if char == sr[i] {
				val = index
				break
			}
		}

		// If character is not found in the base, it's invalid (per rules)
		if val == -1 {
			return 0
		}

		// Standard base conversion math: result * base + digit_value
		res = res*nBase + val
	}

	return res
}
