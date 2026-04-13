package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	Slicelen := max - min
	answer := make([]int, Slicelen)
	var a int
	a = min
	for i := 0; i < Slicelen; i++ {
		answer[i] = a
		a++
	}
	return answer
}
