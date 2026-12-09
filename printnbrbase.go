package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBasePrint(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)

	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	// Handle negative numbers safely
	if nbr < 0 {
		z01.PrintRune('-')
		if nbr == -9223372036854775808 {
			printBasePos(uint64(9223372036854775808), base, baseLen)
			return
		}
		nbr = -nbr
	}

	printBase(nbr, base, baseLen)
}

func printBase(n int, base string, baseLen int) {
	if n >= baseLen {
		printBase(n/baseLen, base, baseLen)
	}
	z01.PrintRune(rune(base[n%baseLen]))
}

func printBasePos(n uint64, base string, baseLen int) {
	if n >= uint64(baseLen) {
		printBasePos(n/uint64(baseLen), base, baseLen)
	}
	z01.PrintRune(rune(base[n%uint64(baseLen)]))
}

func isValidBasePrint(base string) bool {
	if len(base) < 2 {
		return false
	}
	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return false
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return false
			}
		}
	}
	return true
}
