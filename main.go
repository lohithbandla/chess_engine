package main

import (
	"fmt"
)

func main() {
	var board [8][8]string
	initBoard(&board)

	var (
		whiteKingMoved, blackKingMoved          bool
		whiteRookLeftMoved, whiteRookRightMoved bool
		blackRookLeftMoved, blackRookRightMoved bool
	)

	player := "white"

	for {
		printBoard(board)
		fmt.Println("Turn:", player)

		if player == "black" {
			fmt.Println("AI thinking...")
			from, to := getBestMove(board, 3, player)
			fmt.Println("AI moves:", from, "->", to)
			movePiece(&board, from, to,
				&whiteKingMoved, &blackKingMoved,
				&whiteRookLeftMoved, &whiteRookRightMoved,
				&blackRookLeftMoved, &blackRookRightMoved)
			player = "white"
			continue
		}

		// human move
		fmt.Print("Enter move (e.g. e2 e4 or castle left/right): ")
		var from, to string
		_, err := fmt.Scan(&from, &to)
		if err != nil {
			fmt.Println("Input error:", err)
			break
		}

		if from == "exit" {
			fmt.Println("Game ended.")
			break
		}

		if from == "castle" {
			if handleCastling(&board, player, to,
				&whiteKingMoved, &blackKingMoved,
				&whiteRookLeftMoved, &whiteRookRightMoved,
				&blackRookLeftMoved, &blackRookRightMoved) {
				player = oppositeColor(player)
			} else {
				fmt.Println("Illegal castling!")
			}
			continue
		}

		if !isLegalMove(board, from, to, player) {
			fmt.Println("Illegal move! Try again.")
			continue
		}

		copyBoard := board
		movePiece(&copyBoard, from, to,
			&whiteKingMoved, &blackKingMoved,
			&whiteRookLeftMoved, &whiteRookRightMoved,
			&blackRookLeftMoved, &blackRookRightMoved)

		if isKingInCheck(copyBoard, player) {
			fmt.Println("You can’t move into check! Try again.")
			continue
		}

		movePiece(&board, from, to,
			&whiteKingMoved, &blackKingMoved,
			&whiteRookLeftMoved, &whiteRookRightMoved,
			&blackRookLeftMoved, &blackRookRightMoved)

		opponent := oppositeColor(player)
		if isKingInCheck(board, opponent) {
			fmt.Println("Check!")
		}

		if isCheckmate(board, opponent) {
			fmt.Println("Checkmate! " + player + " wins!")
			break
		}

		player = oppositeColor(player)
	}

}
