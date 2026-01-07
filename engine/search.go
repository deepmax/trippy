package engine

import (
	"time"
)

const MAX_DEPTH = 64

// Search is the alpha-beta search using make/unmake
func (board *Board) Search(eng *Engine, alpha Score, beta Score, depth int, ply int, isPV bool) Score {
	// Check for abort
	if eng.Abort {
		return 0
	}

	// Check for draw by repetition (skip at root to allow search to explore moves)
	hash := board.GetHash()
	if ply > 0 && eng.IsDrawByRepetitionSearch(hash) {
		return STALEMATE_SCORE
	}

	// Quiescence search when depth is exhausted
	if depth <= 0 {
		if eng.UseQuiesce {
			return board.Quiesce(eng, alpha, beta)
		}
		eng.ComputedNodes++
		return board.Eval()
	}

	eng.ComputedNodes++

	// Check if we are in check (needed for various pruning decisions)
	inCheck := board.IsChecked(board.turn)

	// Probe transposition table
	var ttMove Move = NullMove
	if entry, ok := eng.TransTableProbe(hash, alpha, beta, depth); ok {
		// Validate score is in reasonable range (not extreme MIN/MAX)
		if entry.Score > MIN_SCORE+1000 && entry.Score < MAX_SCORE-1000 {
			if entry.Score >= MATE_SCORE || entry.Score <= -MATE_SCORE {
				scoreDiff := Score(depth - int(entry.Depth))
				return entry.Score + scoreDiff*Sign(entry.Score)
			}
			return entry.Score
		}
		// Invalid score, just use the TT move
		ttMove = entry.Best
	} else if entry != nil {
		// Get TT move for move ordering even if score wasn't usable
		ttMove = entry.Best
	}

	// Internal Iterative Reduction (IIR)
	// When no TT move is available, reduce depth
	// Don't reduce at root (ply 0) or in PV nodes
	if eng.UseIIR && ttMove == NullMove && depth >= 4 && !inCheck && ply > 0 && !isPV {
		depth--
	}

	// Null Move Pruning (NMP)
	// Skip our turn and search at reduced depth. If opponent still can't beat beta,
	// the position is likely too good - prune.
	// Don't use NMP when beta is close to mate (to avoid missing mates)
	if eng.UseNullMovePrune && !isPV && depth >= 3 && !inCheck && board.HasNonPawnMaterial() &&
		beta < MATE_SCORE-100 && beta > -MATE_SCORE+100 {
		// Adaptive reduction: R = 3 + depth/4
		R := 3 + depth/4
		if R > depth-1 {
			R = depth - 1
		}

		nullUndo := board.MakeNullMove()
		nullScore := -board.Search(eng, -beta, -beta+1, depth-1-R, ply+1, false)
		board.UnmakeNullMove(nullUndo)

		if nullScore >= beta {
			// Don't return unproven mate scores
			if nullScore >= MATE_SCORE-100 {
				nullScore = beta
			}
			return nullScore
		}
	}

	// Reverse Futility Pruning (Static Null Move Pruning)
	// At shallow depths, if static eval is well above beta, return immediately
	// Don't use when using wide search windows (mate hunting)
	if eng.UseReverseFutility && !isPV && depth <= 3 && !inCheck &&
		alpha > MIN_SCORE+1000 && beta < MAX_SCORE-1000 {
		staticEval := board.Eval()
		margin := Score(depth) * 120
		if staticEval-margin >= beta {
			return staticEval - margin
		}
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
	orderedMoves := board.OrderMoves(eng, moves, ply, ttMove)

	// Compute static eval for futility pruning (only when needed)
	var staticEval Score
	staticEvalComputed := false
	if eng.UseFutilityPrune && !isPV && !inCheck && depth <= 3 {
		staticEval = board.Eval()
		staticEvalComputed = true
	}
	_ = staticEvalComputed // avoid unused warning

	// Futility margins by depth
	futilityMargin := []Score{0, 200, 300, 500}

	// Late Move Pruning thresholds by depth
	lmpThreshold := []int{0, 5, 8, 12, 18, 25}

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

		// Check if the move gives check
		givesCheck := eng.UseCheckExtension && board.IsChecked(board.turn)

		// Late Move Pruning (LMP)
		// At shallow depths, skip quiet moves after searching enough moves
		// Don't prune when bestScore could lead to mate
		if eng.UseLateMovePrune && !isPV && depth <= 4 && !inCheck && !givesCheck &&
			!move.IsCapture() && !move.IsPromotion() &&
			legalMoves > lmpThreshold[depth] &&
			bestScore > -MATE_SCORE+100 && bestScore < MATE_SCORE-100 {
			board.UnmakeMove(move, undo)
			continue
		}

		// Futility Pruning
		// At shallow depths, skip quiet moves that have no chance of improving alpha
		// Don't prune near mate scores
		if eng.UseFutilityPrune && !isPV && depth <= 3 && !inCheck && !givesCheck &&
			!move.IsCapture() && !move.IsPromotion() &&
			legalMoves > 1 && bestScore > -MATE_SCORE+100 && bestScore < MATE_SCORE-100 &&
			alpha > -MATE_SCORE+1000 && alpha < MATE_SCORE-1000 {
			if staticEval+futilityMargin[depth] <= alpha {
				board.UnmakeMove(move, undo)
				continue
			}
		}

		eng.PushSearchHistory(board.GetHash())

		var childScore Score

		// Check extension: extend search when giving check
		extension := 0
		if eng.UseCheckExtension && givesCheck {
			extension = 1
		}

		// PVS: first move uses full window, others use null window
		if isPV && legalMoves == 1 {
			childScore = -board.Search(eng, -beta, -alpha, depth-1+extension, ply+1, true)
		} else {
			// Late Move Reduction (LMR)
			// Reduce depth for later moves that are unlikely to be best
			// Be conservative: only reduce after many moves searched
			reduction := 0
			if eng.UseLateMoveReduction && legalMoves >= 6 && depth >= 3 &&
				!inCheck && !givesCheck && !move.IsCapture() && !move.IsPromotion() &&
				bestScore > -MATE_SCORE+100 && bestScore < MATE_SCORE-100 {
				// Conservative reduction formula
				reduction = 1 + depth/8 + legalMoves/12
				// Don't reduce into qsearch, cap at depth-2
				if reduction > depth-2 {
					reduction = depth - 2
				}
				if reduction < 0 {
					reduction = 0
				}
			}

			// Null window search with reduction
			childScore = -board.Search(eng, -alpha-1, -alpha, depth-1-reduction+extension, ply+1, false)

			// Re-search at full depth if reduced search improves alpha
			if reduction > 0 && childScore > alpha {
				childScore = -board.Search(eng, -alpha-1, -alpha, depth-1+extension, ply+1, false)
			}

			// Re-search with full window if null window fails high in PV
			if childScore > alpha && childScore < beta && isPV {
				childScore = -board.Search(eng, -beta, -alpha, depth-1+extension, ply+1, true)
			}
		}

		eng.PopSearchHistory()
		board.UnmakeMove(move, undo)

		if childScore > bestScore {
			bestScore = childScore
			bestMove = move

			if bestScore > alpha {
				alpha = bestScore
				flag = EXACT

				// Update history for quiet moves
				if !move.IsCapture() && !move.IsPromotion() {
					eng.UpdateHistory(move, board.turn, depth)
				}
			}

			// Beta cutoff
			if alpha >= beta {
				flag = LOWER_BOUND
				// Add killer move
				eng.AddKillerMove(move, ply)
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
	// Don't store extreme scores (MIN_SCORE/MAX_SCORE) as they indicate a search issue
	if bestMove.flag != NO_MOVE && bestScore > MIN_SCORE+1000 && bestScore < MAX_SCORE-1000 {
		eng.TransTableInsert(hash, bestScore, bestMove, depth, flag)
	}

	return bestScore
}

// Quiesce is the quiescence search using make/unmake
func (board *Board) Quiesce(eng *Engine, alpha Score, beta Score) Score {
	eng.ComputedNodes++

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
		// Delta pruning - skip captures that can't possibly improve alpha
		deltaMargin := move.captured.Value() + QUEEN_SCORE
		if standPat+deltaMargin < alpha {
			continue
		}

		// SEE Pruning - skip clearly losing captures
		if eng.UseSeePrune {
			see := board.SeeCapture(move.from, move.to, board.turn)
			if see < 0 {
				continue
			}
		}

		// Make move
		undo := board.MakeMove(move)

		// Check legality
		if board.IsChecked(-board.turn) {
			board.UnmakeMove(move, undo)
			continue
		}

		childScore := -board.Quiesce(eng, -beta, -alpha)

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
func (board *Board) Deepening(eng *Engine, depth int) (Score, Move) {
	eng.InitTransTable()
	eng.ClearKillers()
	eng.ClearHistory()
	eng.ComputedNodes = 0
	startTime := time.Now()

	// Initialize board hash if needed
	if board.hash == 0 {
		board.InitHash()
	}

	// Initialize search history with game history
	// Only use the last entries to leave room for search positions
	// Reserve ~100 entries for search depth (MAX_DEPTH + some margin)
	eng.SearchHistoryLen = 0
	capacity := len(eng.SearchHistoryStack)
	reserveForSearch := 100
	maxGameHistory := capacity - reserveForSearch
	if maxGameHistory < 0 {
		maxGameHistory = 0
	}

	// Start from the end of history, taking only the last maxGameHistory entries
	historyStart := len(board.history) - maxGameHistory
	if historyStart < 0 {
		historyStart = 0
	}
	for i := historyStart; i < len(board.history); i++ {
		eng.PushSearchHistory(board.history[i])
	}
	eng.PushSearchHistory(board.GetHash())

	var bestScore Score = MIN_SCORE
	var bestMove Move = NullMove

	for d := 1; d <= depth && !eng.Abort; d++ {
		eng.CurrentIteration = d

		alpha := MIN_SCORE
		beta := MAX_SCORE

		// Aspiration window for deeper searches
		if d > 3 && bestScore > MIN_SCORE+100 && bestScore < MAX_SCORE-100 {
			alpha = bestScore - 50
			beta = bestScore + 50
		}

		score := board.Search(eng, alpha, beta, d, 0, true)

		// Check abort after search
		if eng.Abort {
			break
		}

		// Re-search if outside aspiration window
		if score <= alpha || score >= beta {
			score = board.Search(eng, MIN_SCORE, MAX_SCORE, d, 0, true)
			if eng.Abort {
				break
			}
		}

		bestScore = score

		// Get best move from TT
		if ttMove, ok := eng.TransTableProbeBestMove(board.GetHash()); ok {
			bestMove = ttMove
		}

		// Build PV for UCI output (extract up to d+10 to catch full mate sequences)
		pv := board.ExtractPV(eng, d+10)

		// Output UCI info
		elapsed := time.Since(startTime)
		elapsedMs := int(elapsed.Milliseconds())
		OutputUciInfo(d, bestScore, eng.ComputedNodes, elapsedMs, pv)

		// Stop if mate found
		if score >= MATE_SCORE || score <= -MATE_SCORE {
			break
		}
	}

	return bestScore, bestMove
}
