package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	// Create our menu items using the 'food' blueprint
	burger := food{preptime: 15}
	chips := food{preptime: 10}
	nuggets := food{preptime: 12}

	// Check which item was ordered and return its time
	if order == "burger" {
		return burger.preptime
	} else if order == "chips" {
		return chips.preptime
	} else if order == "nuggets" {
		return nuggets.preptime
	}

	// If the order isn't on our menu, we return 404
	return 404
}
