package engine

type Score int32

const (
	MAX_SCORE       Score = 1000000000
	MIN_SCORE       Score = -MAX_SCORE
	MATE_SCORE      Score = MAX_SCORE / 2
	STALEMATE_SCORE Score = 0
	PAWN_SCORE      Score = 100
	QUEEN_SCORE     Score = 1000
	ROOK_SCORE      Score = 500
	KNIGHT_SCORE    Score = 300
	BISHOP_SCORE    Score = 350
	KING_SCORE      Score = 1
)

func (board *Board) IsChecked(turn Color) bool {

	king := Square((board.Occupied(turn) & board.kings).Lsb())
	return board.IsAttacked(king, -turn)
}

func (board *Board) IsEndGame() bool {
	return (board.Occupied(board.turn) & (board.knights | board.bishops | board.rooks | board.queens)).PopCount() < 3
}

func (board *Board) See(sqaure Square, side Color) Score {

	smallestAttacker, smallestAttackerSq := board.SmallestAttackerTo(sqaure, side)

	if smallestAttacker != NO_PIECE {
		b := *board
		b.MovePiece(smallestAttackerSq, sqaure)
		return board.Piece(sqaure).Value() - b.See(sqaure, -side)
	}

	return 0
}

func (board *Board) SeeCapture(from Square, to Square, side Color) Score {

	piece := board.Piece(from)

	if piece != NO_PIECE {
		b := *board
		b.MovePiece(from, to)
		return board.Piece(to).Value() - b.See(to, -side)
	}

	return 0
}

func (board *Board) SmallestAttackerTo(square Square, side Color) (Piece, Square) {

	attackers := board.AttackersTo(square, side)

	smallest := MAX_SCORE
	smallestAttacker := NO_PIECE
	smallestAttackerSq := A1

	for attackers != 0 {
		s := Square(attackers.Pop())
		attacker := board.Piece(s)
		attackerValue := attacker.Value()

		if attacker != NO_PIECE && attackerValue < smallest {
			smallest = attackerValue
			smallestAttacker = attacker
			smallestAttackerSq = s
		}
	}

	return smallestAttacker, smallestAttackerSq
}

func (board *Board) EvalKing(side Color) (score Score) {

	ours := board.Occupied(side)

	king := Square((ours & board.kings).Lsb())

	aroundSquares := KING_MOVE[king]

	attackers := board.AttackersToSquares(aroundSquares, -side)

	frontShelter := Bitboard(0)

	if side == WHITE && king < 16 {
		frontShelter = aroundSquares & RANK_MASK[uint(king.Rank()+1)] & board.pawns & ours
	}

	if side == BLACK && king > 48 {
		frontShelter = aroundSquares & RANK_MASK[uint(king.Rank()-1)] & board.pawns & ours
	}

	score = Score(frontShelter.PopCount())*7 - Score(attackers.PopCount())*11

	return

}

func (board *Board) EvalMobility(side Color) (score Score) {

	occupied := (board.queens | board.rooks | board.knights | board.bishops) & board.Occupied(side)

	for occupied != 0 {

		from := Square(occupied.Pop())

		fromMask := SET_MASK[from]

		var b Bitboard

		if fromMask&board.knights != 0 {
			b = board.KnightBitboardMoves(from)
		} else if fromMask&board.bishops != 0 {
			b = board.BishopBitboardMoves(from)
		} else if fromMask&board.rooks != 0 {
			b = board.RookBitboardMoves(from)
		} else if fromMask&board.queens != 0 {
			b = board.QueenBitboardMoves(from)
		}

		score += Score(b.PopCount())
	}

	return
}

func (board *Board) EvalPawns(side Color) (score Score) {

	pawns := board.pawns & board.Occupied(side)

	if pawns == 0 {
		return 0
	}

	doubled := 0
	tripled := 0
	quadrupled := 0
	isolated := 0
	islands := 0
	filepawns := Bitboard(0)

	for i, pawns := uint(0), pawns.Rotate90R(); i < 8; i++ {

		count := (pawns & 0xFF).PopCount()

		if count > 0 {
			filepawns.SetBit(i)
		}

		if count == 2 {
			doubled++
		} else if count == 3 {
			tripled++
		} else if count > 3 {
			quadrupled++
		}

		pawns >>= 8
	}

	for i := 0; i < 8; i++ {
		if SIDE_FILE_MASK[i]&pawns == 0 {
			isolated++
		}
	}

	for i := uint(0); i < 8; i++ {
		if filepawns.TestBit(i) && !filepawns.TestBit(i + 1) {
			islands++
			i++
		}
	}

	score = -Score(doubled*20 + tripled*30 + quadrupled*60 + isolated*20 + islands*15)

	return
}

func (board *Board) MaterialEval(side Color) (score Score) {

	occ := board.Occupied(side)

	score += Score((board.queens & occ).PopCount()) * QUEEN_SCORE
	score += Score((board.rooks & occ).PopCount()) * ROOK_SCORE
	score += Score((board.knights & occ).PopCount()) * KNIGHT_SCORE
	score += Score((board.bishops & occ).PopCount()) * BISHOP_SCORE
	score += Score((board.pawns & occ).PopCount()) * PAWN_SCORE

	return
}

func (board *Board) MaterialImbalance() (score Score) {

	return board.MaterialEval(board.turn) - board.MaterialEval(-board.turn)
}

func (board *Board) Eval() (score Score) {

	if board.IsDrawByRules() {
		return STALEMATE_SCORE
	}

	score = Score(0)

	phase := 0 // 0: middle, 1: endgame

	if board.IsEndGame() {
		phase = 1
	}

	for occupied := board.whites | board.blacks; occupied > 0; {
		square := Square(occupied.Pop())
		piece := board.Piece(square)

		if piece == NO_PIECE {
			continue
		}

		color := piece.Color()

		side := 0
		if color == BLACK {
			side = 1
		}

		switch piece.Abs() {
		case WHITE_QUEEN:
			score += QueenPostsEval[phase][side][square] * Score(color)
		case WHITE_PAWN:
			score += PawnPostsEval[phase][side][square] * Score(color)
		case WHITE_KNIGHT:
			score += KnightPostsEval[phase][side][square] * Score(color)
		case WHITE_BISHOP:
			score += BishopPostsEval[phase][side][square] * Score(color)
		case WHITE_KING:
			score += KingPostsEvalMid[side][square] * Score(color)
		}
	}

	whiteMaterial := board.MaterialEval(WHITE)
	blackMaterial := board.MaterialEval(BLACK)
	totalMaterial := whiteMaterial + blackMaterial
	if totalMaterial > 0 {
		whiteMaterial += Score(100.0 * float32(whiteMaterial) / float32(totalMaterial))
		blackMaterial += Score(100.0 * float32(blackMaterial) / float32(totalMaterial))
	}
	score += whiteMaterial - blackMaterial

	score += board.EvalPawns(WHITE) - board.EvalPawns(BLACK)

	score += board.EvalKing(WHITE) - board.EvalKing(BLACK)

	//score += board.EvalMobility(WHITE) - board.EvalMobility(BLACK)

	if board.turn == WHITE {
		score += 1
	} else {
		score -= 1
	}

	if score == 0 {
		score = Sign(Score(board.turn))
	}

	score *= Score(board.turn)

	return
}

func (board *Board) IsDrawByRepetition(lastHash uint64) bool {

	rep := 0

	for _, hash := range board.history {
		if hash == lastHash {
			rep++
			if rep >= 2 {
				return true
			}
		}
	}

	return false
}

func (board *Board) IsDrawByRules() bool {

	if board.kings.PopCount() != 2 {
		return true
	}

	if board.plyClock > 50 {
		return true
	}

	if board.pawns == 0 && board.rooks == 0 && board.queens == 0 {
		nb := board.bishops | board.knights
		if (board.whites & nb).PopCount() == 1 && (board.blacks&nb) == 0 ||
			(board.blacks & nb).PopCount() == 1 && (board.whites&nb) == 0 {
			return true
		}
	}

	if board.IsDrawByRepetition(board.Hash()) {
		return true
	}

	return false
}

func (board *Board) IsFinished() (Score, bool) {

	if board.IsDrawByRules() {
		return STALEMATE_SCORE, true
	}

	if (board.whites | board.blacks).PopCount() <= 2 {
		return STALEMATE_SCORE, true
	}

	if board.IsChecked(-board.turn) {
		return MATE_SCORE, true
	}

	if len(board.GenerateLegalMoves()) == 0 {
		if board.IsChecked(board.turn) {
			return -MATE_SCORE, true
		} else {
			return STALEMATE_SCORE, true
		}
	}

	return board.Eval(), false
}

//func IsFinishedScore(score Score) bool {
//
//	return score >= MATE_SCORE || score <= -MATE_SCORE || score == STALEMATE_SCORE
//}

func MateDepth(score Score, depth int) Score {
	if score >= MATE_SCORE || score <= -MATE_SCORE {
		score += Score(depth) * Sign(score)
	}
	return score
}

func UnMateDepth(score Score) Score {
	if score >= MATE_SCORE {
		return MATE_SCORE
	}
	if score <= -MATE_SCORE {
		return -MATE_SCORE
	}
	return score
}

func Abs(s Score) Score {
	if s > 0 {
		return s
	} else {
		return -s
	}
}

func Max(s1 Score, s2 Score) Score {
	if s1 > s2 {
		return s1
	}
	return s2
}

func Min(s1 Score, s2 Score) Score {
	if s1 < s2 {
		return s1
	}
	return s2
}

func Sign(score Score) Score {
	if score > 0 {
		return 1
	} else if score < 0 {
		return -1
	} else {
		return 0
	}
}
