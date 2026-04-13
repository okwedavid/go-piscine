package piscine

func DescendAppendRange(max, min int) []int {
	// If max is smaller than or equal to min, return the empty slice
	if max <= min {
		return []int{}
	}

	var result []int

	// Start at max and go down. Stop before reaching min.
	for i := max; i > min; i-- {
		result = append(result, i)
	}

	return result
}
