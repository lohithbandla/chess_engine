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

// placeholders for check logic (optional)
func isKingInCheck(board [8][8]string, color string) bool {
	return false
}

func isCheckmate(board [8][8]string, color string) bool {
	return false
}
