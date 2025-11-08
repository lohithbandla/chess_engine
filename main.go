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

		from, to := readMove()

		if from == "castle" {
			if handleCastling(&board, player, to,
				&whiteKingMoved, &blackKingMoved,
				&whiteRookLeftMoved, &whiteRookRightMoved,
				&blackRookLeftMoved, &blackRookRightMoved) {

				if isKingInCheck(board, player) {
					fmt.Println("You’re in check! Illegal castling.")
					continue
				}
				player = oppositeColor(player)
				continue
			}
			fmt.Println("Illegal castling!")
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
