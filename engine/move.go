package engine

type MoveFlag uint8

const (
	NO_MOVE        MoveFlag = 0
	NORMAL_MOVE    MoveFlag = 1
	PROMOTION_MOVE MoveFlag = 1 << 1
	CASTLE_MOVE    MoveFlag = 1 << 2
	CAPTURE_MOVE   MoveFlag = 1 << 3
	ENPASSANT_MOVE MoveFlag = 1 << 4
)

type Move struct {
	flag     MoveFlag
	from     Square
	to       Square
	captured Piece
	promoted Piece
}

// UndoInfo stores the state needed to unmake a move
type UndoInfo struct {
	captured  Piece      // Piece that was captured (if any)
	enpassant Square     // Previous en passant square
	castle    CastleSide // Previous castling rights
	plyClock  uint       // Previous fifty-move counter
	hash      uint64     // Hash before the move (for instant restore)
}

// Helper methods for Move
func (m Move) IsCapture() bool {
	return m.flag&CAPTURE_MOVE != 0
}

func (m Move) IsPromotion() bool {
	return m.flag&PROMOTION_MOVE != 0
}

func (m Move) IsCastle() bool {
	return m.flag&CASTLE_MOVE != 0
}

func (m Move) IsEnpassant() bool {
	return m.flag&ENPASSANT_MOVE != 0
}

func (m Move) From() Square {
	return m.from
}

func (m Move) To() Square {
	return m.to
}

func (m Move) Captured() Piece {
	return m.captured
}

func (m Move) Promoted() Piece {
	return m.promoted
}

// NullMove represents no move
var NullMove = Move{flag: NO_MOVE}
