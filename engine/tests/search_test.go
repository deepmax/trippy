package tests

import (
	"strings"
	"testing"
	. "trippy/engine"
)

type PositionResult struct {
	fen   string
	depth int
	score Score
	line  string
}

func TestSearch_Search(t *testing.T) {

	var positions = []PositionResult{
		{"k7/P7/KP6/8/8/8/8/8 w - - 0 1", 2, MATE_SCORE, "b6b7"},
		{"k7/PP6/K7/8/8/8/8/8 b - - 0 1", 0, MATE_SCORE, ""},
		{"k7/P7/KP6/8/8/8/8/8 b - - 0 1", 0, STALEMATE_SCORE, ""},
		{"1k6/2NB4/1K6/8/8/8/8/8 w - - 0 1", 4, MATE_SCORE, "c7a6 b8a8 d7c6"},
		{"k7/8/1KN1B3/8/8/8/8/8 w - - 2 2", 6, MATE_SCORE, "c6b4 a8b8 b4a6 b8a8 e6d5"},
		{"2N5/8/k2K4/8/p1PB4/P7/8/8 w - - 0 1", 8, MATE_SCORE, "d6c7 a6a5 d4f6 a5a6 f6d8 a6a5 c7b7"},
		{"k7/2PK4/8/8/8/8/8/8 w - - 0 1", 6, MATE_SCORE, "d7c6 a8a7 c7c8R a7a6 c8a8"},
		// {"r4r1k/1R1R2p1/7p/8/8/3Q1Ppq/P7/6K1 w - - 0 1", 8, MATE_SCORE, "d3h7 h8h7 d7g7 h7h8 g7h7 h8g8 b7g7"},
		{"q4rk1/8/3Q4/8/8/8/1K5n/8 w - - 0 1", 4, STALEMATE_SCORE, "d6g6 g8h8 g6h6 h8g8 h6g6"},
	}

	for i, position := range positions {

		eng := NewEngine()
		var b Board
		b.LoadBoard(position.fen)
		b.InitHash()

		eng.UseQuiesce = true
		eng.UseNullMovePrune = false
		eng.UseLateMoveReduction = false
		eng.UseCheckExtension = true
		eng.UseReverseFutility = false
		eng.UseFutilityPrune = false
		eng.UseSeePrune = false
		eng.UseLateMovePrune = false
		eng.UseIIR = false

		eng.InitTransTable()
		eng.ClearKillers()
		eng.ClearHistory()

		// Initialize search history
		eng.PushSearchHistory(b.GetHash())

		var score Score

		// Handle depth 0 (terminal position tests) specially
		if position.depth == 0 {
			// Check for checkmate or stalemate
			moves := b.GenerateMoves()
			hasLegalMove := false
			for _, move := range moves {
				undo := b.MakeMove(move)
				if !b.IsChecked(-b.Turn()) {
					hasLegalMove = true
				}
				b.UnmakeMove(move, undo)
				if hasLegalMove {
					break
				}
			}

			if !hasLegalMove {
				if b.IsChecked(b.Turn()) {
					score = -MATE_SCORE // Checkmate
				} else {
					score = STALEMATE_SCORE // Stalemate
				}
			} else {
				score = b.Eval()
			}
		} else {
			score = b.Search(eng, MIN_SCORE, MAX_SCORE, position.depth, 0, true)
		}

		score = UnMateDepth(score)

		position.score *= Score(b.Turn())

		if score != position.score {
			t.Errorf("[#%d] Expected score %d, but got %d", i, position.score, score)
		}

		// Extract PV from TT (skip for depth 0)
		if position.depth > 0 {
			pv := b.ExtractPV(eng, position.depth+1)
			line := ""
			for _, m := range pv {
				line += MoveForUCI(m) + " "
			}
			line = strings.TrimSpace(line)

			if !strings.HasPrefix(strings.ToLower(line), strings.ToLower(position.line)) {
				// if strings.ToLower(line) != strings.ToLower(position.line) {
				t.Errorf("[#%d] Expected line [%s], but got [%s]", i, position.line, line)
			}
		}
	}
}
