package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get arguments (excluding program name)
	args := os.Args[1:]

	// Simple bubble sort for ASCII order
	for i := 0; i < len(args)-1; i++ {
		for j := 0; j < len(args)-i-1; j++ {
			// Compare strings (ASCII comparison is built-in)
			if args[j] > args[j+1] {
				// Swap if out of order
				args[j], args[j+1] = args[j+1], args[j]
			}
		}
	}

	// Print sorted arguments
	for _, arg := range args {
		for _, char := range arg {
			z01.PrintRune(char)
		}
		z01.PrintRune('\n')
	}
}
