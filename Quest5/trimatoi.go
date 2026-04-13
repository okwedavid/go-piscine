package piscine

func TrimAtoi(s string) int {
	res := 0
	sign := 1
	foundDigit := false

	for _, r := range s {
		// 1. If we haven't found a digit yet, check for a minus sign
		if !foundDigit && r == '-' {
			sign = -1
		}

		// 2. If it's a digit, add it to the result
		if r >= '0' && r <= '9' {
			res = res*10 + int(r-'0')
			foundDigit = true
		}
		// 3. Ignore everything else (letters, spaces, plus signs)
	}

	return res * sign
}
