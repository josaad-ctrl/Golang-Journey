package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get the program name from os.Args[0]
	programPath := os.Args[0]

	// Extract just the filename from the path
	programName := ""
	for i := len(programPath) - 1; i >= 0; i-- {
		if programPath[i] == '/' {
			programName = programPath[i+1:]
			break
		}
	}

	// If no '/' was found, use the entire path
	if programName == "" {
		programName = programPath
	}

	// Print each character of the program name
	for _, char := range programName {
		z01.PrintRune(char)
	}
	z01.PrintRune('\n')
}
