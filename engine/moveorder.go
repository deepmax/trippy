package engine

import (
	"sort"
)

// ScoredMove pairs a move with its ordering score
type ScoredMove struct {
	move  Move
	score Score
}

type ScoredMoveList []ScoredMove

func (s ScoredMoveList) Len() int           { return len(s) }
func (s ScoredMoveList) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }
func (s ScoredMoveList) Less(i, j int) bool { return s[i].score > s[j].score }

// KillerMoves stores killer moves per ply
var KillerMoves [MAX_DEPTH][2]Move

// HistoryHeuristic for history-based move ordering
var HistoryHeuristic [2][64][64]int32

// AddKillerMove adds a quiet move that caused a beta cutoff
func AddKillerMove(move Move, ply int) {
	if move.IsCapture() || move.IsPromotion() {
		return
	}
	if ply >= MAX_DEPTH {
		return
	}
	// Don't add if it's already killer[0]
	if MoveEquals(KillerMoves[ply][0], move) {
		return
	}
	KillerMoves[ply][1] = KillerMoves[ply][0]
	KillerMoves[ply][0] = move
}

// UpdateHistory updates history heuristic for a move
func UpdateHistory(move Move, side Color, depth int) {
	if move.IsCapture() || move.IsPromotion() {
		return
	}
	idx := 0
	if side == BLACK {
		idx = 1
	}
	bonus := int32(depth * depth)
	HistoryHeuristic[idx][move.from][move.to] += bonus
	// Prevent overflow
	if HistoryHeuristic[idx][move.from][move.to] > 10000 {
		// Age history table
		for i := range HistoryHeuristic {
			for j := range HistoryHeuristic[i] {
				for k := range HistoryHeuristic[i][j] {
					HistoryHeuristic[i][j][k] /= 2
				}
			}
		}
	}
}

// ClearKillers clears killer moves (call at start of search)
func ClearKillers() {
	for i := range KillerMoves {
		KillerMoves[i][0] = NullMove
		KillerMoves[i][1] = NullMove
	}
}

// ClearHistory clears history heuristic table
func ClearHistory() {
	for i := range HistoryHeuristic {
		for j := range HistoryHeuristic[i] {
			for k := range HistoryHeuristic[i][j] {
				HistoryHeuristic[i][j][k] = 0
			}
		}
	}
}

// OrderMoves orders moves using MVV-LVA and killer heuristics
func (board *Board) OrderMoves(moves []Move, ply int, ttMove Move) []Move {
	scored := make(ScoredMoveList, len(moves))

	sideIdx := 0
	if board.turn == BLACK {
		sideIdx = 1
	}

	for i, move := range moves {
		score := Score(0)

		// TT move gets highest priority
		if ttMove.flag != NO_MOVE && MoveEquals(move, ttMove) {
			score += 1000000
		} else if move.IsCapture() {
			// MVV-LVA: prioritize capturing valuable pieces with less valuable pieces
			victim := move.captured.Value()
			attacker := board.Piece(move.from).Value()
			score += 100000 + victim*10 - attacker
		} else if move.IsPromotion() {
			score += 90000 + move.promoted.Value()
		} else if ply < MAX_DEPTH && MoveEquals(move, KillerMoves[ply][0]) {
			score += 80000
		} else if ply < MAX_DEPTH && MoveEquals(move, KillerMoves[ply][1]) {
			score += 70000
		} else {
			// History heuristic for quiet moves
			score += Score(HistoryHeuristic[sideIdx][move.from][move.to])
		}

		scored[i] = ScoredMove{move, score}
	}

	sort.Sort(scored)

	result := make([]Move, len(moves))
	for i, sm := range scored {
		result[i] = sm.move
	}

	return result
}

// OrderCaptures orders capture moves using MVV-LVA
func (board *Board) OrderCaptures(moves []Move) []Move {
	scored := make(ScoredMoveList, len(moves))

	for i, move := range moves {
		// MVV-LVA scoring
		victim := move.captured.Value()
		attacker := board.Piece(move.from).Value()
		score := victim*10 - attacker

		// Promotion bonus
		if move.IsPromotion() {
			score += move.promoted.Value()
		}

		scored[i] = ScoredMove{move, score}
	}

	sort.Sort(scored)

	result := make([]Move, len(moves))
	for i, sm := range scored {
		result[i] = sm.move
	}

	return result
}
