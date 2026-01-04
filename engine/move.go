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
