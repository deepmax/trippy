package engine

import (
	"sort"
)

type MoveOrderEntry struct {
	score Score
	board Board
}

type MoveOrderList []MoveOrderEntry

func (s MoveOrderList) Len() int {
	return len(s)
}

func (s MoveOrderList) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

func (s MoveOrderList) Less(i, j int) bool {
	return s[i].score > s[j].score
}

//var HistoryTable [2][64][64]Score

var KillerMoves [MAX_DEPTH * 10][2]Board

func (board *Board) AddToKillerMoves() {

	if board.move.flag&CAPTURE_MOVE == CAPTURE_MOVE || board.move.flag&PROMOTION_MOVE == PROMOTION_MOVE {
		return
	}

	ply := board.plyFull
	KillerMoves[ply][1] = KillerMoves[ply][0]
	KillerMoves[ply][0] = *board
}

//func (board *Board) AddHistoryMove(delta Score) {
//
//	if board.move.flag&CAPTURE_MOVE == CAPTURE_MOVE || board.move.flag&PROMOTION_MOVE == PROMOTION_MOVE {
//		return
//	}
//
//	side := board.TurnIndex()
//	delta = Max(-400, Min(400, delta))
//	entry := HistoryTable[side][board.move.from][board.move.to]
//	entry += 32 * delta - entry * Abs(delta) / 512
//	HistoryTable[side][board.move.from][board.move.to] = entry
//}

func (board *Board) OrderMoves(boards []Board) (ordered []Board) {

	var best *Board = nil

	if hit, ok := TransTable[board.Hash()]; ok {
		if hit.flag == EXACT {
			best = &hit.best
		}
	}

	unorderd := MoveOrderList{}

	for _, b := range boards {

		e := MoveOrderEntry{-b.Eval(), b}

		if best != nil && best.Equals(&b) {
			e.score += QUEEN_SCORE * 100
		} else if b.Equals(&KillerMoves[b.plyFull][0]) { // TODO plyFull is hell bad
			e.score += QUEEN_SCORE
		} else if b.Equals(&KillerMoves[b.plyFull][1]) {
			e.score += ROOK_SCORE
		} else if b.move.flag&PROMOTION_MOVE == PROMOTION_MOVE { // TODO: handle promotion + capture
			e.score += b.move.promoted.Value() - PAWN_SCORE
		} else if b.move.flag&CAPTURE_MOVE == CAPTURE_MOVE {
			e.score += board.SeeCapture(b.move.from, b.move.to, board.turn)
		}

		unorderd = append(unorderd, e)
	}

	sort.Sort(unorderd)

	for _, b := range unorderd {
		ordered = append(ordered, b.board)
	}

	return
}

func (board *Board) OrderMovesQuiesce(boards []Board) (ordered []Board) {

	unorderd := MoveOrderList{}

	for _, b := range boards {

		e := MoveOrderEntry{-b.Eval(), b}

		diff := b.move.captured.Value() - board.Piece(b.move.from).Value()

		//println(diff)

		e.score += diff

		unorderd = append(unorderd, e)
	}

	sort.Sort(unorderd)

	for _, b := range unorderd {
		ordered = append(ordered, b.board)
	}

	return
}
