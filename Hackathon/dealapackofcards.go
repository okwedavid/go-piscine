package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	playerNum := 1
	// We jump through the deck 4 times (for 4 players)
	for i := 0; i < 12; i += 3 {
		// Print "Player X: " followed by the 3 cards at indices i, i+1, i+2
		fmt.Printf("Player %d: %d, %d, %d\n", playerNum, deck[i], deck[i+1], deck[i+2])
		playerNum++
	}
}
