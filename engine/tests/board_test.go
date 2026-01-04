package tests

import (
	"testing"
	. "trippy/engine"
)

func TestBoard_LoadBoard(t *testing.T) {

	var b Board

	if err := b.LoadBoard("THIS IS GARBAGE"); err == nil {
		t.Errorf("Expected reporting error for garbage input")
	}

	if err := b.LoadBoard(INITIAL_FEN); err != nil {
		t.Errorf("Expected to load the FEN")
	} else {

		if (b.Occupied(WHITE)).PopCount() != 16 {
			t.Errorf("Expected 16 pieces for white")
		}
		if b.CountPiece(WHITE_PAWN) != 8 {
			t.Errorf("Expected 8 pawns white")
		}
		if b.CountPiece(WHITE_ROOK) != 2 {
			t.Errorf("Expected 2 rooks for white")
		}
		if b.CountPiece(WHITE_QUEEN) != 1 {
			t.Errorf("Expected 1 queen white")
		}
		if b.CountPiece(WHITE_KNIGHT) != 2 {
			t.Errorf("Expected 2 knights for white")
		}
		if b.CountPiece(WHITE_BISHOP) != 2 {
			t.Errorf("Expected 2 bishops for white")
		}
		if b.CountPiece(WHITE_KING) != 1 {
			t.Errorf("Expected 1 king white")
		}

		if (b.Occupied(BLACK)).PopCount() != 16 {
			t.Errorf("Expected 16 pieces for black")
		}
		if b.CountPiece(BLACK_PAWN) != 8 {
			t.Errorf("Expected 8 pawns black")
		}
		if b.CountPiece(BLACK_ROOK) != 2 {
			t.Errorf("Expected 2 rooks for black")
		}
		if b.CountPiece(BLACK_QUEEN) != 1 {
			t.Errorf("Expected 1 queen black")
		}
		if b.CountPiece(BLACK_KNIGHT) != 2 {
			t.Errorf("Expected 2 knights for black")
		}
		if b.CountPiece(BLACK_BISHOP) != 2 {
			t.Errorf("Expected 2 bishops for black")
		}
		if b.CountPiece(BLACK_KING) != 1 {
			t.Errorf("Expected 1 king black")
		}

		if !b.HasCastleRight(KING_SIDE, WHITE) {
			t.Errorf("Expected king side castle right for white")
		}
		if !b.HasCastleRight(QUEEN_SIDE, WHITE) {
			t.Errorf("Expected queen side castle right for white")
		}
		if !b.HasCastleRight(KING_SIDE, BLACK) {
			t.Errorf("Expected king side castle right for black")
		}
		if !b.HasCastleRight(QUEEN_SIDE, BLACK) {
			t.Errorf("Expected queen side castle right for black")
		}
	}
}

func TestBoard_OccupiedSide(t *testing.T) {

	var b Board

	b.SetPiece(WHITE_KING, E1)
	if b.Occupied(WHITE) != SET_MASK[uint(E1)] {
		t.Errorf("Expected a king for white in E1")
	}

	b.SetPiece(BLACK_KING, E8)
	if b.Occupied(BLACK) != SET_MASK[uint(E8)] {
		t.Errorf("Expected a king for black in E8")
	}
}

func TestBoard_SetPiece(t *testing.T) {

	var b Board

	b.SetPiece(WHITE_KING, E1)
	if b.Piece(E1) != WHITE_KING {
		t.Errorf("Expected a king for white in E1")
	}

	b.SetPiece(BLACK_KING, E8)
	if b.Piece(E8) != BLACK_KING {
		t.Errorf("Expected a king for black in E8")
	}

	b.SetPiece(WHITE_QUEEN, A1)
	if b.Piece(A1) != WHITE_QUEEN {
		t.Errorf("Expected a queen for white in A1")
	}

	b.SetPiece(BLACK_KING, A8)
	if b.Piece(A8) != BLACK_KING {
		t.Errorf("Expected a king for black in A8")
	}
}

func TestBoard_Piece(t *testing.T) {

	var b Board

	b.SetPiece(WHITE_KING, E1)
	if b.Piece(E1) != WHITE_KING {
		t.Errorf("Expected a king for white in E1")
	}

	b.SetPiece(BLACK_KING, E8)
	if b.Piece(E8) != BLACK_KING {
		t.Errorf("Expected a king for black in E8")
	}

	b.SetPiece(WHITE_QUEEN, A1)
	if b.Piece(A1) != WHITE_QUEEN {
		t.Errorf("Expected a queen for white in A1")
	}

	b.SetPiece(BLACK_QUEEN, A8)
	if b.Piece(A8) != BLACK_QUEEN {
		t.Errorf("Expected a king for black in A8")
	}

	if b.Piece(F2) != NO_PIECE {
		t.Errorf("Expected no piece in F2")
	}

}

func TestBoard_RemovePiece(t *testing.T) {
	var b Board

	b.SetPiece(WHITE_KING, E1)
	b.RemovePiece(E1)
	if b.Piece(E1) != NO_PIECE {
		t.Errorf("Expected no king for white in E1")
	}

	b.SetPiece(BLACK_KING, E8)
	b.RemovePiece(E8)
	if b.Piece(E8) != NO_PIECE {
		t.Errorf("Expected no king for black in E8")
	}

	b.SetPiece(WHITE_QUEEN, A1)
	b.RemovePiece(A1)
	if b.Piece(A1) != NO_PIECE {
		t.Errorf("Expected no queen for white in A1")
	}

	b.SetPiece(BLACK_QUEEN, A8)
	b.RemovePiece(A8)
	if b.Piece(A8) != NO_PIECE {
		t.Errorf("Expected no king for black in A8")
	}
}

func TestBoard_CountPiece(t *testing.T) {

	var b Board

	b.SetPiece(WHITE_KING, E1)
	b.SetPiece(WHITE_QUEEN, D1)
	b.SetPiece(WHITE_PAWN, A2)
	b.SetPiece(WHITE_PAWN, E4)
	b.SetPiece(WHITE_PAWN, D4)
	b.SetPiece(WHITE_ROOK, A1)
	b.SetPiece(WHITE_ROOK, H1)
	b.SetPiece(WHITE_BISHOP, B1)
	b.SetPiece(WHITE_BISHOP, G1)
	b.SetPiece(WHITE_KNIGHT, C1)
	b.SetPiece(WHITE_KNIGHT, F1)

	b.SetPiece(BLACK_KING, E8)
	b.SetPiece(BLACK_QUEEN, D8)
	b.SetPiece(BLACK_PAWN, A7)
	b.SetPiece(BLACK_PAWN, E5)
	b.SetPiece(BLACK_PAWN, D5)
	b.SetPiece(BLACK_ROOK, A8)
	b.SetPiece(BLACK_ROOK, H8)
	b.SetPiece(BLACK_BISHOP, B8)
	b.SetPiece(BLACK_BISHOP, G8)
	b.SetPiece(BLACK_KNIGHT, C8)
	b.SetPiece(BLACK_KNIGHT, F8)

	if b.CountPiece(WHITE_KING) != 1 {
		t.Errorf("Expected a king for white")
	}
	if b.CountPiece(WHITE_QUEEN) != 1 {
		t.Errorf("Expected a queen for white")
	}
	if b.CountPiece(WHITE_ROOK) != 2 {
		t.Errorf("Expected 2 rooks for white")
	}
	if b.CountPiece(WHITE_BISHOP) != 2 {
		t.Errorf("Expected 2 bishops for white")
	}
	if b.CountPiece(WHITE_KNIGHT) != 2 {
		t.Errorf("Expected 2 knights for white")
	}
	if b.CountPiece(WHITE_PAWN) != 3 {
		t.Errorf("Expected 3 pawns for white")
	}

	if b.CountPiece(BLACK_KING) != 1 {
		t.Errorf("Expected a king for black")
	}
	if b.CountPiece(BLACK_QUEEN) != 1 {
		t.Errorf("Expected a queen for black")
	}
	if b.CountPiece(BLACK_ROOK) != 2 {
		t.Errorf("Expected 2 rooks for black")
	}
	if b.CountPiece(BLACK_BISHOP) != 2 {
		t.Errorf("Expected 2 bishops for black")
	}
	if b.CountPiece(BLACK_KNIGHT) != 2 {
		t.Errorf("Expected 2 knights for black")
	}
	if b.CountPiece(BLACK_PAWN) != 3 {
		t.Errorf("Expected 3 pawns for black")
	}
}

func TestBoard_MovePiece(t *testing.T) {

	var b Board

	b.SetPiece(WHITE_KING, E1)
	b.MovePiece(E1, E4)

	if b.Piece(E1) != NO_PIECE || b.Piece(E4) != WHITE_KING {
		t.Errorf("Expected king moves from E1 to E4")
	}
}

//func (board *Board) MoveType(move *Board) (flag MoveFlag) {
//
//	flag = NORMAL_MOVE
//
//	boardOccupied := board.whites | board.blacks
//	moveOccupied := move.whites | move.blacks
//
//	if boardOccupied.PopCount() > moveOccupied.PopCount() {
//		flag |= CAPTURE_MOVE
//	}
//
//	if ((board.whites & board.kings).TestBit(uint(E1)) && ((move.whites & move.kings).TestBit(uint(G1)) ||
//		(move.whites & move.kings).TestBit(uint(C1)))) ||
//		((board.blacks & board.kings).TestBit(uint(E8)) && ((move.blacks & move.kings).TestBit(uint(G8)) ||
//			(move.blacks & move.kings).TestBit(uint(C8)))) {
//		flag |= CASTLE_MOVE
//	}
//
//	from := Square((boardOccupied &^ moveOccupied).Lsb())
//	if (from >= A7 && from <= H7 && (board.whites & board.pawns).TestBit(uint(from))) ||
//		(from >= A2 && from <= H2 && (board.blacks & board.pawns).TestBit(uint(from))) {
//		flag |= PROMOTION_MOVE
//	}
//
//	if move.IsChecked(move.turn) {
//		flag |= CHECK_MOVE
//	}
//
//	return
//}
//
//func TestBoard_MoveType(t *testing.T) {
//
//	var b Board
//
//	b.LoadBoard("r3k2r/p5Pp/1p6/QPp5/2n5/2P5/P5BP/R3K2R w KQkq c6 0 1")
//
//	b.Toggle()
//
//	move1 := b
//	move1.MovePiece(E1, G1)
//	move1.MovePiece(H1, F1)
//	move1type := b.MoveType(&move1)
//	if move1type&CASTLE_MOVE != CASTLE_MOVE {
//		t.Error("Expected castle move")
//	}
//
//	move2 := b
//	move2.MovePiece(E1, C1)
//	move2.MovePiece(A1, D1)
//	move2type := b.MoveType(&move2)
//	if move2type&CASTLE_MOVE != CASTLE_MOVE {
//		t.Error("Expected castle move")
//	}
//
//	move3 := b
//	move3.MovePiece(B5, C6)
//	move3.RemovePiece(C5)
//	move3type := b.MoveType(&move3)
//	if move3type&CAPTURE_MOVE != CAPTURE_MOVE {
//		t.Error("Expected capture move")
//	}
//
//	move4 := b
//	move4.MovePiece(G7, H8)
//	move4.SetPiece(WHITE_ROOK, H8)
//	move4type := b.MoveType(&move4)
//	if move4type&PROMOTION_MOVE != PROMOTION_MOVE || move4type&CAPTURE_MOVE != CAPTURE_MOVE {
//		t.Error("Expected promotion move")
//	}
//
//	move5 := b
//	move5.MovePiece(A1, B1)
//	move5str := b.MoveType(&move5)
//	if move5str&NORMAL_MOVE != NORMAL_MOVE {
//		t.Error("Expected normal move")
//	}
//
//	//move6 := b
//	//move6.RemovePiece(G7)
//	//move6.SetPiece(WHITE_QUEEN, H8)
//	//move6type := b.MoveType(&move6)
//	//if move6type&CHECK_MOVE != CHECK_MOVE {
//	//	t.Error("Expected check move")
//	//}
//
//}

func TestToSquare(t *testing.T) {

	if ToSquare(0, 0) != A1 {
		t.Errorf("Expected (0, 0) be A1")
	}

	if ToSquare(1, 1) != B2 {
		t.Errorf("Expected (1, 1) be B2")
	}

	if ToSquare(7, 0) != H1 {
		t.Errorf("Expected (0, 0) be A1")
	}

	if ToSquare(4, 3) != E4 {
		t.Errorf("Expected (4, 3) be E4")
	}

	if ToSquare(0, 7) != A8 {
		t.Errorf("Expected (0, 7) be A8")
	}

	if ToSquare(3, 5) != D6 {
		t.Errorf("Expected (3, 5) be D6")
	}

	if ToSquare(7, 7) != H8 {
		t.Errorf("Expected (7, 7) be H8")
	}
}

func TestRankByte(t *testing.T) {

}

func TestRankSquare(t *testing.T) {

}

func TestFileSquare(t *testing.T) {

}

func TestPieceToLabel(t *testing.T) {

	if PieceToLabel(BLACK_KING) != 'k' {
		t.Errorf("Expected Piece BLACK_KING be 'k'")
	}
	if PieceToLabel(BLACK_QUEEN) != 'q' {
		t.Errorf("Expected Piece BLACK_QUEEN be 'q'")
	}
	if PieceToLabel(BLACK_ROOK) != 'r' {
		t.Errorf("Expected Piece BLACK_ROOK be 'r'")
	}
	if PieceToLabel(BLACK_BISHOP) != 'b' {
		t.Errorf("Expected Piece BLACK_BISHOP be 'b'")
	}
	if PieceToLabel(BLACK_KNIGHT) != 'n' {
		t.Errorf("Expected Piece BLACK_KNIGHT be 'n'")
	}
	if PieceToLabel(BLACK_PAWN) != 'p' {
		t.Errorf("Expected Piece BLACK_PAWN be 'p'")
	}
	if PieceToLabel(WHITE_KING) != 'K' {
		t.Errorf("Expected Piece WHITE_KING be 'K'")
	}
	if PieceToLabel(WHITE_QUEEN) != 'Q' {
		t.Errorf("Expected Piece WHITE_QUEEN be 'Q'")
	}
	if PieceToLabel(WHITE_ROOK) != 'R' {
		t.Errorf("Expected Piece WHITE_ROOK be 'R'")
	}
	if PieceToLabel(WHITE_BISHOP) != 'B' {
		t.Errorf("Expected Piece WHITE_BISHOP be 'B'")
	}
	if PieceToLabel(WHITE_KNIGHT) != 'N' {
		t.Errorf("Expected Piece WHITE_KNIGHT be 'N'")
	}
	if PieceToLabel(WHITE_PAWN) != 'P' {
		t.Errorf("Expected Piece WHITE_PAWN be 'P'")
	}
	if PieceToLabel(NO_PIECE) != '-' {
		t.Errorf("Expected Piece NO_PIECE be '-'")
	}
}

func TestLabelToPiece(t *testing.T) {

	if LabelToPiece('P') != WHITE_PAWN {
		t.Errorf("Expected 'P' be WHITE_PAWN")
	}
	if LabelToPiece('N') != WHITE_KNIGHT {
		t.Errorf("Expected 'N' be WHITE_KNIGHT")
	}
	if LabelToPiece('B') != WHITE_BISHOP {
		t.Errorf("Expected 'B' be WHITE_BISHOP")
	}
	if LabelToPiece('R') != WHITE_ROOK {
		t.Errorf("Expected 'R' be WHITE_ROOK")
	}
	if LabelToPiece('Q') != WHITE_QUEEN {
		t.Errorf("Expected 'Q' be WHITE_QUEEN")
	}
	if LabelToPiece('K') != WHITE_KING {
		t.Errorf("Expected 'K' be WHITE_KING")
	}
	if LabelToPiece('p') != BLACK_PAWN {
		t.Errorf("Expected 'p' be BLACK_PAWN")
	}
	if LabelToPiece('n') != BLACK_KNIGHT {
		t.Errorf("Expected 'n' be BLACK_KNIGHT")
	}
	if LabelToPiece('b') != BLACK_BISHOP {
		t.Errorf("Expected 'b' be BLACK_BISHOP")
	}
	if LabelToPiece('r') != BLACK_ROOK {
		t.Errorf("Expected 'r' be BLACK_ROOK")
	}
	if LabelToPiece('q') != BLACK_QUEEN {
		t.Errorf("Expected 'q' be BLACK_QUEEN")
	}
	if LabelToPiece('k') != BLACK_KING {
		t.Errorf("Expected 'k' be BLACK_KING")
	}
}

func TestSquareToLabel(t *testing.T) {

	if SquareToLabel(A1) != "A1" {
		t.Errorf("Expected square A1 be label 'A1'")
	}
	if SquareToLabel(B3) != "B3" {
		t.Errorf("Expected square B3 be label 'B3'")
	}
	if SquareToLabel(C4) != "C4" {
		t.Errorf("Expected square C4 be label 'C4'")
	}
	if SquareToLabel(D6) != "D6" {
		t.Errorf("Expected square D6 be label 'D6'")
	}
	if SquareToLabel(E8) != "E8" {
		t.Errorf("Expected square E8 be label 'E8'")
	}
	if SquareToLabel(F5) != "F5" {
		t.Errorf("Expected square F5 be label 'F5'")
	}
	if SquareToLabel(G2) != "G2" {
		t.Errorf("Expected square G2 be label 'G2'")
	}
	if SquareToLabel(H7) != "H7" {
		t.Errorf("Expected square H7 be label 'H7'")
	}
}

func TestLabelToSquare(t *testing.T) {

	if s, _ := LabelToSquare("A1"); s != A1 {
		t.Errorf("Expected label 'A1' be square A1")
	}
	if s, _ := LabelToSquare("B3"); s != B3 {
		t.Errorf("Expected label 'B3' be square B3")
	}
	if s, _ := LabelToSquare("C4"); s != C4 {
		t.Errorf("Expected label 'C4' be square C4")
	}
	if s, _ := LabelToSquare("D6"); s != D6 {
		t.Errorf("Expected label 'D6' be square D6")
	}
	if s, _ := LabelToSquare("E8"); s != E8 {
		t.Errorf("Expected label 'E8' be square E8")
	}
	if s, _ := LabelToSquare("F5"); s != F5 {
		t.Errorf("Expected label 'F5' be square F5")
	}
	if s, _ := LabelToSquare("G2"); s != G2 {
		t.Errorf("Expected label 'G2' be square G2")
	}
	if s, _ := LabelToSquare("H7"); s != H7 {
		t.Errorf("Expected label 'H7' be square H7")
	}
}
