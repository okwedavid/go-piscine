package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	// Step 1: Convert baseFrom to a decimal integer
	decimal := 0
	baseFromLen := len(baseFrom)

	for i := 0; i < len(nbr); i++ {
		index := 0
		// Find the numeric value of the current character in baseFrom
		for j, char := range baseFrom {
			if byte(char) == nbr[i] {
				index = j
				break
			}
		}
		decimal = decimal*baseFromLen + index
	}

	// Step 2: Convert the decimal integer to baseTo
	if decimal == 0 {
		return string(baseTo[0])
	}

	var result []byte
	baseToLen := len(baseTo)

	for decimal > 0 {
		remainder := decimal % baseToLen
		result = append([]byte{baseTo[remainder]}, result...)
		decimal /= baseToLen
	}

	return string(result)
}
