package piscine

func Abort(a, b, c, d, e int) int {
	median := []int{a, b, c, d, e}

	for i := 0; i < len(median); i++ {
		for j := i; j < len(median); j++ {
			if median[i] > median[j] {
				median[i], median[j] = median[j], median[i]
			}
		}
	}
	return median[2]
}
