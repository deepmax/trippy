package tests

import (
	"testing"
	. "trippy/engine"
)

func TestBoard_GenerateMoves1(t *testing.T) {
	var b Board

	b.LoadBoard("r3k2r/p5Pp/1p6/QPp3p1/2n4b/2P3P1/P5BP/R3K2R w KQkq c6 0 1")

	whiteMoves := b.GenerateLegalMoves()
	blackMoves := b.Toggle().GenerateLegalMoves()

	whiteExpectedMoves := []string{
		"a1b1", "a1c1", "a1d1", "e1d1", "e1f1", "e1e2", "e1f2", "h1f1", "h1g1", "a2a3", "a2a4", "g2f1", "g2f3",
		"g2h3", "g2e4", "g2d5", "g2c6", "g2b7", "g2a8", "h2h3", "g3h4", "a5a3", "a5a4", "a5b4", "a5a6", "a5b6",
		"a5a7", "g7g8q", "g7g8r", "g7g8b", "g7g8n", "g7h8q", "g7h8r", "g7h8b", "g7h8n", "b5c6", "e1g1", "e1c1",
	}

	blackExpectedMoves := []string{
		"c4b2", "c4d2", "c4a3", "c4e3", "c4a5", "c4e5", "c4d6", "h4g3", "g5g4", "b6a5", "a7a6", "h7h5", "h7h6", "a8b8",
		"a8c8", "a8d8", "e8d7", "e8e7", "e8f7", "e8d8", "h8f8", "h8g8", "e8c8",
	}

	if len(blackExpectedMoves) != len(blackMoves) {
		t.Errorf("Expected %d moves numbers, but got %d", len(blackExpectedMoves), len(blackMoves))
	}

	for _, expectedMove := range whiteExpectedMoves {
		if !findMove(whiteMoves, expectedMove) {
			t.Errorf("Expected move %s but not found", expectedMove)
		}
	}

	if len(whiteExpectedMoves) != len(whiteMoves) {
		t.Errorf("Expected %d moves numbers, but got %d", len(whiteExpectedMoves), len(whiteMoves))
	}

	for _, expectedMove := range blackExpectedMoves {
		if !findMove(blackMoves, expectedMove) {
			t.Errorf("Expected move %s but not found", expectedMove)
		}
	}
}

func TestBoard_GenerateMoves2(t *testing.T) {
	var b Board

	b.LoadBoard("R6R/3Q4/1Q4Q1/4Q3/2Q4Q/Q4Q2/pp1Q4/kBNN1KB1 w - - 0 1")

	if len(b.GenerateLegalMoves()) != 218 {
		t.Errorf("Expected 218 moves numbers, but got %d", len(b.GenerateLegalMoves()))
	}
}

func TestBoard_GenerateMoves3(t *testing.T) {
	var b Board

	b.LoadBoard("1kr1R3/p7/P1B5/2K5/8/8/8/8 b - - 0 1")

	blackExpectedMoves := []string{
		"b8c7", "c8d8", "c8e8",
	}

	blackMoves := b.GenerateLegalMoves()

	for _, expectedMove := range blackExpectedMoves {
		if !findMove(blackMoves, expectedMove) {
			t.Errorf("Expected move %s but not found", expectedMove)
		}
	}

	if len(blackMoves) != 3 {
		t.Errorf("Expected 3 moves numbers, but got %d", len(blackMoves))
	}
}

func TestBoard_GenerateMoves4(t *testing.T) {
	var b Board

	b.LoadBoard("1n6/2b1r3/3p1p2/p1p4Q/5k2/5P2/PP4PP/2R1R1K1 w - - 6 34")

	// Generate pseudo-legal moves (not including checks on castles or enpassant)
	moves := b.GenerateMoves()

	// Count non-castling, non-enpassant moves
	count := 0
	for _, m := range moves {
		if !m.IsCastle() && !m.IsEnpassant() {
			count++
		}
	}

	if count != 40 {
		t.Errorf("Expected 40 moves numbers, but got %d", count)
	}
}

func TestBoard_GenerateMoves5(t *testing.T) {
	var b Board

	b.LoadBoard("rnbqkbnr/ppp1p1pp/8/3pPpP1/8/8/PPPP1P1P/RNBQKBNR w KQkq f6 0 5")

	moves := FilterEnpassant(b.GenerateMoves())

	if len(moves) != 2 {
		t.Errorf("Expected 2 enpassant moves numbers, but got %d", len(moves))
	}
}

func TestBoard_UpdateCastleRights(t *testing.T) {
	var b Board

	b.LoadBoard("r3k2r/8/8/8/4p1p1/3pPpPp/1B1P1P1P/4K2R w Kkq - 0 1")

	if !b.HasCastleRight(KING_SIDE, WHITE) {
		t.Error("Expected king side castle right for white")
	}

	if !b.HasCastleRight(KING_SIDE, BLACK) {
		t.Error("Expected king side castle right for black")
	}

	if !b.HasCastleRight(QUEEN_SIDE, BLACK) {
		t.Error("Expected queen side castle right for black")
	}

	b.ApplyMoveSeq("e1g1")

	if b.HasCastleRight(KING_SIDE, WHITE) {
		t.Error("Expected no king side castle right for white")
	}

	b.ApplyMoveSeq("a8a7")

	if b.HasCastleRight(QUEEN_SIDE, BLACK) {
		t.Error("Expected no queen side castle right for black")
	}

	b.ApplyMoveSeq("b2h8")

	if b.HasCastleRight(KING_SIDE, BLACK) {
		t.Error("Expected no king side castle right for black")
	}
}

func findMove(moves []Move, item string) bool {
	for _, move := range moves {
		if MoveForUCI(move) == item {
			return true
		}
	}
	return false
}

type IterativeMoveGenExpected = struct {
	depth      int
	nodes      int
	captures   int
	enpassants int
	castles    int
	promotions int
	checks     int
	checkmates int
}

func TestBoard_GenerateMovesIterative(t *testing.T) {
	var expected = []IterativeMoveGenExpected{
		{1, 20, 0, 0, 0, 0, 0, 0},
		{2, 400, 0, 0, 0, 0, 0, 0},
		{3, 8902, 34, 0, 0, 0, 12 * 0, 0},
		{4, 197281, 1576, 0, 0, 0, 469 * 0, 8 * 0},
		{5, 4865609, 82719, 258 * 0, 0, 0, 27351 * 0, 347 * 0},
		{6, 119060324, 2812008, 5248 * 0, 0, 0, 809099 * 0, 10828 * 0},
	}

	var b Board
	b.LoadBoard(INITIAL_FEN)

	actual := iterativeMoveGenTest(&b, 4)

	if expected[actual.depth-1] != actual {
		t.Errorf("Expected \n%+v,\nbut got\n%+v", expected[actual.depth-1], actual)
	}
}

func iterativeMoveGenTest(board *Board, depth int) (itr IterativeMoveGenExpected) {
	if depth <= 1 {
		moves := board.GenerateLegalMoves()

		itr = IterativeMoveGenExpected{
			nodes:      len(moves),
			captures:   len(FilterCaptures(moves)),
			castles:    len(FilterCastles(moves)),
			promotions: len(FilterPromotions(moves)),
			enpassants: len(FilterEnpassant(moves)),
		}

		return
	}

	itr = IterativeMoveGenExpected{
		depth: depth,
	}

	children := board.GenerateLegalMoves()
	for _, move := range children {
		// Apply the move
		undo := board.MakeMove(move)
		c := iterativeMoveGenTest(board, depth-1)
		board.UnmakeMove(move, undo)

		itr.nodes += c.nodes
		itr.checks += c.checks
		itr.captures += c.captures
		itr.castles += c.castles
		itr.promotions += c.promotions
		itr.enpassants += c.enpassants
	}

	return
}
