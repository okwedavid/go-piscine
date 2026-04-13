package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	if pos < 0 || l == nil {
		return nil
	}

	current := l
	for i := 0; i < pos; i++ {
		if current.Next == nil {
			return nil
		}
		current = current.Next
	}

	return current
}
