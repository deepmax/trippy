package engine

import (
	"time"
)

const MAX_DEPTH = 64
const QUIESCE = true

var ComputedNodes int64 = 0
var CurrentIteration = 1

// Global history stack to avoid per-node allocation
var SearchHistoryStack [MAX_DEPTH + 200]uint64
var SearchHistoryLen int

// PushSearchHistory adds a hash to the search history
func PushSearchHistory(hash uint64) {
	SearchHistoryStack[SearchHistoryLen] = hash
	SearchHistoryLen++
}

// PopSearchHistory removes the last hash from search history
func PopSearchHistory() {
	if SearchHistoryLen > 0 {
		SearchHistoryLen--
	}
}

// IsDrawByRepetitionSearch checks for repetition using the global stack
func IsDrawByRepetitionSearch(hash uint64) bool {
	count := 0
	for i := 0; i < SearchHistoryLen; i++ {
		if SearchHistoryStack[i] == hash {
			count++
			if count >= 2 {
				return true
			}
		}
	}
	return false
}

// Search is the alpha-beta search using make/unmake
func (board *Board) Search(alpha Score, beta Score, depth int, ply int, isPV bool) Score {
	// Check for abort
	if Abort {
		return 0
	}

	// Check for draw by repetition
	hash := board.GetHash()
	if IsDrawByRepetitionSearch(hash) {
		return STALEMATE_SCORE
	}

	// Quiescence search when depth is exhausted
	if depth <= 0 {
		if QUIESCE {
			return board.Quiesce(alpha, beta)
		}
		ComputedNodes++
		return board.Eval()
	}

	ComputedNodes++

	// Probe transposition table
	var ttMove Move = NullMove
	if entry, ok := TransTableProbe(hash, alpha, beta, depth); ok {
		if entry.Score >= MATE_SCORE || entry.Score <= -MATE_SCORE {
			scoreDiff := Score(depth - int(entry.Depth))
			return entry.Score + scoreDiff*Sign(entry.Score)
		}
		return entry.Score
	} else if entry != nil {
		// Get TT move for move ordering even if score wasn't usable
		ttMove = entry.Best
	}

	// Generate pseudo-legal moves
	moves := board.GenerateMoves()
	if len(moves) == 0 {
		if board.IsChecked(board.turn) {
			return MateDepth(-MATE_SCORE, depth)
		}
		return STALEMATE_SCORE
	}

	// Order moves
	orderedMoves := board.OrderMoves(moves, ply, ttMove)

	bestScore := MIN_SCORE
	bestMove := NullMove
	flag := UPPER_BOUND
	legalMoves := 0

	for _, move := range orderedMoves {
		// Make move
		undo := board.MakeMove(move)

		// Check legality (king not in check after move)
		if board.IsChecked(-board.turn) {
			board.UnmakeMove(move, undo)
			continue
		}

		legalMoves++
		PushSearchHistory(board.GetHash())

		var childScore Score

		// PVS: first move uses full window, others use null window
		if isPV && legalMoves == 1 {
			childScore = -board.Search(-beta, -alpha, depth-1, ply+1, true)
		} else {
			// Null window search
			childScore = -board.Search(-alpha-1, -alpha, depth-1, ply+1, false)

			// Re-search with full window if null window fails high
			if childScore > alpha && childScore < beta && isPV {
				childScore = -board.Search(-beta, -alpha, depth-1, ply+1, true)
			}
		}

		PopSearchHistory()
		board.UnmakeMove(move, undo)

		if childScore > bestScore {
			bestScore = childScore
			bestMove = move

			if bestScore > alpha {
				alpha = bestScore
				flag = EXACT

				// Update history for quiet moves
				if !move.IsCapture() && !move.IsPromotion() {
					UpdateHistory(move, board.turn, depth)
				}
			}

			// Beta cutoff
			if alpha >= beta {
				flag = LOWER_BOUND
				// Add killer move
				AddKillerMove(move, ply)
				break
			}
		}
	}

	// Check for checkmate/stalemate
	if legalMoves == 0 {
		if board.IsChecked(board.turn) {
			return MateDepth(-MATE_SCORE, depth)
		}
		return STALEMATE_SCORE
	}

	// Store in transposition table
	if bestMove.flag != NO_MOVE {
		TransTableInsert(hash, bestScore, bestMove, depth, flag)
	}

	return bestScore
}

// Quiesce is the quiescence search using make/unmake
func (board *Board) Quiesce(alpha Score, beta Score) Score {
	ComputedNodes++

	// Stand pat evaluation
	standPat := board.Eval()
	if standPat >= beta {
		return beta
	}
	if standPat > alpha {
		alpha = standPat
	}

	// Generate and order capture moves
	moves := board.GenerateCaptures()
	if len(moves) == 0 {
		return standPat
	}

	orderedMoves := board.OrderCaptures(moves)

	for _, move := range orderedMoves {
		// Delta pruning
		deltaMargin := move.captured.Value() + QUEEN_SCORE
		if standPat+deltaMargin < alpha {
			continue
		}

		// Make move
		undo := board.MakeMove(move)

		// Check legality
		if board.IsChecked(-board.turn) {
			board.UnmakeMove(move, undo)
			continue
		}

		childScore := -board.Quiesce(-beta, -alpha)

		board.UnmakeMove(move, undo)

		if childScore > alpha {
			alpha = childScore
			if alpha >= beta {
				return beta
			}
		}
	}

	return alpha
}

// Deepening is the iterative deepening search driver
func (board *Board) Deepening(depth int) (Score, Move) {
	InitTransTable()
	ClearKillers()
	ClearHistory()
	ComputedNodes = 0
	startTime := time.Now()

	// Initialize board hash if needed
	if board.hash == 0 {
		board.InitHash()
	}

	// Initialize search history with game history
	SearchHistoryLen = 0
	for _, h := range board.history {
		PushSearchHistory(h)
	}
	PushSearchHistory(board.GetHash())

	var bestScore Score = MIN_SCORE
	var bestMove Move = NullMove

	for d := 1; d <= depth && !Abort; d++ {
		CurrentIteration = d

		alpha := MIN_SCORE
		beta := MAX_SCORE

		// Aspiration window for deeper searches
		if d > 3 && bestScore > MIN_SCORE+100 && bestScore < MAX_SCORE-100 {
			alpha = bestScore - 50
			beta = bestScore + 50
		}

		score := board.Search(alpha, beta, d, 0, true)

		// Check abort after search
		if Abort {
			break
		}

		// Re-search if outside aspiration window
		if score <= alpha || score >= beta {
			score = board.Search(MIN_SCORE, MAX_SCORE, d, 0, true)
			if Abort {
				break
			}
		}

		bestScore = score

		// Get best move from TT
		if ttMove, ok := TransTableProbeBestMove(board.GetHash()); ok {
			bestMove = ttMove
		}

		// Build PV for UCI output (extract up to d+10 to catch full mate sequences)
		pv := board.ExtractPV(d + 10)

		// Output UCI info
		elapsed := time.Since(startTime)
		elapsedMs := int(elapsed.Milliseconds())
		OutputUciInfo(d, bestScore, ComputedNodes, elapsedMs, pv)

		// Stop if mate found
		if score >= MATE_SCORE || score <= -MATE_SCORE {
			break
		}
	}

	return bestScore, bestMove
}
