package engine

func (board *Board) KingBitboardMoves(from Square) Bitboard {

	return KING_MOVE[uint(from)] &^ board.Occupied(board.turn)
}

func (board *Board) KnightBitboardMoves(from Square) Bitboard {

	return KNIGHT_MOVE[uint(from)] &^ board.Occupied(board.turn)
}

func (board *Board) RookBitboardMoves(from Square) Bitboard {

	occupied := board.whites | board.blacks
	index := (occupied & R_OCCUPANCY[from]) * R_MAGIC[from] >> (64 - R_BITS[from])
	return ROOK_MOVES[from][index] &^ board.Occupied(board.turn)
}

func (board *Board) BishopBitboardMoves(from Square) Bitboard {

	occupied := board.whites | board.blacks
	index := (occupied & B_OCCUPANCY[from]) * B_MAGIC[from] >> (64 - B_BITS[from])
	return BISHOP_MOVES[from][index] &^ board.Occupied(board.turn)
}

func (board *Board) QueenBitboardMoves(from Square) Bitboard {

	return board.RookBitboardMoves(from) | board.BishopBitboardMoves(from)
}

func (board *Board) PawnCaptureBitboardMoves(from Square) (result Bitboard) {
	if board.turn == WHITE {
		return WHITE_PAWN_CAPTURE_MOVE[uint(from)]
	} else {
		return BLACK_PAWN_CAPTURE_MOVE[uint(from)]
	}
}

func (board *Board) PawnBitboardMoves(from Square) (result Bitboard) {

	occupied := board.whites | board.blacks

	if board.turn == BLACK {
		if from > H7 {
			return
		}

		if !occupied.TestBit(uint(from) - 8) {
			result.SetBit(uint(from) - 8)

			if (from >= A7 && from <= H7) && !occupied.TestBit(uint(from - 16)) {
				result.SetBit(uint(from) - 16)
			}
		}

		result |= board.PawnCaptureBitboardMoves(from) & board.whites
	} else {
		if from < A2 {
			return
		}

		if !occupied.TestBit(uint(from) + 8) {
			result.SetBit(uint(from) + 8)

			if (from >= A2 && from <= H2) && !occupied.TestBit(uint(from + 16)) {
				result.SetBit(uint(from) + 16)
			}
		}

		result |= board.PawnCaptureBitboardMoves(from) & board.blacks
	}

	return
}

func (board *Board) BitboardMovesToBoards(from Square, bitboard Bitboard) (boards []Board) {

	for bitboard != 0 {

		to := Square(bitboard.Pop())

		b := *board

		b.move = Move{NORMAL_MOVE, from, to, b.Piece(to), NO_PIECE}

		b.enpassant = 0

		if b.move.captured != NO_PIECE {
			b.move.flag |= CAPTURE_MOVE
		}

		p := b.MovePiece(from, to).Piece(to)

		if p == WHITE_PAWN && from+16 == to &&
			WHITE_PAWN_CAPTURE_MOVE[from+8]&b.pawns&b.blacks != 0 {

			b.enpassant = to - 8
		}

		if p == BLACK_PAWN && from-16 == to &&
			BLACK_PAWN_CAPTURE_MOVE[from-8]&b.pawns&b.whites != 0 {

			b.enpassant = to + 8
		}

		if (to <= H1 && p == BLACK_PAWN) || (to >= A8 && p == WHITE_PAWN) {

			for _, promotion := range []Piece{BLACK_QUEEN, BLACK_ROOK, BLACK_BISHOP, BLACK_KNIGHT} {

				if p > 0 {
					promotion = -promotion
				}

				promoted := b
				promoted.SetPiece(promotion, to)
				promoted.move.promoted = promotion
				promoted.move.flag |= PROMOTION_MOVE
				boards = append(boards, promoted)
			}
		} else {
			boards = append(boards, b)
		}
	}

	return
}

func (board *Board) NoChecksNoCastlesNoEnpassantMoves() (boards []Board) {

	for occupied := board.Occupied(board.turn); occupied != 0; {

		from := Square(occupied.Pop())

		fromMask := SET_MASK[from]

		var b Bitboard

		if fromMask&board.kings != 0 {
			b = board.KingBitboardMoves(from)
		} else if fromMask&board.knights != 0 {
			b = board.KnightBitboardMoves(from)
		} else if fromMask&board.bishops != 0 {
			b = board.BishopBitboardMoves(from)
		} else if fromMask&board.rooks != 0 {
			b = board.RookBitboardMoves(from)
		} else if fromMask&board.queens != 0 {
			b = board.QueenBitboardMoves(from)
		} else if fromMask&board.pawns != 0 {
			b = board.PawnBitboardMoves(from)
		}

		boards = append(boards, board.BitboardMovesToBoards(from, b)...)
	}

	return
}

func (board *Board) AttackersToSquares(squares Bitboard, attacker Color) (attackers Bitboard) {

	attackers = 0

	b := *board
	b.turn = attacker

	for occupied := b.Occupied(attacker); occupied != 0; {

		from := occupied.Pop()

		fromMask := SET_MASK[from]

		a := Bitboard(0)

		if fromMask&board.kings != 0 {
			a = b.KingBitboardMoves(Square(from))
		} else if fromMask&board.knights != 0 {
			a = b.KnightBitboardMoves(Square(from))
		} else if fromMask&board.bishops != 0 {
			a = b.BishopBitboardMoves(Square(from))
		} else if fromMask&board.rooks != 0 {
			a = b.RookBitboardMoves(Square(from))
		} else if fromMask&board.queens != 0 {
			a = b.QueenBitboardMoves(Square(from))
		} else if fromMask&board.pawns != 0 {
			a = b.PawnCaptureBitboardMoves(Square(from))
		}

		if (a & squares) != 0 {
			attackers |= fromMask
		}
	}

	return
}

func (board *Board) AttackersTo(square Square, attacker Color) (attackers Bitboard) {

	return board.AttackersToSquares(SET_MASK[uint(square)], attacker)
}

func (board *Board) IsAttacked(square Square, attacker Color) bool {

	return board.AttackersTo(square, attacker) != 0
}

func (board *Board) EnpassantMoves() (boards []Board) {

	if board.enpassant == 0 {
		return
	}

	var attackers Bitboard
	var captured Piece
	var capturedSq Square

	if board.turn == WHITE {
		attackers = BLACK_PAWN_CAPTURE_MOVE[board.enpassant] & board.pawns & board.whites
		captured = BLACK_PAWN
		capturedSq = board.enpassant - 8

	} else {
		attackers = WHITE_PAWN_CAPTURE_MOVE[board.enpassant] & board.pawns & board.blacks
		captured = WHITE_PAWN
		capturedSq = board.enpassant + 8
	}

	for attackers != 0 {
		sq := Square(attackers.Pop())
		b := *board
		b.move = Move{CAPTURE_MOVE | ENPASSANT_MOVE | NORMAL_MOVE, sq, board.enpassant, captured, NO_PIECE}
		b.MovePiece(sq, board.enpassant).RemovePiece(capturedSq)
		boards = append(boards, b)
	}

	return
}

//func (board *Board) ApplyMove(from Square, to Square) *Board {
//
//	moves := board.GenerateMoves()
//
//	for _, move := range moves {
//		if move.move.from == from && move.move.to == to {
//			return &move
//		}
//	}
//
//	return nil
//}

func (board *Board) CastleMoves(castleSide CastleSide) (boards []Board) {

	var checkRange Bitboard
	var fromKing Square
	var toKing Square
	var fromRook Square
	var toRook Square

	if board.turn == WHITE {
		fromKing = E1
		if castleSide == KING_SIDE {
			if !board.HasCastleRight(KING_SIDE, board.turn) {
				return
			}
			checkRange = 0x70
			toKing = G1
			fromRook = H1
			toRook = F1

		} else if castleSide == QUEEN_SIDE {
			if !board.HasCastleRight(QUEEN_SIDE, board.turn) {
				return
			}
			checkRange = 0x1c
			toKing = C1
			fromRook = A1
			toRook = D1
		}
	} else {
		fromKing = E8
		if castleSide == KING_SIDE {
			if !board.HasCastleRight(KING_SIDE, board.turn) {
				return
			}
			checkRange = 0x7000000000000000
			toKing = G8
			fromRook = H8
			toRook = F8

		} else if castleSide == QUEEN_SIDE {
			if !board.HasCastleRight(QUEEN_SIDE, board.turn) {
				return
			}
			checkRange = 0x1c00000000000000
			toKing = C8
			fromRook = A8
			toRook = D8
		}
	}

	occupied := board.whites | board.blacks

	if SET_MASK[uint(fromKing)] != occupied&checkRange || board.AttackersToSquares(checkRange, -board.turn) != 0 {
		return
	}

	castled := *board
	castled.move = Move{CASTLE_MOVE | NORMAL_MOVE, fromKing, toKing, NO_PIECE, NO_PIECE}
	castled.MovePiece(fromRook, toRook).MovePiece(fromKing, toKing)
	boards = append(boards, castled)

	return
}

func (board *Board) Filter(boards []Board, flag MoveFlag) (filtered []Board) {

	for i := range boards {
		move := &boards[i]

		t := move.move.flag & flag

		if t&NORMAL_MOVE == NORMAL_MOVE ||
			t&CAPTURE_MOVE == CAPTURE_MOVE ||
			t&CASTLE_MOVE == CASTLE_MOVE ||
			t&ENPASSANT_MOVE == ENPASSANT_MOVE ||
			t&PROMOTION_MOVE == PROMOTION_MOVE {
			filtered = append(filtered, *move)
		}
	}

	return
}

func (board *Board) UpdateCastleRights(boards []Board) (discarded []Board) {

	if board.castle == 0 {
		return boards
	}

	for i := range boards {

		b := &boards[i]

		if b.move.to == E1 || b.move.from == E1 {
			b.SetCastleRight(KING_SIDE, WHITE, false)
			b.SetCastleRight(QUEEN_SIDE, WHITE, false)
		} else if b.move.to == H1 || b.move.from == H1 {
			b.SetCastleRight(KING_SIDE, WHITE, false)
		} else if b.move.to == A1 || b.move.from == A1 {
			b.SetCastleRight(QUEEN_SIDE, WHITE, false)
		}

		if b.move.to == E8 || b.move.from == E8 {
			b.SetCastleRight(KING_SIDE, BLACK, false)
			b.SetCastleRight(QUEEN_SIDE, BLACK, false)
		} else if b.move.to == H8 || b.move.from == H8 {
			b.SetCastleRight(KING_SIDE, BLACK, false)
		} else if b.move.to == A8 || b.move.from == A8 {
			b.SetCastleRight(QUEEN_SIDE, BLACK, false)
		}

	}

	return
}

func (board *Board) GenerateMoves() (boards []Board) {

	boards = board.NoChecksNoCastlesNoEnpassantMoves()
	boards = append(boards, board.EnpassantMoves()...)
	boards = append(boards, board.CastleMoves(KING_SIDE)...)
	boards = append(boards, board.CastleMoves(QUEEN_SIDE)...)
	board.UpdateCastleRights(boards)

	for i := range boards {
		b := &boards[i]
		b.turn = -board.turn

		b.plyClock++

		if board.turn == BLACK {
			b.plyFull++
		}

		if b.move.flag&CAPTURE_MOVE == CAPTURE_MOVE ||
			board.pawns.TestBit(uint(b.move.from)) {
			b.plyClock = 0
		}

		b.history = append([]uint64(nil), board.history...)
		b.history = append(b.history, b.Hash())
	}

	return
}

func (board *Board) GenerateLegalMoves() (boards []Board) {

	boards = board.GenerateMoves()

	for i := len(boards) - 1; i >= 0; i-- {
		if boards[i].IsChecked(board.turn) {
			boards = append(boards[:i], boards[i+1:]...)
		}
	}

	return
}
