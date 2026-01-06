package engine

type CutOffFlag uint8

const (
	EXACT CutOffFlag = iota
	UPPER_BOUND
	LOWER_BOUND
)

// TT_SIZE must be a power of 2 for efficient modulo with bitwise AND
const TT_SIZE = 1 << 20 // 1M entries (~24MB)
const TT_MASK = TT_SIZE - 1

// TransTableEntry stores a position's evaluation in the transposition table
type TransTableEntry struct {
	Key   uint64     // Full hash for collision detection
	Score Score      // Evaluation score
	Best  Move       // Best move (not entire Board)
	Depth int8       // Search depth
	Flag  CutOffFlag // Type of bound
}

// InitTransTable initializes the engine's transposition table
func (eng *Engine) InitTransTable() {
	// Clear the table by zeroing entries
	for i := range eng.TransTable {
		eng.TransTable[i] = TransTableEntry{}
	}
	eng.transTableHits = 0
}

// CleanupTransTable is a no-op for fixed array
func (eng *Engine) CleanupTransTable() {
	// No-op for fixed array, or could clear specific entries
}

// TransTableInsert stores a position in the transposition table
func (eng *Engine) TransTableInsert(hash uint64, score Score, bestMove Move, depth int, flag CutOffFlag) {
	idx := hash & TT_MASK
	entry := &eng.TransTable[idx]

	// Replacement scheme
	if entry.Key == hash {
		// Same position - use smarter replacement
		// Don't replace EXACT entries with bound entries unless significantly deeper
		if entry.Flag == EXACT && flag != EXACT && depth <= int(entry.Depth)+2 {
			return
		}
		// Don't replace with shallower non-EXACT entries
		if flag != EXACT && depth <= int(entry.Depth)-3 {
			return
		}
	} else if entry.Key != 0 {
		// Different position - use depth-preferred replacement
		if flag != EXACT && int(entry.Depth) > depth {
			return // Don't replace deeper entries with shallower bounds
		}
	}

	entry.Key = hash
	entry.Score = score
	entry.Best = bestMove
	entry.Depth = int8(depth)
	entry.Flag = flag
}

// TransTableProbe looks up a position in the transposition table
func (eng *Engine) TransTableProbe(hash uint64, alpha Score, beta Score, depth int) (*TransTableEntry, bool) {
	idx := hash & TT_MASK
	entry := &eng.TransTable[idx]

	// Check if entry exists and matches our position
	if entry.Key != hash {
		return nil, false
	}

	// Check if depth is sufficient
	if int(entry.Depth) < depth {
		// Return the entry for move ordering but don't use the score
		return entry, false
	}

	eng.transTableHits++

	if entry.Flag == EXACT {
		return entry, true
	} else if entry.Flag == LOWER_BOUND {
		if entry.Score >= beta {
			return entry, true
		}
	} else if entry.Flag == UPPER_BOUND {
		if entry.Score <= alpha {
			return entry, true
		}
	}

	return entry, false
}

// TransTableProbeBestMove returns the best move from TT if available
func (eng *Engine) TransTableProbeBestMove(hash uint64) (Move, bool) {
	idx := hash & TT_MASK
	entry := &eng.TransTable[idx]

	if entry.Key == hash && entry.Best.flag != NO_MOVE {
		return entry.Best, true
	}
	return NullMove, false
}
