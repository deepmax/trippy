package engine

var TransTableHits uint64 = 0

type CutOffFlag uint8

const (
	EXACT CutOffFlag = iota
	UPPER_BOUND
	LOWER_BOUND
)

type TransTableEntry struct {
	score Score
	best  Board
	depth int
	flag  CutOffFlag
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
		if flag != EXACT && depth <= hit.depth - 3 {
			return
		}
	}

	TransTable[hash] = &TransTableEntry{score, *bestChild, depth, flag}
}

func TransTableProbe(hash uint64, alpha Score, beta Score, depth int) (*TransTableEntry, bool) {

	if hit, ok := TransTable[hash]; ok && hit.depth >= depth {

		if hit.flag == EXACT {
			return hit, true
		} else if hit.flag == LOWER_BOUND {
			alpha = Max(alpha, hit.score)
		} else if hit.flag == UPPER_BOUND {
			beta = Min(beta, hit.score)
		}
		if alpha >= beta {
			return hit, true
		}
	}

	return nil, false
}
