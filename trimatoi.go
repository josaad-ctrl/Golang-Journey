package piscine

func TrimAtoi(s string) int {
	sign := 1
	num := 0
	foundNumber := false

	for _, r := range s {
		if r == '-' && !foundNumber {
			sign = -1
		}
		if r >= '0' && r <= '9' {
			foundNumber = true
			num = num*10 + int(r-'0')
		}
	}

	return num * sign
}
