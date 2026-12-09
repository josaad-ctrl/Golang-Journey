package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	var digits []int

	// Extract digits
	for n > 0 {
		digits = append(digits, n%10)
		n = n / 10
	}

	// Sort digits (simple bubble sort)
	for i := 0; i < len(digits)-1; i++ {
		for j := 0; j < len(digits)-i-1; j++ {
			if digits[j] > digits[j+1] {
				digits[j], digits[j+1] = digits[j+1], digits[j]
			}
		}
	}

	// Print sorted digits
	for _, d := range digits {
		z01.PrintRune(rune(d + '0'))
	}
}
