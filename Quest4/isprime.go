package piscine

func IsPrime(nb int) bool {
	// 1. Handle numbers less than 2 (per instructions, 1 and negatives are not prime)
	if nb <= 1 {
		return false
	}

	// 2. 2 is the only even prime number
	if nb == 2 {
		return true
	}

	// 3. Eliminate all other even numbers immediately
	if nb%2 == 0 {
		return false
	}

	// 4. Optimized loop: check only odd numbers up to the square root
	// Using i * i <= nb avoids using the math library
	for i := 3; i*i <= nb; i += 2 {
		if nb%i == 0 {
			return false
		}
	}

	return true
}
