package piscine

func SortWordArr(a []string) {
	for i := 0; i < len(a)-1; i++ {
		for j := i + 1; j < len(a); j++ {
			// Compare strings by ASCII value
			if a[i] > a[j] {
				// Swap elements
				a[i], a[j] = a[j], a[i]
			}
		}
	}
}
