package engine

import (
	"errors"
	"fmt"
	"strings"
)

type Color int8

type CastleSide uint8

type Board struct {
	whites    Bitboard
	blacks    Bitboard
	pawns     Bitboard
	knights   Bitboard
	bishops   Bitboard
	rooks     Bitboard
	queens    Bitboard
	kings     Bitboard
	enpassant Square
	turn      Color
	castle    CastleSide
	plyClock  uint
	plyFull   uint
	move      Move
	history   []uint64
}

const (
	BLACK Color = -1
	WHITE Color = 1
)

const (
	KING_SIDE  CastleSide = 1
	QUEEN_SIDE CastleSide = 1 << 1
)

const INITIAL_FEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

//func (board *Board) Clone() *Board {
//
//	clone := *board
//	clone.hashhist = board.hashhist.Clone()
//	return &clone
//}

func (board *Board) Toggle() *Board {
	board.turn *= -1
	return board
}

func (board *Board) LoadBoard(fen string) error {

	board.pawns = 0
	board.knights = 0
	board.bishops = 0
	board.rooks = 0
	board.queens = 0
	board.kings = 0
	board.whites = 0
	board.blacks = 0
	board.enpassant = 0
	board.turn = 0
	board.plyClock = 0
	board.castle = 0
	board.plyFull = 0
	board.move.flag = NO_MOVE
	board.move.from = A1
	board.move.to = A1
	board.move.promoted = NO_PIECE
	board.move.captured = NO_PIECE

	var pieces string
	var turn string
	var castles string
	var enpassant string
	var plyClock int
	var plyFull int

	fmt.Sscanf(fen, "%s %s %s %s %d %d", &pieces, &turn, &castles, &enpassant, &plyClock, &plyFull)

	for j, k := 0, 0; j < 8; j++ {
		for i := 0; i < 8; i++ {
			if k == len(pieces) {
				return errors.New("Unexpected FEN termination")
			}

			if pieces[k] == '/' {
				k++
				j--
				break
			}

			if pieces[k] >= '0' && pieces[k] <= '9' {
				i += int(pieces[k]-'0') - 1
			} else if LabelToPiece(rune(pieces[k])) != NO_PIECE {
				board.SetPiece(LabelToPiece(rune(pieces[k])), ToSquare(i, 7-j))
			} else {
				return errors.New("Bad symbol in FEN")
			}
			k++
		}
	}

	switch turn {
	case "w":
		board.turn = WHITE
	case "b":
		board.turn = BLACK
	default:
		return errors.New("Bad symbol in FEN")
	}

	if castles != "-" {
		if strings.Contains(castles, "K") {
			board.castle |= 1
		}
		if strings.Contains(castles, "Q") {
			board.castle |= 1 << 1
		}
		if strings.Contains(castles, "k") {
			board.castle |= 1 << 2
		}
		if strings.Contains(castles, "q") {
			board.castle |= 1 << 3
		}
	}

	if enpassant == "-" {
		board.enpassant = 0
	} else {
		board.enpassant, _ = LabelToSquare(enpassant)
	}

	board.plyClock = uint(plyClock)

	board.plyFull = uint(plyFull)

	return nil
}

func (board *Board) SaveBoard() string {

	pieces := ""
	for rank := 7; rank >= 0; rank-- {
		fileStr := ""
		empty := 0

		for file := 0; file < 8; file++ {

			p := board.Piece(ToSquare(file, rank))

			if p == NO_PIECE {
				empty++
				continue
			}

			if empty > 0 {
				fileStr += string('0' + empty)
				empty = 0
			}

			fileStr += string(PieceToLabel(p))
		}

		if empty > 0 {
			fileStr += string('0' + empty)
		}

		pieces += fileStr

		if rank > 0 {
			pieces += "/"
		}
	}

	turn := ""
	if board.turn == WHITE {
		turn = "w"
	} else {
		turn = "b"
	}

	castles := ""
	if board.HasCastleRight(KING_SIDE, WHITE) {
		castles += "K"
	}
	if board.HasCastleRight(QUEEN_SIDE, WHITE) {
		castles += "Q"
	}
	if board.HasCastleRight(KING_SIDE, BLACK) {
		castles += "k"
	}
	if board.HasCastleRight(QUEEN_SIDE, BLACK) {
		castles += "q"
	}
	if castles == "" {
		castles = "-"
	}

	enpassant := "-"
	if board.enpassant != 0 {
		enpassant = strings.ToLower(SquareToLabel(board.enpassant))
	}

	return fmt.Sprintf("%s %s %s %s %d %d", pieces, turn, castles, enpassant, board.plyClock, board.plyFull)
}

func (board *Board) ApplyMoveSeq(seq string) *Board {

	moves := strings.Fields(strings.TrimSpace(seq))

	for _, move := range moves {
		if applied, err := board.MakeStringToMove(move); err == nil {
			*board = *applied
		} else {
			panic(err)
		}
	}

	return board
}

func (board *Board) SetPiece(p Piece, s Square) *Board {

	if p == NO_PIECE {
		return board
	}

	board.RemovePiece(s)

	square := uint(s)

	if p > 0 {
		board.whites.SetBit(square)
	} else {
		board.blacks.SetBit(square)
	}

	if p < 0 {
		p = -p
	}

	switch p {
	case WHITE_PAWN:
		board.pawns.SetBit(square)
	case WHITE_KING:
		board.kings.SetBit(square)
	case WHITE_BISHOP:
		board.bishops.SetBit(square)
	case WHITE_QUEEN:
		board.queens.SetBit(square)
	case WHITE_ROOK:
		board.rooks.SetBit(square)
	case WHITE_KNIGHT:
		board.knights.SetBit(square)
	}

	return board
}

func (board *Board) Piece(s Square) (p Piece) {

	square := uint(s)

	p = NO_PIECE

	if !(board.whites | board.blacks).TestBit(square) {
		return
	}

	if board.kings.TestBit(square) {
		p = WHITE_KING
	} else if board.pawns.TestBit(square) {
		p = WHITE_PAWN
	} else if board.rooks.TestBit(square) {
		p = WHITE_ROOK
	} else if board.queens.TestBit(square) {
		p = WHITE_QUEEN
	} else if board.bishops.TestBit(square) {
		p = WHITE_BISHOP
	} else if board.knights.TestBit(square) {
		p = WHITE_KNIGHT
	}

	if board.blacks.TestBit(square) {
		p = -p
	}

	return
}

func (board *Board) HasCastleRight(castle CastleSide, side Color) bool {

	if side == WHITE && castle&board.castle == castle {
		return true
	}

	if side == BLACK && castle&(board.castle>>2) == castle {
		return true
	}

	return false
}

func (board *Board) SetCastleRight(castle CastleSide, side Color, right bool) {

	i := CastleSide(4)

	if side == WHITE {
		if castle == KING_SIDE {
			i = 0
		} else {
			i = 1
		}
	} else {
		if castle == KING_SIDE {
			i = 2
		} else {
			i = 3
		}
	}

	if i < 4 {
		if right {
			board.castle |= CastleSide(1) << i
		} else {
			board.castle &= ^(CastleSide(1) << i)
		}
	}
}

func (board *Board) CountPiece(p Piece) uint {

	var side Bitboard

	if p > 0 {
		side = board.whites
	} else {
		side = board.blacks
		p = -p
	}

	var pieces Bitboard

	switch p {
	case WHITE_PAWN:
		pieces = board.pawns
	case WHITE_KING:
		pieces = board.kings
	case WHITE_BISHOP:
		pieces = board.bishops
	case WHITE_QUEEN:
		pieces = board.queens
	case WHITE_ROOK:
		pieces = board.rooks
	case WHITE_KNIGHT:
		pieces = board.knights
	}

	return (pieces & side).PopCount()
}

func (board *Board) RemovePiece(sq Square) *Board {

	square := uint(sq)
	board.whites.ClearBit(square)
	board.blacks.ClearBit(square)
	board.pawns.ClearBit(square)
	board.kings.ClearBit(square)
	board.bishops.ClearBit(square)
	board.queens.ClearBit(square)
	board.rooks.ClearBit(square)
	board.knights.ClearBit(square)

	return board
}

func (board *Board) MovePiece(from Square, to Square) *Board {

	board.SetPiece(board.Piece(from), to)
	board.RemovePiece(from)

	return board
}

func (board *Board) Occupied(turn Color) Bitboard {

	if turn == WHITE {
		return board.whites
	} else {
		return board.blacks
	}
}

func (board *Board) Equals(b *Board) bool {
	return board.whites == b.whites &&
		board.blacks == b.blacks &&
		board.castle == b.castle &&
		board.kings == b.kings &&
		board.pawns == b.pawns &&
		board.knights == b.knights &&
		board.queens == b.queens &&
		board.rooks == b.rooks &&
		board.bishops == b.bishops &&
		board.turn == b.turn &&
		board.enpassant == b.enpassant
}

func (board *Board) MakeStringToMove(move string) (*Board, error) {

	possibleMoves := board.GenerateLegalMoves()
	possible := false
	var result *Board

	for i := range possibleMoves {

		if strings.ToLower(board.MakeMoveToString(&possibleMoves[i])) == strings.ToLower(move) {
			possible = true
			result = &possibleMoves[i]
			break
		}
	}

	if !possible {
		return nil, errors.New("Move is not possible")
	}

	return result, nil
}

func (board *Board) MakeMoveToString(next *Board) string {

	promotion := ""
	if next.move.promoted != NO_PIECE {
		promotion = fmt.Sprintf("%c", PieceToLabel(next.move.promoted))
	}
	return strings.ToLower(SquareToLabel(next.move.from)+SquareToLabel(next.move.to)) + promotion
}

func (board *Board) Print() *Board {

	info := []string{}

	if board.turn == WHITE {
		info = append(info, "White's turn "+string(PieceToSymbol(WHITE_KING)))
	} else {
		info = append(info, "Black's turn "+string(PieceToSymbol(BLACK_KING)))
	}

	castles := ""

	if board.castle&1 == 1 {
		castles += "wk "
	}

	if board.castle>>1&1 == 1 {
		castles += "wq "
	}

	if board.castle>>2&1 == 1 {
		castles += "bk "
	}

	if board.castle>>3&1 == 1 {
		castles += "bq "
	}

	if len(castles) > 0 {
		info = append(info, "castle "+castles)
	}

	if board.enpassant > A1 && board.enpassant < H8 {
		info = append(info, "enpassant on "+SquareToLabel(board.enpassant))
	}

	info = append(info, "ply full "+fmt.Sprintf("%v", board.plyFull))

	info = append(info, "ply clock "+fmt.Sprintf("%v", board.plyClock))

	//if board.hashhist != nil && len(board.hashhist) > 0 {
	//	fmt.Println("hashhist: ", board.LineString())
	//}

	for i := 7; i >= 0; i-- {
		fmt.Print(i+1, " ")
		for j := 0; j < 8; j++ {
			fmt.Printf("%c ", PieceToSymbol(board.Piece(ToSquare(j, i))))
		}

		if 7-i < len(info) {
			fmt.Printf(" %s", info[7-i])
		}

		fmt.Println()
	}

	fmt.Print("  ")

	for j := 0; j < 8; j++ {
		fmt.Printf("%c ", 'a'+j)
	}

	fmt.Println()

	return board
}

func (board *Board) Turn() Color {

	return board.turn
}

func (board *Board) TurnIndex() int {

	if board.turn == WHITE {
		return 1
	} else {
		return 0
	}
}
