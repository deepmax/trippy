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

	if TransTable == nil {
		t.Error("TransTable should not be nil after initialization")
	}

	if len(TransTable) != 0 {
		t.Error("TransTable should be empty after initialization")
	}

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

	hash := board.Hash()
	score := Score(100)
	depth := 5

	// Test inserting an EXACT entry
	bestChild := board
	TransTableInsert(hash, score, &bestChild, depth, EXACT)

	// Verify entry was inserted
	if len(TransTable) != 1 {
		t.Errorf("Expected 1 entry in TransTable, got %d", len(TransTable))
	}

	entry, exists := TransTable[hash]
	if !exists {
		t.Error("Entry should exist in TransTable")
	}

	if entry.Score != score {
		t.Errorf("Expected score %d, got %d", score, entry.Score)
	}

	if entry.Depth != depth {
		t.Errorf("Expected depth %d, got %d", depth, entry.Depth)
	}

	if entry.Flag != EXACT {
		t.Errorf("Expected flag EXACT, got %d", entry.Flag)
	}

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
	hash := board.Hash()
	score := Score(50)
	depth := 5

	// Insert entry with depth 5
	bestChild := board
	TransTableInsert(hash, score, &bestChild, depth, EXACT)

	// Probe with depth 6 (deeper than stored) - should not find
	probeEntry, ok := TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 6)
	if ok {
		t.Error("Probe with deeper depth should not succeed")
	}

	if probeEntry != nil {
		t.Error("Probe with deeper depth should return nil")
	}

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
	hash := board.Hash()
	score := Score(150) // Lower bound score
	depth := 5

	bestChild := board
	TransTableInsert(hash, score, &bestChild, depth, LOWER_BOUND)

	// Test with beta = 100 (score 150 >= beta, should cause cutoff)
	probeEntry, ok := TransTableProbe(hash, MIN_SCORE, 100, depth)
	if !ok {
		t.Error("LOWER_BOUND entry with score >= beta should cause cutoff")
	}

	if probeEntry.Score != score {
		t.Errorf("Expected score %d, got %d", score, probeEntry.Score)
	}

	// Test with beta = 200 (score 150 < beta, should not cause cutoff)
	probeEntry, ok = TransTableProbe(hash, MIN_SCORE, 200, depth)
	if ok {
		t.Error("LOWER_BOUND entry with score < beta should not cause cutoff")
	}

	if probeEntry != nil {
		t.Error("Probe without cutoff should return nil entry")
	}
}

func TestTransTableUpperBound(t *testing.T) {
	InitTransTable()

	var board Board
	board.LoadBoard(INITIAL_FEN)
	hash := board.Hash()
	score := Score(-50) // Upper bound score
	depth := 5

	bestChild := board
	TransTableInsert(hash, score, &bestChild, depth, UPPER_BOUND)

	// Test with alpha = -100 (score -50 > alpha, should not cause cutoff)
	probeEntry, ok := TransTableProbe(hash, -100, MAX_SCORE, depth)
	if ok {
		t.Error("UPPER_BOUND entry with score > alpha should not cause cutoff")
	}

	if probeEntry != nil {
		t.Error("Probe without cutoff should return nil entry")
	}

	// Test with alpha = 0 (score -50 <= alpha, should cause cutoff)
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
	hash := board.Hash()

	// Insert non-EXACT entry with depth 5 (use LOWER_BOUND to test bound-to-bound replacement)
	bestChild := board
	TransTableInsert(hash, Score(100), &bestChild, 5, LOWER_BOUND)

	// Try to insert with depth 3 (only 2 less than 5) - should replace for non-EXACT
	// The implementation only rejects if depth <= existing_depth - 3 (i.e., at least 3 less)
	TransTableInsert(hash, Score(200), &bestChild, 3, UPPER_BOUND)

	entry := TransTable[hash]
	if entry.Depth != 3 {
		t.Error("Depth 3 should replace depth 5 when difference is less than 3")
	}

	if entry.Score != Score(200) {
		t.Error("New entry should replace when depth difference is less than 3")
	}

	// Reset and test rejection: depth 2 (3 less than 5) should be rejected for non-EXACT
	TransTableInsert(hash, Score(100), &bestChild, 5, LOWER_BOUND)
	TransTableInsert(hash, Score(200), &bestChild, 2, UPPER_BOUND)

	entry = TransTable[hash]
	if entry.Depth != 5 {
		t.Error("Shallower depth entry (at least 3 less) should not replace deeper entry for non-EXACT")
	}

	if entry.Score != Score(100) {
		t.Error("Original entry should be preserved when depth difference is 3 or more")
	}

	// Insert with EXACT flag and depth 3 - should replace regardless of depth
	TransTableInsert(hash, Score(300), &bestChild, 3, EXACT)

	entry = TransTable[hash]
	if entry.Depth != 3 {
		t.Error("EXACT entry should replace regardless of depth")
	}

	if entry.Score != Score(300) {
		t.Error("New entry should replace old entry")
	}
}

func TestTransTableExactEntryProtection(t *testing.T) {
	InitTransTable()

	var board Board
	board.LoadBoard(INITIAL_FEN)
	hash := board.Hash()

	// Insert EXACT entry with depth 5
	bestChild := board
	TransTableInsert(hash, Score(100), &bestChild, 5, EXACT)

	// Try to replace with UPPER_BOUND at same depth - should NOT replace
	TransTableInsert(hash, Score(200), &bestChild, 5, UPPER_BOUND)

	entry := TransTable[hash]
	if entry.Flag != EXACT {
		t.Error("EXACT entry should not be replaced by UPPER_BOUND at same depth")
	}
	if entry.Score != Score(100) {
		t.Error("EXACT entry score should be preserved")
	}

	// Try to replace with LOWER_BOUND at depth+2 - should NOT replace
	TransTableInsert(hash, Score(300), &bestChild, 7, LOWER_BOUND)

	entry = TransTable[hash]
	if entry.Flag != EXACT {
		t.Error("EXACT entry should not be replaced by LOWER_BOUND at depth+2")
	}

	// Try to replace with UPPER_BOUND at depth+3 - SHOULD replace (significantly deeper)
	TransTableInsert(hash, Score(400), &bestChild, 8, UPPER_BOUND)

	entry = TransTable[hash]
	if entry.Score != Score(400) {
		t.Error("EXACT entry should be replaced by significantly deeper bound entry")
	}
	if entry.Depth != 8 {
		t.Error("Entry should have new depth after replacement")
	}

	// Reset: Insert EXACT, then try to replace with another EXACT at any depth
	TransTableInsert(hash, Score(500), &bestChild, 3, EXACT)

	entry = TransTable[hash]
	if entry.Score != Score(500) {
		t.Error("EXACT entry should always be replaceable by another EXACT entry")
	}
	if entry.Depth != 3 {
		t.Error("New EXACT entry should have its own depth")
	}
}

func TestTransTableMultiplePositions(t *testing.T) {
	InitTransTable()

	// Create two different positions
	var board1 Board
	board1.LoadBoard(INITIAL_FEN)
	hash1 := board1.Hash()

	var board2 Board
	board2.LoadBoard("rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1")
	hash2 := board2.Hash()

	if hash1 == hash2 {
		t.Error("Different positions should have different hashes")
	}

	// Insert entries for both positions
	TransTableInsert(hash1, Score(100), &board1, 5, EXACT)
	TransTableInsert(hash2, Score(200), &board2, 6, EXACT)

	if len(TransTable) != 2 {
		t.Errorf("Expected 2 entries, got %d", len(TransTable))
	}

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
	hash := board.Hash()

	initialHits := TransTableHits

	// Insert entry
	bestChild := board
	TransTableInsert(hash, Score(100), &bestChild, 5, EXACT)

	// Probe multiple times - each should increment counter
	TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 5)
	TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 5)
	TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 5)

	expectedHits := initialHits + 3
	if TransTableHits != expectedHits {
		t.Errorf("Expected %d hits, got %d", expectedHits, TransTableHits)
	}

	// Probe with insufficient depth - should not increment
	TransTableProbe(hash, MIN_SCORE, MAX_SCORE, 6)

	if TransTableHits != expectedHits {
		t.Error("Probe with insufficient depth should not increment hit counter")
	}
}

func TestTransTableHitsCounterOnNonCutoff(t *testing.T) {
	InitTransTable()

	var board Board
	board.LoadBoard(INITIAL_FEN)
	hash := board.Hash()

	initialHits := TransTableHits

	// Insert LOWER_BOUND entry
	bestChild := board
	TransTableInsert(hash, Score(150), &bestChild, 5, LOWER_BOUND)

	// Probe where score (150) < beta (200) - no cutoff but should still increment hit counter
	_, ok := TransTableProbe(hash, MIN_SCORE, 200, 5)
	if ok {
		t.Error("Should not cause cutoff when score < beta for LOWER_BOUND")
	}

	if TransTableHits != initialHits+1 {
		t.Errorf("Hit counter should increment even when entry doesn't cause cutoff, expected %d got %d",
			initialHits+1, TransTableHits)
	}

	// Insert UPPER_BOUND entry with different position
	var board2 Board
	board2.LoadBoard("rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1")
	hash2 := board2.Hash()

	TransTableInsert(hash2, Score(-50), &board2, 5, UPPER_BOUND)

	hitsBeforeProbe := TransTableHits

	// Probe where score (-50) > alpha (-100) - no cutoff but should still increment hit counter
	_, ok = TransTableProbe(hash2, -100, MAX_SCORE, 5)
	if ok {
		t.Error("Should not cause cutoff when score > alpha for UPPER_BOUND")
	}

	if TransTableHits != hitsBeforeProbe+1 {
		t.Errorf("Hit counter should increment even when entry doesn't cause cutoff, expected %d got %d",
			hitsBeforeProbe+1, TransTableHits)
	}
}
