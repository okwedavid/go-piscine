package piscine

func CollatzCountdown(start int) int {
	// Rule: If it's 0 or a minus number, it's an error!
	if start <= 0 {
		return -1
	}

	steps := 0
	// Keep jumping until we land on the number 1
	for start != 1 {
		if start%2 == 0 {
			// If it's EVEN, cut it in half
			start = start / 2
		} else {
			// If it's ODD, triple it and add one
			start = (start * 3) + 1
		}
		steps++
	}
	return steps
}
