package engine

import (
	"sync"
)

// Engine encapsulates all instance-specific state for a chess engine
type Engine struct {
	// Engine name
	Name string

	// Transposition table
	TransTable     [TT_SIZE]TransTableEntry
	transTableHits uint64

	// Search state
	ComputedNodes      int64
	CurrentIteration   int
	SearchHistoryStack [MAX_DEPTH + 200]uint64
	SearchHistoryLen   int
	Abort              bool

	// Move ordering
	KillerMoves      [MAX_DEPTH][2]Move
	HistoryHeuristic [2][64][64]int32

	// Pruning technique flags - enable/disable for testing
	// Note: LMR, LMP, IIR can cause missed mates when using direct Search() with full window
	// They work correctly with iterative deepening (Deepening function)
	UseQuiesce           bool
	UseNullMovePrune     bool
	UseLateMoveReduction bool
	UseCheckExtension    bool
	UseReverseFutility   bool
	UseFutilityPrune     bool
	UseSeePrune          bool
	UseLateMovePrune     bool
	UseIIR               bool

	// UCI state
	Board     Board
	WaitGroup *sync.WaitGroup
	Debug     bool

	// Mutex for thread safety (if concurrent access is needed)
	Mu sync.RWMutex
}

// NewEngine creates a new engine instance with initialized state
func NewEngine() *Engine {
	eng := &Engine{
		Name:                 "trippy",
		WaitGroup:            &sync.WaitGroup{},
		UseQuiesce:           true,
		UseNullMovePrune:     true,
		UseLateMoveReduction: true,
		UseCheckExtension:    true,
		UseReverseFutility:   true,
		UseFutilityPrune:     true,
		UseSeePrune:          true,
		UseLateMovePrune:     true,
		UseIIR:               true,
	}
	eng.InitTransTable()
	return eng
}

// PushSearchHistory adds a hash to the search history
// Bounds check prevents overflow - silently ignores if stack is full
func (eng *Engine) PushSearchHistory(hash uint64) {
	capacity := len(eng.SearchHistoryStack)
	if eng.SearchHistoryLen < capacity {
		eng.SearchHistoryStack[eng.SearchHistoryLen] = hash
		eng.SearchHistoryLen++
	}
	// If stack is full, silently ignore (prevents panic, recent history is more important)
}

// PopSearchHistory removes the last hash from search history
func (eng *Engine) PopSearchHistory() {
	if eng.SearchHistoryLen > 0 {
		eng.SearchHistoryLen--
	}
}

// IsDrawByRepetitionSearch checks for repetition using the engine's history stack
func (eng *Engine) IsDrawByRepetitionSearch(hash uint64) bool {
	count := 0
	for i := 0; i < eng.SearchHistoryLen; i++ {
		if eng.SearchHistoryStack[i] == hash {
			count++
			if count >= 2 {
				return true
			}
		}
	}
	return false
}

// TransTableHits returns the number of transposition table hits
func (eng *Engine) TransTableHits() uint64 {
	return eng.transTableHits
}
