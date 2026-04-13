package piscine

func LastRune(s string) rune {
	r := []rune(s)
	n := len(r)
	return r[n-1]
}
