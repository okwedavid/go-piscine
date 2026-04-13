package piscine

func PodiumPosition(podium [][]string) [][]string {
	length := len(podium)

	// We only need to go halfway through the list
	// because we are swapping the front with the back!
	for i := 0; i < length/2; i++ {
		// Calculate the "mirror" spot at the end of the list
		j := length - 1 - i

		// Swap the items at position i and position j
		podium[i], podium[j] = podium[j], podium[i]
	}

	return podium
}
