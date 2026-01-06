package tests

import (
	"testing"
	. "trippy/engine"
)

func init() {
	InitZorbrisRandoms()
	InitTransTable()
}

func TestInitTransTable(t *testing.T) {
	InitTransTable()

	// Array-based TT is always initialized (not nil)
	// Check that hits counter is reset
	if TransTableHits != 0 {
		t.Error("TransTableHits should be 0 after initialization")
	}
}

func TestTransTableInsertAndProbe(t *testing.T) {
	InitTransTable()

	// Create a simple position (starting position)
	var board Board
	err := board.LoadBoard(INITIAL_FEN)
	if err != nil {
		t.Fatalf("Failed to load board: %v", err)
	}
	board.InitHash()

	hash := board.GetHash()
	score := Score(100)
	depth := 5

	// Test inserting an EXACT entry
	bestMove := Move{}
	TransTableInsert(hash, score, bestMove, depth, EXACT)

	// Test probing the entry
	probeEntry, ok := TransTableProbe(hash, MIN_SCORE, MAX_SCORE, depth)
	if !ok {
		t.Error("Probe should succeed for EXACT entry with sufficient depth")
	}

	if probeEntry == nil {
		t.Error("Probe should return entry")
	}

	if probeEntry.Score != score {
		t.Errorf("Probe score mismatch: expected %d, got %d", score, probeEntry.Score)
	}

	// Verify hit counter was incremented
	if TransTableHits != 1 {
		t.Errorf("Expected TransTableHits to be 1, got %d", TransTableHits)
	}
}

func TestTransTableProbeDepthFiltering(t *testing.T) {
	InitTransTable()

	var board Board
	board.LoadBoard(INITIAL_FEN)
	board.InitHash()
	hash := board.GetHash()
	score := Score(50)
	depth := 5

	// Insert entry with depth 5
	bestMove := Move{}
	TransTableInsert(hash, score, bestMove, depth, EXACT)

	// Probe with depth 6 (deeper than stored) - should return entry but not usable
	probeEntry, ok := TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 6)
	if ok {
		t.Error("Probe with deeper depth should not succeed")
	}
	// Note: entry may still be returned for move ordering even if score isn't usable
	_ = probeEntry

	// Probe with depth 5 (equal) - should find
	probeEntry, ok = TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 5)
	if !ok {
		t.Error("Probe with equal depth should succeed")
	}

	// Probe with depth 4 (shallower) - should find
	probeEntry, ok = TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 4)
	if !ok {
		t.Error("Probe with shallower depth should succeed")
	}
}

func TestTransTableLowerBound(t *testing.T) {
	InitTransTable()

	var board Board
	board.LoadBoard(INITIAL_FEN)
	board.InitHash()
	hash := board.GetHash()
	score := Score(150) // Lower bound score
	depth := 5

	bestMove := Move{}
	TransTableInsert(hash, score, bestMove, depth, LOWER_BOUND)

	// Test with beta = 100 (score 150 >= beta, should cause cutoff)
	probeEntry, ok := TransTableProbe(hash, MIN_SCORE, 100, depth)
	if !ok {
		t.Error("LOWER_BOUND entry with score >= beta should cause cutoff")
	}

	if probeEntry.Score != score {
		t.Errorf("Expected score %d, got %d", score, probeEntry.Score)
	}

	// Test with beta = 200 (score 150 < beta, should not cause cutoff)
	InitTransTable() // Reset
	TransTableInsert(hash, score, bestMove, depth, LOWER_BOUND)
	probeEntry, ok = TransTableProbe(hash, MIN_SCORE, 200, depth)
	if ok {
		t.Error("LOWER_BOUND entry with score < beta should not cause cutoff")
	}
}

func TestTransTableUpperBound(t *testing.T) {
	InitTransTable()

	var board Board
	board.LoadBoard(INITIAL_FEN)
	board.InitHash()
	hash := board.GetHash()
	score := Score(-50) // Upper bound score
	depth := 5

	bestMove := Move{}
	TransTableInsert(hash, score, bestMove, depth, UPPER_BOUND)

	// Test with alpha = -100 (score -50 > alpha, should not cause cutoff)
	probeEntry, ok := TransTableProbe(hash, -100, MAX_SCORE, depth)
	if ok {
		t.Error("UPPER_BOUND entry with score > alpha should not cause cutoff")
	}
	_ = probeEntry

	// Test with alpha = 0 (score -50 <= alpha, should cause cutoff)
	InitTransTable() // Reset
	TransTableInsert(hash, score, bestMove, depth, UPPER_BOUND)
	probeEntry, ok = TransTableProbe(hash, 0, MAX_SCORE, depth)
	if !ok {
		t.Error("UPPER_BOUND entry with score <= alpha should cause cutoff")
	}

	if probeEntry.Score != score {
		t.Errorf("Expected score %d, got %d", score, probeEntry.Score)
	}
}

func TestTransTableInsertDepthReplacement(t *testing.T) {
	InitTransTable()

	var board Board
	board.LoadBoard(INITIAL_FEN)
	board.InitHash()
	hash := board.GetHash()

	bestMove := Move{}

	// Insert non-EXACT entry with depth 5 (use LOWER_BOUND to test bound-to-bound replacement)
	TransTableInsert(hash, Score(100), bestMove, 5, LOWER_BOUND)

	// Insert with EXACT flag and depth 3 - should replace regardless of depth
	TransTableInsert(hash, Score(300), bestMove, 3, EXACT)

	entry, ok := TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 3)
	if !ok {
		t.Error("Should find the entry")
	}
	if entry.Score != Score(300) {
		t.Error("New EXACT entry should replace old entry")
	}
}

func TestTransTableExactEntryProtection(t *testing.T) {
	InitTransTable()

	var board Board
	board.LoadBoard(INITIAL_FEN)
	board.InitHash()
	hash := board.GetHash()

	bestMove := Move{}

	// Insert EXACT entry with depth 5
	TransTableInsert(hash, Score(100), bestMove, 5, EXACT)

	// Try to replace with UPPER_BOUND at same depth - should NOT replace
	TransTableInsert(hash, Score(200), bestMove, 5, UPPER_BOUND)

	entry, ok := TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 5)
	if !ok {
		t.Error("Should find the entry")
	}
	if entry.Flag != EXACT {
		t.Error("EXACT entry should not be replaced by UPPER_BOUND at same depth")
	}
	if entry.Score != Score(100) {
		t.Error("EXACT entry score should be preserved")
	}
}

func TestTransTableMultiplePositions(t *testing.T) {
	InitTransTable()

	// Create two different positions
	var board1 Board
	board1.LoadBoard(INITIAL_FEN)
	board1.InitHash()
	hash1 := board1.GetHash()

	var board2 Board
	board2.LoadBoard("rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1")
	board2.InitHash()
	hash2 := board2.GetHash()

	if hash1 == hash2 {
		t.Error("Different positions should have different hashes")
	}

	bestMove := Move{}

	// Insert entries for both positions
	TransTableInsert(hash1, Score(100), bestMove, 5, EXACT)
	TransTableInsert(hash2, Score(200), bestMove, 6, EXACT)

	// Probe both
	entry1, ok1 := TransTableProbe(hash1, MIN_SCORE, MAX_SCORE, 5)
	entry2, ok2 := TransTableProbe(hash2, MIN_SCORE, MAX_SCORE, 6)

	if !ok1 || entry1.Score != Score(100) {
		t.Error("First entry probe failed")
	}

	if !ok2 || entry2.Score != Score(200) {
		t.Error("Second entry probe failed")
	}
}

func TestTransTableHitsCounter(t *testing.T) {
	InitTransTable()

	var board Board
	board.LoadBoard(INITIAL_FEN)
	board.InitHash()
	hash := board.GetHash()

	initialHits := TransTableHits

	// Insert entry
	bestMove := Move{}
	TransTableInsert(hash, Score(100), bestMove, 5, EXACT)

	// Probe multiple times - each should increment counter
	TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 5)
	TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 5)
	TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 5)

	expectedHits := initialHits + 3
	if TransTableHits != expectedHits {
		t.Errorf("Expected %d hits, got %d", expectedHits, TransTableHits)
	}
}
