package piscine

func FindNextPrime(nb int) int {
	// If nb is less than 2, the first prime is 2
	if nb <= 2 {
		return 2
	}

	// Loop until a prime number is found
	for !IsPrime(nb) {
		nb++
	}
	return nb
}
