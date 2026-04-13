package piscine

func CountIf(f func(string) bool, a []string) int {
	count := 0
	for _, s := range a {
		if f(s) {
			count++
		}
	}
	return count
}
