package piscine

func Index(s string, toFind string) int {
	if toFind == "" {
		return 0
	}

	lenS := len(s)
	lenFind := len(toFind)

	if lenFind > lenS {
		return -1
	}

	for i := 0; i <= lenS-lenFind; i++ {
		match := true
		for j := 0; j < lenFind; j++ {
			if s[i+j] != toFind[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
