package engine

import (
	"fmt"
	"log"
	"time"
)

const MAX_DEPTH = 64

var ComputedNodes int64 = 0
var CurrentIteration = 1

func (board *Board) Search(alpha Score, beta Score, depth int, root bool, allowNullMove bool) (score Score) {

	if root {
		if s, finished := board.IsFinished(); finished {
			return s
		}
	}

	alphaOrig := alpha

	hash := board.Hash()

	if board.IsDrawByRepetition(hash) {
		return STALEMATE_SCORE
	}

	if hit, ok := TransTableProbe(hash, alpha, beta, depth); ok {
		TransTableHits++
		return hit.score
	}

	ComputedNodes++

	if Abort {
		return MateDepth(board.Eval(), depth)
	}

	if depth == 0 {
		return MateDepth(board.QuiesceSearch(alpha, beta), depth)
	}

	if s, null := board.NullSearch(alpha, beta, depth, allowNullMove); null {
		return s
	}

	futility := 0

	inCheck := board.IsChecked(board.turn)

	children := board.OrderMoves(board.GenerateLegalMoves())

	score = MIN_SCORE

	var bestChild Board

	for i, child := range children {

		childScore := MIN_SCORE

		if depth == 1 && !inCheck && futility < len(children)-1 && board.MaterialImbalance() < alpha-400 {
			futility++
			continue
		}

		if i == 0 {
			childScore = -child.Search(-beta, -alpha, depth-1, false, allowNullMove)
		} else {
			childScore = -child.Search(-alpha-1, -alpha, depth-1, false, allowNullMove)

			if childScore > alpha && childScore < beta {
				childScore = -child.Search(-beta, -childScore, depth-1, false, allowNullMove)
			}
		}

		//childScore = -child.Search(-beta, -alpha, depth-1, false, allowNullMove, quit)

		if childScore > score {
			score = childScore
			bestChild = child

			if score >= alpha {
				alpha = score

				if alpha >= beta {
					break
				}
			}
		}
	}

	if score == MIN_SCORE {
		if board.IsChecked(board.turn) {
			score = MateDepth(-MATE_SCORE, depth)
		} else {
			score = STALEMATE_SCORE
		}
	} else {

		flag := EXACT

		if score <= alphaOrig {
			flag = UPPER_BOUND
		} else if score >= beta {
			flag = LOWER_BOUND
		}

		TransTableInsert(hash, score, &bestChild, depth, flag)

		if flag == LOWER_BOUND {
			bestChild.AddToKillerMoves()
		}
	}

	return
}

func (board *Board) Aspiration(depth int, pre Score) (score Score) {

	if depth <= 4 {
		return board.Search(MIN_SCORE, MAX_SCORE, depth, true, true)
	}

	delta := Score(14)

	alpha := Max(MIN_SCORE, pre-delta)
	beta := Min(MAX_SCORE, pre+delta)

	for ; ; {

		score = board.Search(alpha, beta, depth, true, true)

		if score > alpha && score < beta {
			break
		}

		if Abort {
			break
		}

		if score <= alpha {
			beta = (alpha + beta) / 2
			alpha = Max(MIN_SCORE, alpha-delta)
		}

		if score >= beta {
			beta = Min(MAX_SCORE, beta+delta)
		}

		delta = delta + delta/2
	}

	return
}

func (board *Board) NullSearch(alpha Score, beta Score, depth int, allowNullMove bool) (Score, bool) {

	if depth >= 3 && allowNullMove && !board.IsEndGame() && !board.IsChecked(board.turn) {
		b := *board
		b.Toggle()
		s := -b.Search(-beta, -beta+1, depth-3, false, false)
		if s >= beta {
			return beta, true
		}
	}
	return 0, false
}

func (board *Board) QuiesceSearch(alpha Score, beta Score) (score Score) {

	ComputedNodes++

	score = board.Eval()

	if Abort {
		return
	}

	if score >= beta {
		return beta
	}

	if score > alpha {
		alpha = score
	}

	children := board.OrderMovesQuiesce(board.Filter(board.GenerateLegalMoves(), CAPTURE_MOVE))

	score = MIN_SCORE

	for i := range children {
		child := &children[i]

		if board.SeeCapture(child.move.from, child.move.to, board.turn) <= 0 {
			continue
		}

		s := -child.QuiesceSearch(-beta, -alpha)

		if s > alpha {
			alpha = s
			score = s
			if alpha >= beta {
				break
			}
		}
	}

	if score == MIN_SCORE {
		return board.Eval()
	}

	return
}

func (board *Board) Deepening(depth int) (score Score, pv Pv) {

	lastScore := Score(0)

	// remove boards with plyclock more than board.plyClock from TT

	for d := 1; d <= depth; d++ {

		if Abort {
			break
		}

		CurrentIteration = d

		if CurrentIteration%4 == 0 {
			InitTransTable()
		}

		n := ComputedNodes

		t := time.Now()

		//score = board.Search(MIN_SCORE, MAX_SCORE, d, thisPv, true, true)
		score = board.Aspiration(d, lastScore)

		te := float32(time.Since(t).Nanoseconds()) / float32(1e9)

		if !Abort {
			lastScore = score
			pv = *board.MakePv()
		}

		nodes := ComputedNodes - n

		line := pv.LineString()

		nps := int(float32(nodes) / te)

		info := fmt.Sprintf("info depth %d score cp %d nodes %d nps %d tbhits %d time %d pv %s\n", d, lastScore, nodes, nps, TransTableHits, int(te), line)
		fmt.Print(info)
		log.Print(info)
	}

	return
}
