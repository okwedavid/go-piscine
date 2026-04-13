package piscine

func ReverseMenuIndex(menu []string) []string {
	// Calculate how many items are in the menu
	n := len(menu)

	// Create a new slice with the same size (no append needed)
	reversed := make([]string, n)

	// Take items from the end of 'menu' and put them in 'reversed'
	for i := 0; i < n; i++ {
		reversed[i] = menu[n-1-i]
	}

	return reversed
}
