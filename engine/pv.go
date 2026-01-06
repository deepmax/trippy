package engine

// ExtractPV extracts the principal variation from TT
func (board *Board) ExtractPV(eng *Engine, maxDepth int) []Move {
	pv := make([]Move, 0, maxDepth)
	seen := make(map[uint64]bool)

	b := *board // Work on a copy
	if b.hash == 0 {
		b.InitHash()
	}

	for i := 0; i < maxDepth; i++ {
		hash := b.GetHash()
		if seen[hash] {
			break
		}
		seen[hash] = true

		move, ok := eng.TransTableProbeBestMove(hash)
		if !ok || move.flag == NO_MOVE {
			break
		}

		pv = append(pv, move)
		b.MakeMove(move)
	}

	return pv
}
