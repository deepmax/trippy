package engine

import (
	"time"
)

const MAX_DEPTH = 64
const QUIESCE = true

var ComputedNodes int64 = 0
var CurrentIteration = 1

func (board *Board) Search(alpha Score, beta Score, depth int, isPV bool) (score Score) {

	// Generate moves first to check for terminal positions
	moves := board.GenerateLegalMoves()

	// Terminal position - count and return immediately
	if len(moves) == 0 {
		ComputedNodes++
		if board.IsChecked(board.turn) {
			return MateDepth(-MATE_SCORE, depth)
		}
		return MateDepth(STALEMATE_SCORE, depth)
	}

	// Quiescence search when depth is exhausted
	// Let Quiesce() count the node to avoid double-counting
	if depth <= 0 {
		if QUIESCE {
			return board.Quiesce(alpha, beta)
		}
		// Non-quiescence leaf - count here
		ComputedNodes++
		return board.Eval()
	}

	// Regular search node - count here
	ComputedNodes++

	hash := board.Hash()

	// Probe transposition table
	if entry, ok := TransTableProbe(hash, alpha, beta, depth); ok {
		// Adjust score for depth difference if it's a mate score
		if entry.Score >= MATE_SCORE || entry.Score <= -MATE_SCORE {
			scoreDiff := Score(depth - entry.Depth)
			return entry.Score + scoreDiff*Sign(entry.Score)
		}
		return entry.Score
	}

	orderedMoves := board.OrderMoves(moves)

	bestScore := MIN_SCORE
	bestMove := orderedMoves[0] // Initialize to first move
	flag := UPPER_BOUND

	for i, child := range orderedMoves {
		var childScore Score

		// PV search: first move uses full window, others use null window
		if isPV && i == 0 {
			childScore = -child.Search(-beta, -alpha, depth-1, true)
		} else {
			// Null window search
			childScore = -child.Search(-alpha-1, -alpha, depth-1, false)

			// If null window fails high, re-search with full window
			if childScore > alpha && childScore < beta && isPV {
				childScore = -child.Search(-beta, -alpha, depth-1, true)
			}
		}

		if childScore > bestScore {
			bestScore = childScore
			bestMove = orderedMoves[i]

			if bestScore > alpha {
				alpha = bestScore
				flag = EXACT

				// Update killer moves for non-capture, non-promotion moves
				if child.move.flag&CAPTURE_MOVE == 0 && child.move.flag&PROMOTION_MOVE == 0 {
					child.AddToKillerMoves()
				}
			}

			// Alpha-beta cutoff
			if alpha >= beta {
				flag = LOWER_BOUND
				// For beta cutoff, the move that caused it is stored
				break
			}
		}
	}

	// Store in transposition table
	// Store score as-is (it already has depth adjustment from children)
	if len(orderedMoves) > 0 {
		TransTableInsert(hash, bestScore, &bestMove, depth, flag)
	}

	return bestScore
}

func (board *Board) Quiesce(alpha Score, beta Score) (score Score) {

	ComputedNodes++

	// Stand pat - evaluate current position
	standPat := board.Eval()
	if standPat >= beta {
		return beta
	}
	if standPat > alpha {
		alpha = standPat
	}

	// Generate only capture moves
	moves := board.GenerateLegalMoves()
	captureMoves := board.Filter(moves, CAPTURE_MOVE)

	if len(captureMoves) == 0 {
		return standPat
	}

	// Order capture moves
	orderedMoves := board.OrderMovesQuiesce(captureMoves)

	for _, child := range orderedMoves {
		// Delta pruning - skip if capture doesn't improve alpha
		if standPat+child.move.captured.Value()-board.Piece(child.move.from).Value()+QUEEN_SCORE < alpha {
			continue
		}

		childScore := -child.Quiesce(-beta, -alpha)

		if childScore > alpha {
			alpha = childScore
			if alpha >= beta {
				return beta
			}
		}
	}

	return alpha
}

func (board *Board) Deepening(depth int) (score Score, pv Pv) {

	InitTransTable()
	ComputedNodes = 0
	startTime := time.Now()

	var bestScore Score = MIN_SCORE
	var bestPV Pv

	for d := 1; d <= depth; d++ {
		CurrentIteration = d

		alpha := MIN_SCORE
		beta := MAX_SCORE

		// Aspiration window for deeper searches
		if d > 3 {
			alpha = bestScore - 50
			beta = bestScore + 50
		}

		score = board.Search(alpha, beta, d, true)

		// If score is outside aspiration window, re-search with full window
		if score <= alpha || score >= beta {
			score = board.Search(MIN_SCORE, MAX_SCORE, d, true)
		}

		bestScore = score
		bestPV = *board.MakePv()

		// Output UCI info
		elapsed := time.Since(startTime)
		elapsedMs := int(elapsed.Milliseconds())
		outputUciInfo(d, bestScore, ComputedNodes, elapsedMs, bestPV)

		// If we found a mate, we can stop
		if score >= MATE_SCORE || score <= -MATE_SCORE {
			break
		}
	}

	return bestScore, bestPV
}
