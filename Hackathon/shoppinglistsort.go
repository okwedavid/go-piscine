package piscine

func ShoppingListSort(slice []string) []string {
	// We go through the list many times to make sure everything is in order
	for i := 0; i < len(slice); i++ {
		for j := 0; j < len(slice)-1; j++ {
			// If the word on the left is longer than the word on the right...
			if len(slice[j]) > len(slice[j+1]) {
				// ...swap their places!
				slice[j], slice[j+1] = slice[j+1], slice[j]
			}
		}
	}
	return slice
}
