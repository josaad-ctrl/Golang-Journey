package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get arguments (excluding program name)
	args := os.Args[1:]

	// Iterate through arguments in reverse order
	for i := len(args) - 1; i >= 0; i-- {
		// Print each character of the argument
		for _, char := range args[i] {
			z01.PrintRune(char)
		}
		// Print newline after each argument
		z01.PrintRune('\n')
	}
}
