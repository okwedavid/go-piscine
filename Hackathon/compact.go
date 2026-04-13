package piscine

func Compact(ptr *[]string) int {
	// Create a new empty list to hold the "real" words
	var result []string
	count := 0

	// Get the list that the pointer is looking at
	slice := *ptr

	for i := 0; i < len(slice); i++ {
		// If the word isn't empty, keep it!
		if slice[i] != "" {
			result = append(result, slice[i])
			count++
		}
	}

	// Update the original list to be our new "clean" list
	*ptr = result

	return count
}
