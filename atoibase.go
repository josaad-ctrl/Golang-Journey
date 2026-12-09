package piscine

func AtoiBase(s string, base string) int {
	if !isValidBase(base) {
		return 0
	}

	baseLen := len(base)
	result := 0

	for _, ch := range s {
		index := indexOf(ch, base)
		if index == -1 {
			return 0
		}
		result = result*baseLen + index
	}

	return result
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	for i, ch1 := range base {
		if ch1 == '+' || ch1 == '-' {
			return false
		}
		for j := i + 1; j < len(base); j++ {
			if ch1 == rune(base[j]) {
				return false
			}
		}
	}

	return true
}

func indexOf(ch rune, base string) int {
	for i, b := range base {
		if b == ch {
			return i
		}
	}
	return -1
}
