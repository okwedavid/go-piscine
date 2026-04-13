package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	word := ""

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			// We stop and put whatever we have (even if it's nothing!) into the map
			summary[word]++
			word = ""
		} else {
			word += string(str[i])
		}
	}

	// Put the very last word in
	summary[word]++

	return summary
}
