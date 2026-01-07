package engine

func (board *Board) KingBitboardMoves(from Square) Bitboard {
	return KING_MOVE[uint(from)] &^ board.Occupied(board.turn)
}

func (board *Board) KnightBitboardMoves(from Square) Bitboard {
	return KNIGHT_MOVE[uint(from)] &^ board.Occupied(board.turn)
}

func (board *Board) RookBitboardMoves(from Square) Bitboard {
	occupied := board.whites | board.blacks
	fromFile := int(from.File())
	fromRank := int(from.Rank())
	
	var moves Bitboard
	
	// North (increasing rank)
	for r := fromRank + 1; r < 8; r++ {
		sq := ToSquare(fromFile, r)
		moves.SetBit(uint(sq))
		if occupied.TestBit(uint(sq)) {
			break
		}
	}
	
	// South (decreasing rank)
	for r := fromRank - 1; r >= 0; r-- {
		sq := ToSquare(fromFile, r)
		moves.SetBit(uint(sq))
		if occupied.TestBit(uint(sq)) {
			break
		}
	}
	
	// East (increasing file)
	for f := fromFile + 1; f < 8; f++ {
		sq := ToSquare(f, fromRank)
		moves.SetBit(uint(sq))
		if occupied.TestBit(uint(sq)) {
			break
		}
	}
	
	// West (decreasing file)
	for f := fromFile - 1; f >= 0; f-- {
		sq := ToSquare(f, fromRank)
		moves.SetBit(uint(sq))
		if occupied.TestBit(uint(sq)) {
			break
		}
	}
	
	return moves &^ board.Occupied(board.turn)
}

func (board *Board) BishopBitboardMoves(from Square) Bitboard {
	occupied := board.whites | board.blacks
	fromFile := int(from.File())
	fromRank := int(from.Rank())
	
	var moves Bitboard
	
	// Northeast (increasing rank and file)
	for r, f := fromRank+1, fromFile+1; r < 8 && f < 8; r, f = r+1, f+1 {
		sq := ToSquare(f, r)
		moves.SetBit(uint(sq))
		if occupied.TestBit(uint(sq)) {
			break
		}
	}
	
	// Northwest (increasing rank, decreasing file)
	for r, f := fromRank+1, fromFile-1; r < 8 && f >= 0; r, f = r+1, f-1 {
		sq := ToSquare(f, r)
		moves.SetBit(uint(sq))
		if occupied.TestBit(uint(sq)) {
			break
		}
	}
	
	// Southeast (decreasing rank, increasing file)
	for r, f := fromRank-1, fromFile+1; r >= 0 && f < 8; r, f = r-1, f+1 {
		sq := ToSquare(f, r)
		moves.SetBit(uint(sq))
		if occupied.TestBit(uint(sq)) {
			break
		}
	}
	
	// Southwest (decreasing rank and file)
	for r, f := fromRank-1, fromFile-1; r >= 0 && f >= 0; r, f = r-1, f-1 {
		sq := ToSquare(f, r)
		moves.SetBit(uint(sq))
		if occupied.TestBit(uint(sq)) {
			break
		}
	}
	
	return moves &^ board.Occupied(board.turn)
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

			if (from >= A7 && from <= H7) && !occupied.TestBit(uint(from-16)) {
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

			if (from >= A2 && from <= H2) && !occupied.TestBit(uint(from+16)) {
				result.SetBit(uint(from) + 16)
			}
		}

		result |= board.PawnCaptureBitboardMoves(from) & board.blacks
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

// BitboardToMoves converts a bitboard of target squares to Move slice
func (board *Board) BitboardToMoves(from Square, targets Bitboard, moves *[]Move) {
	piece := board.Piece(from)

	for targets != 0 {
		to := Square(targets.Pop())
		captured := board.Piece(to)

		flag := NORMAL_MOVE
		if captured != NO_PIECE {
			flag |= CAPTURE_MOVE
		}

		// Check for pawn promotion
		if piece.Abs() == WHITE_PAWN && (to >= A8 || to <= H1) {
			// Generate all promotion moves
			for _, promo := range []Piece{WHITE_QUEEN, WHITE_ROOK, WHITE_BISHOP, WHITE_KNIGHT} {
				if board.turn == BLACK {
					promo = -promo
				}
				*moves = append(*moves, Move{
					flag:     flag | PROMOTION_MOVE,
					from:     from,
					to:       to,
					captured: captured,
					promoted: promo,
				})
			}
		} else {
			*moves = append(*moves, Move{
				flag:     flag,
				from:     from,
				to:       to,
				captured: captured,
				promoted: NO_PIECE,
			})
		}
	}
}

// GenerateEnpassantMoves adds en passant moves to the move list
func (board *Board) GenerateEnpassantMoves(moves *[]Move) {
	if board.enpassant == 0 {
		return
	}

	var attackers Bitboard
	var captured Piece

	if board.turn == WHITE {
		attackers = BLACK_PAWN_CAPTURE_MOVE[board.enpassant] & board.pawns & board.whites
		captured = BLACK_PAWN
	} else {
		attackers = WHITE_PAWN_CAPTURE_MOVE[board.enpassant] & board.pawns & board.blacks
		captured = WHITE_PAWN
	}

	for attackers != 0 {
		from := Square(attackers.Pop())
		*moves = append(*moves, Move{
			flag:     CAPTURE_MOVE | ENPASSANT_MOVE | NORMAL_MOVE,
			from:     from,
			to:       board.enpassant,
			captured: captured,
			promoted: NO_PIECE,
		})
	}
}

// GenerateCastlingMoves adds castling moves to the move list
func (board *Board) GenerateCastlingMoves(moves *[]Move) {
	occupied := board.whites | board.blacks

	if board.turn == WHITE {
		// Kingside castling
		if board.HasCastleRight(KING_SIDE, WHITE) {
			checkRange := Bitboard(0x70) // E1, F1, G1
			if SET_MASK[E1] == occupied&checkRange && board.AttackersToSquares(checkRange, BLACK) == 0 {
				*moves = append(*moves, Move{
					flag:     CASTLE_MOVE | NORMAL_MOVE,
					from:     E1,
					to:       G1,
					captured: NO_PIECE,
					promoted: NO_PIECE,
				})
			}
		}
		// Queenside castling
		if board.HasCastleRight(QUEEN_SIDE, WHITE) {
			checkRange := Bitboard(0x1c) // C1, D1, E1
			emptyRange := Bitboard(0x0e) // B1, C1, D1 must be empty
			if occupied&emptyRange == 0 && SET_MASK[E1]&occupied != 0 && board.AttackersToSquares(checkRange, BLACK) == 0 {
				*moves = append(*moves, Move{
					flag:     CASTLE_MOVE | NORMAL_MOVE,
					from:     E1,
					to:       C1,
					captured: NO_PIECE,
					promoted: NO_PIECE,
				})
			}
		}
	} else {
		// Kingside castling
		if board.HasCastleRight(KING_SIDE, BLACK) {
			checkRange := Bitboard(0x7000000000000000) // E8, F8, G8
			if SET_MASK[E8] == occupied&checkRange && board.AttackersToSquares(checkRange, WHITE) == 0 {
				*moves = append(*moves, Move{
					flag:     CASTLE_MOVE | NORMAL_MOVE,
					from:     E8,
					to:       G8,
					captured: NO_PIECE,
					promoted: NO_PIECE,
				})
			}
		}
		// Queenside castling
		if board.HasCastleRight(QUEEN_SIDE, BLACK) {
			checkRange := Bitboard(0x1c00000000000000) // C8, D8, E8
			emptyRange := Bitboard(0x0e00000000000000) // B8, C8, D8 must be empty
			if occupied&emptyRange == 0 && SET_MASK[E8]&occupied != 0 && board.AttackersToSquares(checkRange, WHITE) == 0 {
				*moves = append(*moves, Move{
					flag:     CASTLE_MOVE | NORMAL_MOVE,
					from:     E8,
					to:       C8,
					captured: NO_PIECE,
					promoted: NO_PIECE,
				})
			}
		}
	}
}

// GenerateMoves generates all pseudo-legal moves (may leave king in check)
func (board *Board) GenerateMoves() []Move {
	moves := make([]Move, 0, 64) // Pre-allocate for typical move count

	// Generate piece moves
	for occupied := board.Occupied(board.turn); occupied != 0; {
		from := Square(occupied.Pop())
		fromMask := SET_MASK[from]

		var targets Bitboard

		if fromMask&board.kings != 0 {
			targets = board.KingBitboardMoves(from)
		} else if fromMask&board.knights != 0 {
			targets = board.KnightBitboardMoves(from)
		} else if fromMask&board.bishops != 0 {
			targets = board.BishopBitboardMoves(from)
		} else if fromMask&board.rooks != 0 {
			targets = board.RookBitboardMoves(from)
		} else if fromMask&board.queens != 0 {
			targets = board.QueenBitboardMoves(from)
		} else if fromMask&board.pawns != 0 {
			targets = board.PawnBitboardMoves(from)
		}

		board.BitboardToMoves(from, targets, &moves)
	}

	// Generate en passant moves
	board.GenerateEnpassantMoves(&moves)

	// Generate castling moves
	board.GenerateCastlingMoves(&moves)

	return moves
}

// GenerateCaptures generates only capture moves (for quiescence search)
func (board *Board) GenerateCaptures() []Move {
	moves := make([]Move, 0, 32)
	enemyPieces := board.Occupied(-board.turn)

	// Generate piece captures
	for occupied := board.Occupied(board.turn); occupied != 0; {
		from := Square(occupied.Pop())
		fromMask := SET_MASK[from]

		var targets Bitboard

		if fromMask&board.kings != 0 {
			targets = board.KingBitboardMoves(from) & enemyPieces
		} else if fromMask&board.knights != 0 {
			targets = board.KnightBitboardMoves(from) & enemyPieces
		} else if fromMask&board.bishops != 0 {
			targets = board.BishopBitboardMoves(from) & enemyPieces
		} else if fromMask&board.rooks != 0 {
			targets = board.RookBitboardMoves(from) & enemyPieces
		} else if fromMask&board.queens != 0 {
			targets = board.QueenBitboardMoves(from) & enemyPieces
		} else if fromMask&board.pawns != 0 {
			// For pawns, only include captures (diagonal moves to enemy pieces)
			targets = board.PawnCaptureBitboardMoves(from) & enemyPieces
			// Also include promotions (pawn reaching last rank)
			pawnMoves := board.PawnBitboardMoves(from)
			if board.turn == WHITE {
				targets |= pawnMoves & RANK_MASK[7] // Rank 8 for white
			} else {
				targets |= pawnMoves & RANK_MASK[0] // Rank 1 for black
			}
		}

		board.BitboardToMoves(from, targets, &moves)
	}

	// Include en passant captures
	board.GenerateEnpassantMoves(&moves)

	return moves
}

// GenerateLegalMoves generates all legal moves
func (board *Board) GenerateLegalMoves() []Move {
	pseudoLegal := board.GenerateMoves()
	legal := make([]Move, 0, len(pseudoLegal))

	for _, move := range pseudoLegal {
		undo := board.MakeMove(move)
		if !board.IsChecked(-board.turn) {
			legal = append(legal, move)
		}
		board.UnmakeMove(move, undo)
	}

	return legal
}

// CountLegalMoves counts legal moves without allocating a slice
func (board *Board) CountLegalMoves() int {
	pseudoLegal := board.GenerateMoves()
	count := 0

	for _, move := range pseudoLegal {
		undo := board.MakeMove(move)
		if !board.IsChecked(-board.turn) {
			count++
		}
		board.UnmakeMove(move, undo)
	}

	return count
}

// HasLegalMoves returns true if there are any legal moves
func (board *Board) HasLegalMoves() bool {
	pseudoLegal := board.GenerateMoves()

	for _, move := range pseudoLegal {
		undo := board.MakeMove(move)
		if !board.IsChecked(-board.turn) {
			board.UnmakeMove(move, undo)
			return true
		}
		board.UnmakeMove(move, undo)
	}

	return false
}

// MoveEquals checks if two moves are the same
func MoveEquals(m1, m2 Move) bool {
	return m1.from == m2.from && m1.to == m2.to && m1.promoted == m2.promoted
}

// FilterCaptures filters moves to only captures
func FilterCaptures(moves []Move) []Move {
	filtered := make([]Move, 0, len(moves))
	for _, m := range moves {
		if m.IsCapture() {
			filtered = append(filtered, m)
		}
	}
	return filtered
}

// FilterPromotions filters moves to only promotions
func FilterPromotions(moves []Move) []Move {
	filtered := make([]Move, 0, len(moves))
	for _, m := range moves {
		if m.IsPromotion() {
			filtered = append(filtered, m)
		}
	}
	return filtered
}

// FilterCastles filters moves to only castles
func FilterCastles(moves []Move) []Move {
	filtered := make([]Move, 0, len(moves))
	for _, m := range moves {
		if m.IsCastle() {
			filtered = append(filtered, m)
		}
	}
	return filtered
}

// FilterEnpassant filters moves to only en passant
func FilterEnpassant(moves []Move) []Move {
	filtered := make([]Move, 0, len(moves))
	for _, m := range moves {
		if m.IsEnpassant() {
			filtered = append(filtered, m)
		}
	}
	return filtered
}
