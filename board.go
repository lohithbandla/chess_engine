package main

import (
	"bufio"
	"fmt"
	"os"
)

func initBoard(board *[8][8]string) {
	board[0] = [8]string{"r", "n", "b", "q", "k", "b", "n", "r"}
	board[1] = [8]string{"p", "p", "p", "p", "p", "p", "p", "p"}
	board[6] = [8]string{"P", "P", "P", "P", "P", "P", "P", "P"}
	board[7] = [8]string{"R", "N", "B", "Q", "K", "B", "N", "R"}

	for i := 2; i <= 5; i++ {
		for j := 0; j < 8; j++ {
			board[i][j] = "."
		}
	}
}

func printBoard(board [8][8]string) {
	fmt.Println("\n   a b c d e f g h")
	for i := 0; i < 8; i++ {
		fmt.Print(8-i, "  ")
		for j := 0; j < 8; j++ {
			fmt.Print(board[i][j], " ")
		}
		fmt.Println()
	}
	fmt.Println()
}

func readMove() (string, string) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter move (e.g. e2 e4 or castle left/right): ")
	var word1, word2 string
	fmt.Fscan(reader, &word1, &word2)
	if word1 == "castle" && (word2 == "left" || word2 == "right") {
		return "castle", word2
	}
	return word1, word2
}
