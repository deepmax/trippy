package engine

var TransTableHits uint64 = 0

type CutOffFlag uint8

const (
	EXACT CutOffFlag = iota
	UPPER_BOUND
	LOWER_BOUND
)

type TransTableEntry struct {
	Score Score
	Best  Board
	Depth int
	Flag  CutOffFlag
}

var TransTable map[uint64]*TransTableEntry

func InitTransTable() {

	TransTable = make(map[uint64]*TransTableEntry)

	TransTableHits = 0
}

func CleanupTransTable() {

	//for k, v := range TransTable {
	//	delete(TransTable, k)
	//}
	//
	//TransTableHitsLimited = 0
}

func TransTableInsert(hash uint64, score Score, bestChild *Board, depth int, flag CutOffFlag) {

	if hit, ok := TransTable[hash]; ok {
		// Don't replace EXACT entries with bound entries unless significantly deeper
		if hit.Flag == EXACT && flag != EXACT && depth <= hit.Depth+2 {
			return
		}
		// Don't replace with shallower non-EXACT entries
		if flag != EXACT && depth <= hit.Depth-3 {
			return
		}
	}

	TransTable[hash] = &TransTableEntry{score, *bestChild, depth, flag}
}

func TransTableProbe(hash uint64, alpha Score, beta Score, depth int) (*TransTableEntry, bool) {

	if hit, ok := TransTable[hash]; ok && hit.Depth >= depth {
		// Count this as a hit since we found an entry with sufficient depth
		TransTableHits++

		if hit.Flag == EXACT {
			// Exact score - always use it
			return hit, true
		} else if hit.Flag == LOWER_BOUND {
			// Lower bound: score is at least this value
			// If it's >= beta, we can cause a beta cutoff
			if hit.Score >= beta {
				return hit, true
			}
			// Otherwise, we can't use it to skip the search
		} else if hit.Flag == UPPER_BOUND {
			// Upper bound: score is at most this value
			// If it's <= alpha, we can cause an alpha cutoff
			if hit.Score <= alpha {
				return hit, true
			}
			// Otherwise, we can't use it to skip the search
		}
		// Entry found but doesn't cause cutoff - return false to continue search
		return nil, false
	}

	return nil, false
}
