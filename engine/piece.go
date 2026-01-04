package engine

type Piece int8

const (
	BLACK_KING   Piece = -6
	BLACK_QUEEN  Piece = -5
	BLACK_ROOK   Piece = -4
	BLACK_BISHOP Piece = -3
	BLACK_KNIGHT Piece = -2
	BLACK_PAWN   Piece = -1
	NO_PIECE     Piece = 0
	WHITE_PAWN   Piece = 1
	WHITE_KNIGHT Piece = 2
	WHITE_BISHOP Piece = 3
	WHITE_ROOK   Piece = 4
	WHITE_QUEEN  Piece = 5
	WHITE_KING   Piece = 6
)

func (p Piece) Value() (score Score) {

	switch p.Abs() {
	case WHITE_KING:
		score = KING_SCORE
	case WHITE_QUEEN:
		score = QUEEN_SCORE
	case WHITE_ROOK:
		score = ROOK_SCORE
	case WHITE_BISHOP:
		score = BISHOP_SCORE
	case WHITE_KNIGHT:
		score = KNIGHT_SCORE
	case WHITE_PAWN:
		score = PAWN_SCORE
	default:
		score = 0
	}

	return
}

func PieceToLabel(p Piece) rune {

	switch p {
	case BLACK_KING:
		return 'k'
	case BLACK_QUEEN:
		return 'q'
	case BLACK_ROOK:
		return 'r'
	case BLACK_BISHOP:
		return 'b'
	case BLACK_KNIGHT:
		return 'n'
	case BLACK_PAWN:
		return 'p'
	case NO_PIECE:
		return '-'
	case WHITE_PAWN:
		return 'P'
	case WHITE_KNIGHT:
		return 'N'
	case WHITE_BISHOP:
		return 'B'
	case WHITE_ROOK:
		return 'R'
	case WHITE_QUEEN:
		return 'Q'
	case WHITE_KING:
		return 'K'
	}

	return '-'
}

func PieceToSymbol(p Piece) rune {

	switch p {
	case WHITE_KING:
		return '♔'
	case WHITE_QUEEN:
		return '♕'
	case WHITE_ROOK:
		return '♖'
	case WHITE_BISHOP:
		return '♗'
	case WHITE_KNIGHT:
		return '♘'
	case WHITE_PAWN:
		return '♙'
	case NO_PIECE:
		return '.'
	case BLACK_PAWN:
		return '♟'
	case BLACK_KNIGHT:
		return '♞'
	case BLACK_BISHOP:
		return '♝'
	case BLACK_ROOK:
		return '♜'
	case BLACK_QUEEN:
		return '♛'
	case BLACK_KING:
		return '♚'
	}

	return '.'
}

func LabelToPiece(l rune) Piece {

	switch l {
	case 'P':
		return WHITE_PAWN
	case 'N':
		return WHITE_KNIGHT
	case 'B':
		return WHITE_BISHOP
	case 'R':
		return WHITE_ROOK
	case 'Q':
		return WHITE_QUEEN
	case 'K':
		return WHITE_KING
	case 'p':
		return BLACK_PAWN
	case 'n':
		return BLACK_KNIGHT
	case 'b':
		return BLACK_BISHOP
	case 'r':
		return BLACK_ROOK
	case 'q':
		return BLACK_QUEEN
	case 'k':
		return BLACK_KING
	}

	return NO_PIECE
}

func (p Piece) Abs() Piece {
	if p > 0 {
		return p
	} else {
		return -p
	}
}

func (p Piece) Color() Color {

	if p == NO_PIECE {
		return 0
	}
	
	if p > 0 {
		return WHITE
	} else {
		return BLACK
	}
}

