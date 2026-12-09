package piscine

func Capitalize(s string) string {
	runes := []rune(s)
	length := len(runes)
	isNewWord := true

	for i := 0; i < length; i++ {
		if isAlphanumeric(runes[i]) {
			if isNewWord {
				// Capitalize the first letter of a new word
				if runes[i] >= 'a' && runes[i] <= 'z' {
					runes[i] = runes[i] - 32
				}
				isNewWord = false
			} else {
				// Lowercase the rest of the word
				if runes[i] >= 'A' && runes[i] <= 'Z' {
					runes[i] = runes[i] + 32
				}
			}
		} else {
			isNewWord = true
		}
	}

	return string(runes)
}

func isAlphanumeric(r rune) bool {
	if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
		return true
	}
	return false
}
