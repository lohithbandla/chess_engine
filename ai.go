package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"
)

// simple piece values (same as before)
var pieceValue = map[string]int{
	"P": 1, "N": 3, "B": 3, "R": 5, "Q": 9, "K": 100,
	"p": -1, "n": -3, "b": -3, "r": -5, "q": -9, "k": -100,
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

// --- Evaluation (same simple material eval) ---
func evaluateBoard(board [8][8]string) int {
	score := 0
	for i := 0; i < 8; i++ {
		for j := 0; j < 8; j++ {
			p := board[i][j]
			if v, ok := pieceValue[p]; ok {
				score += v
			}
		}
	}
	return score
}

// --- Generate all legal moves (reuse your isLegalMove) ---
func generateAllMoves(board [8][8]string, player string) [][2]string {
	moves := [][2]string{}
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			p := board[r][c]
			if p == "." {
				continue
			}
			if player == "white" && !(p >= "A" && p <= "Z") {
				continue
			}
			if player == "black" && !(p >= "a" && p <= "z") {
				continue
			}
			from := fmtPos(c, r)
			for tr := 0; tr < 8; tr++ {
				for tc := 0; tc < 8; tc++ {
					to := fmtPos(tc, tr)
					if !isLegalMove(board, from, to, player) {
						continue
					}
					copyBoard := board
					movePieceSimple(&copyBoard, from, to)
					if isKingInCheck(copyBoard, player) {
						continue
					}
					moves = append(moves, [2]string{from, to})
				}
			}
		}
	}
	return moves
}

// small helper to format square
func fmtPos(col, row int) string {
	return fmt.Sprintf("%c%d", 'a'+col, 8-row)
}

// --- light-weight move for AI (doesn't update flags) ---
func movePieceSimple(board *[8][8]string, from, to string) {
	fromCol := int(from[0] - 'a')
	fromRow := 8 - int(from[1]-'0')
	toCol := int(to[0] - 'a')
	toRow := 8 - int(to[1]-'0')
	board[toRow][toCol] = board[fromRow][fromCol]
	board[fromRow][fromCol] = "."
}

// --- Move ordering: prefer captures (simple heuristic) ---
func moveScore(board [8][8]string, mv [2]string) int {
	// higher if move captures a piece of higher value
	toCol := int(mv[1][0] - 'a')
	toRow := 8 - int(mv[1][1]-'0')
	captured := board[toRow][toCol]
	if captured == "." {
		return 0
	}
	// use absolute piece value
	if v, ok := pieceValue[captured]; ok {
		return int(math.Abs(float64(v))) * 100
	}
	return 0
}

// --- Alpha-beta minimax with ordering ---
func alphabeta(board [8][8]string, depth int, alpha, beta int, maximizing bool) int {
	if depth == 0 {
		return evaluateBoard(board)
	}

	player := "white"
	if !maximizing {
		player = "black"
	}

	moves := generateAllMoves(board, player)
	if len(moves) == 0 {
		return evaluateBoard(board)
	}

	// order moves: captures first (descending)
	sort.Slice(moves, func(i, j int) bool {
		return moveScore(board, moves[i]) > moveScore(board, moves[j])
	})

	if maximizing {
		value := -99999
		for _, mv := range moves {
			copyBoard := board
			movePieceSimple(&copyBoard, mv[0], mv[1])
			score := alphabeta(copyBoard, depth-1, alpha, beta, false)
			if score > value {
				value = score
			}
			if value > alpha {
				alpha = value
			}
			if alpha >= beta {
				break // beta cutoff
			}
		}
		return value
	} else {
		value := 99999
		for _, mv := range moves {
			copyBoard := board
			movePieceSimple(&copyBoard, mv[0], mv[1])
			score := alphabeta(copyBoard, depth-1, alpha, beta, true)
			if score < value {
				value = score
			}
			if value < beta {
				beta = value
			}
			if alpha >= beta {
				break // alpha cutoff
			}
		}
		return value
	}
}

// --- Public: getBestMove with slight randomness on ties ---
func getBestMove(board [8][8]string, depth int, player string) (string, string) {
	moves := generateAllMoves(board, player)
	if len(moves) == 0 {
		return "", ""
	}

	// order moves (captures likely better)
	sort.Slice(moves, func(i, j int) bool {
		return moveScore(board, moves[i]) > moveScore(board, moves[j])
	})

	bestScore := -99999
	if player == "black" {
		bestScore = 99999
	}

	candidates := [][2]string{}

	for _, mv := range moves {
		copyBoard := board
		movePieceSimple(&copyBoard, mv[0], mv[1])

		score := alphabeta(copyBoard, depth-1, -99999, 99999, player == "black") // if player is black, next node is maximizing? we keep maximizing=true for white
		// Note: our evaluation is positive=white good, negative=black good
		// so when black is to move we treat lower eval as better for black. The code below handles tie/randomness.

		if player == "white" {
			if score > bestScore {
				bestScore = score
				candidates = [][2]string{mv}
			} else if score == bestScore {
				candidates = append(candidates, mv)
			}
		} else { // black: choose smallest eval (more negative)
			if score < bestScore {
				bestScore = score
				candidates = [][2]string{mv}
			} else if score == bestScore {
				candidates = append(candidates, mv)
			}
		}
	}

	// Random tie-breaker so AI isn't deterministic
	chosen := candidates[rand.Intn(len(candidates))]
	return chosen[0], chosen[1]
}