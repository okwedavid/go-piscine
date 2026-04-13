package piscine

func Unmatch(a []int) int {
	for _, current := range a {
		count := 0
		// Check every number in the list to see if it matches 'current'
		for _, compare := range a {
			if current == compare {
				count++
			}
		}
		// If the count is odd (1, 3, 5...), it means there's no pair for it
		if count%2 != 0 {
			return current
		}
	}
	// If everyone has a buddy, return -1
	return -1
}
