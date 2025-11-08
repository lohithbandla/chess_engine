package main

func isLegalMove(board [8][8]string, from, to, color string) bool {
	fromRow, fromCol := parsePosition(from)
	toRow, toCol := parsePosition(to)

	// ✅ boundary safety
	if fromRow < 0 || fromRow >= 8 || fromCol < 0 || fromCol >= 8 ||
		toRow < 0 || toRow >= 8 || toCol < 0 || toCol >= 8 {
		return false
	}

	piece := board[fromRow][fromCol]
	switch piece {
	case "P":
		return isLegalPawnMove(board, fromRow, fromCol, toRow, toCol, "white")
	case "p":
		return isLegalPawnMove(board, fromRow, fromCol, toRow, toCol, "black")
	case "R":
		return isLegalRookMove(board, fromRow, fromCol, toRow, toCol, "white")
	case "r":
		return isLegalRookMove(board, fromRow, fromCol, toRow, toCol, "black")
	case "B":
		return isLegalBishopMove(board, fromRow, fromCol, toRow, toCol, "white")
	case "b":
		return isLegalBishopMove(board, fromRow, fromCol, toRow, toCol, "black")
	case "N":
		return isLegalKnightMove(board, fromRow, fromCol, toRow, toCol, "white")
	case "n":
		return isLegalKnightMove(board, fromRow, fromCol, toRow, toCol, "black")
	case "Q":
		return isLegalQueenMove(board, fromRow, fromCol, toRow, toCol, "white")
	case "q":
		return isLegalQueenMove(board, fromRow, fromCol, toRow, toCol, "black")
	case "K":
		return isLegalKingMove(board, fromRow, fromCol, toRow, toCol, "white")
	case "k":
		return isLegalKingMove(board, fromRow, fromCol, toRow, toCol, "black")
	default:
		return false
	}
}

// ---------------- Pawn ----------------
func isLegalPawnMove(board [8][8]string, fromRow, fromCol, toRow, toCol int, color string) bool {
	if toRow < 0 || toRow >= 8 || toCol < 0 || toCol >= 8 {
		return false
	}

	if color == "white" {
		if toCol == fromCol && toRow == fromRow-1 && board[toRow][toCol] == "." {
			return true
		}
		if fromRow == 6 && toCol == fromCol && toRow == fromRow-2 &&
			board[fromRow-1][fromCol] == "." && board[toRow][toCol] == "." {
			return true
		}
		if toRow == fromRow-1 && (toCol == fromCol+1 || toCol == fromCol-1) {
			target := board[toRow][toCol]
			if target != "." && (target >= "a" && target <= "z") {
				return true
			}
		}
	}

	if color == "black" {
		if toCol == fromCol && toRow == fromRow+1 && board[toRow][toCol] == "." {
			return true
		}
		if fromRow == 1 && toCol == fromCol && toRow == fromRow+2 &&
			board[fromRow+1][fromCol] == "." && board[toRow][toCol] == "." {
			return true
		}
		if toRow == fromRow+1 && (toCol == fromCol+1 || toCol == fromCol-1) {
			target := board[toRow][toCol]
			if target != "." && (target >= "A" && target <= "Z") {
				return true
			}
		}
	}

	return false
}

// ---------------- Rook ----------------
func isLegalRookMove(board [8][8]string, fromRow, fromCol, toRow, toCol int, color string) bool {
	if fromRow != toRow && fromCol != toCol {
		return false
	}

	if fromCol == toCol {
		step := 1
		if toRow < fromRow {
			step = -1
		}
		for r := fromRow + step; r != toRow; r += step {
			if r < 0 || r >= 8 {
				return false
			}
			if board[r][fromCol] != "." {
				return false
			}
		}
	}

	if fromRow == toRow {
		step := 1
		if toCol < fromCol {
			step = -1
		}
		for c := fromCol + step; c != toCol; c += step {
			if c < 0 || c >= 8 {
				return false
			}
			if board[fromRow][c] != "." {
				return false
			}
		}
	}

	dest := board[toRow][toCol]
	if color == "white" && (dest >= "A" && dest <= "Z") {
		return false
	}
	if color == "black" && (dest >= "a" && dest <= "z") {
		return false
	}

	return true
}

// ---------------- Bishop ----------------
func isLegalBishopMove(board [8][8]string, fromRow, fromCol, toRow, toCol int, color string) bool {
	if abs(fromRow-toRow) != abs(fromCol-toCol) {
		return false
	}

	rowStep := 1
	if toRow < fromRow {
		rowStep = -1
	}
	colStep := 1
	if toCol < fromCol {
		colStep = -1
	}

	r, c := fromRow+rowStep, fromCol+colStep
	for r != toRow && c != toCol {
		if r < 0 || r >= 8 || c < 0 || c >= 8 {
			return false
		}
		if board[r][c] != "." {
			return false
		}
		r += rowStep
		c += colStep
	}

	if toRow < 0 || toRow >= 8 || toCol < 0 || toCol >= 8 {
		return false
	}

	dest := board[toRow][toCol]
	if color == "white" && (dest >= "A" && dest <= "Z") {
		return false
	}
	if color == "black" && (dest >= "a" && dest <= "z") {
		return false
	}

	return true
}

// ---------------- Knight ----------------
func isLegalKnightMove(board [8][8]string, fromRow, fromCol, toRow, toCol int, color string) bool {
	if toRow < 0 || toRow >= 8 || toCol < 0 || toCol >= 8 {
		return false
	}
	if !((abs(fromRow-toRow) == 2 && abs(fromCol-toCol) == 1) ||
		(abs(fromRow-toRow) == 1 && abs(fromCol-toCol) == 2)) {
		return false
	}

	dest := board[toRow][toCol]
	if color == "white" && (dest >= "A" && dest <= "Z") {
		return false
	}
	if color == "black" && (dest >= "a" && dest <= "z") {
		return false
	}

	return true
}

// ---------------- Queen ----------------
func isLegalQueenMove(board [8][8]string, fromRow, fromCol, toRow, toCol int, color string) bool {
	return isLegalRookMove(board, fromRow, fromCol, toRow, toCol, color) ||
		isLegalBishopMove(board, fromRow, fromCol, toRow, toCol, color)
}

// ---------------- King ----------------
func isLegalKingMove(board [8][8]string, fromRow, fromCol, toRow, toCol int, color string) bool {
	if toRow < 0 || toRow >= 8 || toCol < 0 || toCol >= 8 {
		return false
	}
	if abs(fromRow-toRow) <= 1 && abs(fromCol-toCol) <= 1 {
		dest := board[toRow][toCol]
		if color == "white" && (dest >= "A" && dest <= "Z") {
			return false
		}
		if color == "black" && (dest >= "a" && dest <= "z") {
			return false
		}
		return true
	}
	return false
}
