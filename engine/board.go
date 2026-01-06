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
	hash      uint64 // Incrementally updated Zobrist hash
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

	for _, moveStr := range moves {
		if applied, err := board.ApplyMoveString(moveStr); err == nil {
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

// ParseMove parses a UCI move string and returns the matching legal move
func (board *Board) ParseMove(moveStr string) (Move, error) {
	moveStr = strings.ToLower(moveStr)
	legalMoves := board.GenerateLegalMoves()

	for _, move := range legalMoves {
		if MoveToUCI(move) == moveStr {
			return move, nil
		}
	}

	return NullMove, errors.New("move is not legal")
}

// ApplyMoveString parses and applies a UCI move, returning the new board state
func (board *Board) ApplyMoveString(moveStr string) (*Board, error) {
	move, err := board.ParseMove(moveStr)
	if err != nil {
		return nil, err
	}

	// Create a copy and apply the move
	newBoard := *board
	newBoard.MakeMove(move)

	// Update history for the new board
	newBoard.history = append([]uint64(nil), board.history...)
	newBoard.history = append(newBoard.history, newBoard.GetHash())

	return &newBoard, nil
}

// MoveToString converts a move to UCI string (deprecated, use MoveToUCI instead)
func (board *Board) MoveToString(move Move) string {
	return MoveToUCI(move)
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

// MakeMove applies a move to the board in-place and returns undo info
func (board *Board) MakeMove(move Move) UndoInfo {
	undo := UndoInfo{
		captured:  move.captured,
		enpassant: board.enpassant,
		castle:    board.castle,
		plyClock:  board.plyClock,
		hash:      board.hash,
	}

	from := move.from
	to := move.to
	piece := board.Piece(from)

	// Update hash incrementally - remove piece from source
	board.hash ^= ZorbrisPieceRandoms[pieceToHashIndex(piece)][from]

	// Handle capture - remove captured piece from hash
	if move.captured != NO_PIECE {
		if move.IsEnpassant() {
			// En passant: captured pawn is not on 'to' square
			var capturedSq Square
			if board.turn == WHITE {
				capturedSq = to - 8
			} else {
				capturedSq = to + 8
			}
			board.hash ^= ZorbrisPieceRandoms[pieceToHashIndex(move.captured)][capturedSq]
			board.RemovePiece(capturedSq)
		} else {
			board.hash ^= ZorbrisPieceRandoms[pieceToHashIndex(move.captured)][to]
		}
	}

	// Move the piece
	board.RemovePiece(from)

	// Handle promotion
	if move.IsPromotion() {
		board.SetPiece(move.promoted, to)
		board.hash ^= ZorbrisPieceRandoms[pieceToHashIndex(move.promoted)][to]
	} else {
		board.SetPiece(piece, to)
		board.hash ^= ZorbrisPieceRandoms[pieceToHashIndex(piece)][to]
	}

	// Handle castling move - also move the rook
	if move.IsCastle() {
		var rookFrom, rookTo Square
		if board.turn == WHITE {
			if to == G1 { // Kingside
				rookFrom, rookTo = H1, F1
			} else { // Queenside (C1)
				rookFrom, rookTo = A1, D1
			}
		} else {
			if to == G8 { // Kingside
				rookFrom, rookTo = H8, F8
			} else { // Queenside (C8)
				rookFrom, rookTo = A8, D8
			}
		}
		rook := board.Piece(rookFrom)
		board.hash ^= ZorbrisPieceRandoms[pieceToHashIndex(rook)][rookFrom]
		board.hash ^= ZorbrisPieceRandoms[pieceToHashIndex(rook)][rookTo]
		board.MovePiece(rookFrom, rookTo)
	}

	// Update en passant square
	board.enpassant = 0
	if piece.Abs() == WHITE_PAWN {
		if board.turn == WHITE && from+16 == to {
			// Check if enemy pawn can capture en passant
			if WHITE_PAWN_CAPTURE_MOVE[from+8]&board.pawns&board.blacks != 0 {
				board.enpassant = to - 8
			}
		} else if board.turn == BLACK && from-16 == to {
			if BLACK_PAWN_CAPTURE_MOVE[from-8]&board.pawns&board.whites != 0 {
				board.enpassant = to + 8
			}
		}
	}

	// Update hash for en passant change
	if undo.enpassant != 0 {
		board.hash ^= ZorbristSquareRandoms[undo.enpassant]
	}
	if board.enpassant != 0 {
		board.hash ^= ZorbristSquareRandoms[board.enpassant]
	}

	// Update castling rights
	board.updateCastleRightsForMove(from, to)

	// Update hash for castle rights change
	for i := CastleSide(0); i < 4; i++ {
		oldHas := undo.castle&(1<<i) != 0
		newHas := board.castle&(1<<i) != 0
		if oldHas != newHas {
			board.hash ^= ZorbrisCastleRandoms[i]
		}
	}

	// Update ply counters
	board.plyClock++
	if move.IsCapture() || piece.Abs() == WHITE_PAWN {
		board.plyClock = 0
	}
	if board.turn == BLACK {
		board.plyFull++
	}

	// Toggle turn
	board.turn = -board.turn
	board.hash ^= ZorbristWhiteTurnRandom

	// Store the move
	board.move = move

	return undo
}

// UnmakeMove restores the board to the state before the move
func (board *Board) UnmakeMove(move Move, undo UndoInfo) {
	from := move.from
	to := move.to

	// Toggle turn back
	board.turn = -board.turn

	// Restore the piece to its original position
	if move.IsPromotion() {
		// Restore a pawn, not the promoted piece
		if board.turn == WHITE {
			board.SetPiece(WHITE_PAWN, from)
		} else {
			board.SetPiece(BLACK_PAWN, from)
		}
		board.RemovePiece(to)
	} else {
		piece := board.Piece(to)
		board.RemovePiece(to)
		board.SetPiece(piece, from)
	}

	// Restore captured piece
	if move.captured != NO_PIECE {
		if move.IsEnpassant() {
			var capturedSq Square
			if board.turn == WHITE {
				capturedSq = to - 8
			} else {
				capturedSq = to + 8
			}
			board.SetPiece(move.captured, capturedSq)
		} else {
			board.SetPiece(move.captured, to)
		}
	}

	// Restore rook for castling
	if move.IsCastle() {
		var rookFrom, rookTo Square
		if board.turn == WHITE {
			if to == G1 {
				rookFrom, rookTo = H1, F1
			} else {
				rookFrom, rookTo = A1, D1
			}
		} else {
			if to == G8 {
				rookFrom, rookTo = H8, F8
			} else {
				rookFrom, rookTo = A8, D8
			}
		}
		// Move rook back: from rookTo to rookFrom
		board.MovePiece(rookTo, rookFrom)
	}

	// Restore state from undo info
	board.enpassant = undo.enpassant
	board.castle = undo.castle
	board.plyClock = undo.plyClock
	board.hash = undo.hash

	// Restore plyFull
	if board.turn == BLACK {
		board.plyFull--
	}
}

// updateCastleRightsForMove updates castling rights based on piece movement
func (board *Board) updateCastleRightsForMove(from, to Square) {
	// King moves - lose all castling rights for that side
	if from == E1 || to == E1 {
		board.SetCastleRight(KING_SIDE, WHITE, false)
		board.SetCastleRight(QUEEN_SIDE, WHITE, false)
	}
	if from == E8 || to == E8 {
		board.SetCastleRight(KING_SIDE, BLACK, false)
		board.SetCastleRight(QUEEN_SIDE, BLACK, false)
	}

	// Rook moves or captures - lose castling rights for that corner
	if from == H1 || to == H1 {
		board.SetCastleRight(KING_SIDE, WHITE, false)
	}
	if from == A1 || to == A1 {
		board.SetCastleRight(QUEEN_SIDE, WHITE, false)
	}
	if from == H8 || to == H8 {
		board.SetCastleRight(KING_SIDE, BLACK, false)
	}
	if from == A8 || to == A8 {
		board.SetCastleRight(QUEEN_SIDE, BLACK, false)
	}
}

// pieceToHashIndex converts a piece to its Zobrist hash index (0-11)
func pieceToHashIndex(p Piece) int {
	// Pieces: -6 to +6 (excluding 0)
	// Map to: 0-11
	if p > 0 {
		return int(p - 1) // WHITE_PAWN(1) -> 0, WHITE_KING(6) -> 5
	}
	return int(-p + 5) // BLACK_PAWN(-1) -> 6, BLACK_KING(-6) -> 11
}

// InitHash computes the initial hash for the board (call after loading position)
func (board *Board) InitHash() {
	board.hash = board.computeFullHash()
}

// computeFullHash computes the full Zobrist hash (used for initialization)
func (board *Board) computeFullHash() uint64 {
	hash := uint64(0)

	if board.turn == WHITE {
		hash ^= ZorbristWhiteTurnRandom
	}

	for i := CastleSide(0); i < 4; i++ {
		if board.castle&(1<<i) != 0 {
			hash ^= ZorbrisCastleRandoms[i]
		}
	}

	if board.enpassant != 0 {
		hash ^= ZorbristSquareRandoms[board.enpassant]
	}

	occupied := board.whites | board.blacks
	for occupied != 0 {
		square := Square(occupied.Pop())
		piece := board.Piece(square)
		if piece != NO_PIECE {
			hash ^= ZorbrisPieceRandoms[pieceToHashIndex(piece)][square]
		}
	}

	return hash
}

// GetHash returns the current hash (uses incremental hash if available)
func (board *Board) GetHash() uint64 {
	if board.hash != 0 {
		return board.hash
	}
	return board.Hash() // Fallback to old method
}

// NullMoveUndo stores info needed to unmake a null move
type NullMoveUndo struct {
	enpassant Square
	hash      uint64
}

// MakeNullMove makes a "null move" (passing the turn without moving)
// Used for null move pruning
func (board *Board) MakeNullMove() NullMoveUndo {
	undo := NullMoveUndo{
		enpassant: board.enpassant,
		hash:      board.hash,
	}

	// Clear en passant
	if board.enpassant != 0 {
		board.hash ^= ZorbristSquareRandoms[board.enpassant]
		board.enpassant = 0
	}

	// Toggle turn
	board.turn = -board.turn
	board.hash ^= ZorbristWhiteTurnRandom

	return undo
}

// UnmakeNullMove restores the board after a null move
func (board *Board) UnmakeNullMove(undo NullMoveUndo) {
	board.turn = -board.turn
	board.enpassant = undo.enpassant
	board.hash = undo.hash
}

// HasNonPawnMaterial returns true if the side to move has non-pawn material
// Used to avoid null move pruning in zugzwang-prone positions
func (board *Board) HasNonPawnMaterial() bool {
	occ := board.Occupied(board.turn)
	nonPawn := (board.knights | board.bishops | board.rooks | board.queens) & occ
	return nonPawn != 0
}
