package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	var mainStr string
	var insertStr string
	var order bool

	// Process all arguments
	for i := 0; i < len(args); i++ {
		arg := args[i]

		if len(arg) > 9 && arg[:9] == "--insert=" {
			insertStr = arg[9:]
		} else if len(arg) > 3 && arg[:3] == "-i=" {
			insertStr = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else if mainStr == "" {
			// This is the main string (first non-flag argument)
			mainStr = arg
		}
	}

	// Apply insert operation
	result := mainStr
	if insertStr != "" {
		result = mainStr + insertStr
	}

	// Apply order operation
	if order {
		result = sortString(result)
	}

	// Print the result
	for _, char := range result {
		z01.PrintRune(char)
	}
	if result != "" {
		z01.PrintRune('\n')
	}
}

func printHelp() {
	helpLines := []string{
		"--insert",
		"  -i",
		"\t This flag inserts the string into the string passed as argument.",
		"--order",
		"  -o",
		"\t This flag will behave like a boolean, if it is called it will order the argument.",
	}

	for _, line := range helpLines {
		for _, char := range line {
			z01.PrintRune(char)
		}
		z01.PrintRune('\n')
	}
}

func sortString(s string) string {
	if s == "" {
		return s
	}

	runes := []rune(s)
	// Simple bubble sort
	for i := 0; i < len(runes)-1; i++ {
		for j := 0; j < len(runes)-i-1; j++ {
			if runes[j] > runes[j+1] {
				runes[j], runes[j+1] = runes[j+1], runes[j]
			}
		}
	}
	return string(runes)
}
