package main

func handleCastling(board *[8][8]string, color, side string,
	whiteKingMoved, blackKingMoved *bool,
	whiteRookLeftMoved, whiteRookRightMoved, blackRookLeftMoved, blackRookRightMoved *bool) bool {

	if color == "white" {
		if *whiteKingMoved {
			return false
		}
		if side == "left" && !*whiteRookLeftMoved {
			if board[7][1] == "." && board[7][2] == "." && board[7][3] == "." {
				board[7][2], board[7][3], board[7][4], board[7][0] = "K", "R", ".", "."
				*whiteKingMoved, *whiteRookLeftMoved = true, true
				return true
			}
		} else if side == "right" && !*whiteRookRightMoved {
			if board[7][5] == "." && board[7][6] == "." {
				board[7][6], board[7][5], board[7][4], board[7][7] = "K", "R", ".", "."
				*whiteKingMoved, *whiteRookRightMoved = true, true
				return true
			}
		}
	}

	if color == "black" {
		if *blackKingMoved {
			return false
		}
		if side == "left" && !*blackRookLeftMoved {
			if board[0][1] == "." && board[0][2] == "." && board[0][3] == "." {
				board[0][2], board[0][3], board[0][4], board[0][0] = "k", "r", ".", "."
				*blackKingMoved, *blackRookLeftMoved = true, true
				return true
			}
		} else if side == "right" && !*blackRookRightMoved {
			if board[0][5] == "." && board[0][6] == "." {
				board[0][6], board[0][5], board[0][4], board[0][7] = "k", "r", ".", "."
				*blackKingMoved, *blackRookRightMoved = true, true
				return true
			}
		}
	}

	return false
}

// findKing returns the row, col of the king of the given color.
func findKing(board [8][8]string, color string) (int, int) {
	king := "K"
	if color == "black" {
		king = "k"
	}
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			if board[r][c] == king {
				return r, c
			}
		}
	}
	return -1, -1
}

// isKingInCheck returns true if the given color's king is currently
// attacked by any opposing piece.
func isKingInCheck(board [8][8]string, color string) bool {
	kingRow, kingCol := findKing(board, color)
	if kingRow == -1 {
		return false
	}
	kingSquare := posToString(kingRow, kingCol)
	opponent := oppositeColor(color)

	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			p := board[r][c]
			if p == "." {
				continue
			}
			isOpponentPiece := (opponent == "white" && p >= "A" && p <= "Z") ||
				(opponent == "black" && p >= "a" && p <= "z")
			if !isOpponentPiece {
				continue
			}
			from := posToString(r, c)
			if isLegalMove(board, from, kingSquare, opponent) {
				return true
			}
		}
	}
	return false
}

// hasAnyLegalMove returns true if color has at least one legal move that
// does not leave (or place) their own king in check.
func hasAnyLegalMove(board [8][8]string, color string) bool {
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			p := board[r][c]
			if p == "." {
				continue
			}
			isOwnPiece := (color == "white" && p >= "A" && p <= "Z") ||
				(color == "black" && p >= "a" && p <= "z")
			if !isOwnPiece {
				continue
			}
			from := posToString(r, c)
			for tr := 0; tr < 8; tr++ {
				for tc := 0; tc < 8; tc++ {
					to := posToString(tr, tc)
					if !isLegalMove(board, from, to, color) {
						continue
					}
					copyBoard := board
					movePieceSimple(&copyBoard, from, to)
					if !isKingInCheck(copyBoard, color) {
						return true
					}
				}
			}
		}
	}
	return false
}

// isCheckmate returns true if color is in check and has no legal move
// that escapes it.
func isCheckmate(board [8][8]string, color string) bool {
	if !isKingInCheck(board, color) {
		return false
	}
	return !hasAnyLegalMove(board, color)
}

// isStalemate returns true if color is NOT in check but has no legal move.
func isStalemate(board [8][8]string, color string) bool {
	if isKingInCheck(board, color) {
		return false
	}
	return !hasAnyLegalMove(board, color)
}