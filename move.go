package main

import "fmt"

func movePiece(board *[8][8]string, from, to string,
	whiteKingMoved, blackKingMoved *bool,
	whiteRookLeftMoved, whiteRookRightMoved, blackRookLeftMoved, blackRookRightMoved *bool) {

	fromRow, fromCol := parsePosition(from)
	toRow, toCol := parsePosition(to)
	piece := board[fromRow][fromCol]

	if piece == "." {
		fmt.Println("No piece at source square!")
		return
	}

	switch piece {
	case "K":
		*whiteKingMoved = true
	case "k":
		*blackKingMoved = true
	case "R":
		if fromRow == 7 && fromCol == 0 {
			*whiteRookLeftMoved = true
		} else if fromRow == 7 && fromCol == 7 {
			*whiteRookRightMoved = true
		}
	case "r":
		if fromRow == 0 && fromCol == 0 {
			*blackRookLeftMoved = true
		} else if fromRow == 0 && fromCol == 7 {
			*blackRookRightMoved = true
		}
	}

	board[toRow][toCol] = piece
	board[fromRow][fromCol] = "."

	if piece == "P" && toRow == 0 {
		fmt.Println("White pawn promoted to Queen!")
		board[toRow][toCol] = "Q"
	}
	if piece == "p" && toRow == 7 {
		fmt.Println("Black pawn promoted to Queen!")
		board[toRow][toCol] = "q"
	}
}

func parsePosition(pos string) (int, int) {
	col := int(pos[0] - 'a')
	row := 8 - int(pos[1]-'0')
	return row, col
}
