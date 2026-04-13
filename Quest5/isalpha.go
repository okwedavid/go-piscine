package piscine

func IsAlpha(s string) bool {
	if len(s) == 0 {
		return true
	}

	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')) {
			return false
		}
	}

	return true
}
