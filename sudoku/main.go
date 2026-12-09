package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}
	var board [9][9]rune
	for i, arg := range os.Args[1:] {
		if len(arg) != 9 {
			fmt.Println("Error")
			return
		}
		for j, ch := range arg {
			if ch != '.' && (ch < '1' || ch > '9') {
				fmt.Println("Error")
				return
			}
			board[i][j] = ch
		}
	}
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if board[i][j] != '.' {
				ch := board[i][j]
				board[i][j] = '.'
				if !canPlace(&board, i, j, ch) {
					fmt.Println("Error")
					return
				}
				board[i][j] = ch
			}
		}
	}

	var answer [9][9]rune
	count := 0
	solve(&board, &answer, &count)

	if count != 1 {
		fmt.Println("Error")
	} else {
		for i := 0; i < 9; i++ {
			for j := 0; j < 9; j++ {
				fmt.Printf("%c", answer[i][j]) // FIX: Print from 'answer', not 'board'
				if j < 8 {
					fmt.Print(" ")
				}
			}
			fmt.Println()
		}
	}
}

func canPlace(b *[9][9]rune, r, c int, ch rune) bool {
	for i := 0; i < 9; i++ {
		if b[r][i] == ch || b[i][c] == ch || b[r/3*3+i/3][c/3*3+i%3] == ch {
			return false
		}
	}
	return true
}

func solve(b *[9][9]rune, ans *[9][9]rune, count *int) {
	if *count > 1 {
		return
	}
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if b[i][j] == '.' {
				for ch := '1'; ch <= '9'; ch++ {
					if canPlace(b, i, j, ch) {
						b[i][j] = ch
						solve(b, ans, count)
						b[i][j] = '.'
					}
				}
				return
			}
		}
	}
	*count++
	*ans = *b
}
