package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		return
	}

	upperCase := false
	startIndex := 0

	// Check for --upper flag
	if args[0] == "--upper" {
		upperCase = true
		startIndex = 1
	}

	// Process each argument
	for i := startIndex; i < len(args); i++ {
		num := 0
		valid := true

		// Convert string to integer manually
		for _, char := range args[i] {
			if char < '0' || char > '9' {
				valid = false
				break
			}
			num = num*10 + int(char-'0')
		}

		// Check if number is valid (1-26)
		if valid && num >= 1 && num <= 26 {
			if upperCase {
				z01.PrintRune(rune('A' + num - 1))
			} else {
				z01.PrintRune(rune('a' + num - 1))
			}
		} else {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
