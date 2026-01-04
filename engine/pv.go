package engine

type Pv []Board

func (pv *Pv) Append(board *Board) {

	*pv = append(*pv, *board)
}

func (pv *Pv) Merge(pv2 Pv) {

	*pv = append(*pv, pv2...)
}

func (pv *Pv) Assign(pv2 Pv) {

	*pv = nil
	*pv = append(*pv, pv2...)
}

func (pv *Pv) Clear() {

	*pv = nil
}

func (pv Pv) Last() *Board {

	return pv.At(len(pv) - 1)
}

func (pv Pv) At(i int) *Board {

	if i >= 0 && i < len(pv) {
		return &pv[i]
	}
	return nil
}

func (pv Pv) Find(board *Board) bool {

	for i := range pv {
		if pv[i].Equals(board) {
			return true
		}
	}
	return false
}

func (pv Pv) Len() int {

	return len(pv)
}

func (pv Pv) Clone() Pv {

	return append([]Board(nil), pv...)
}

func (pv Pv) MoveAt(i int) (best string) {

	if len(pv) > i + 1 {
		best = pv[i].MakeMoveToString(&pv[i+1])
	}

	return
}

func (pv Pv) LineString() (line string) {

	last := len(pv) - 1

	if last < 0 {
		return ""
	}

	for i := 0; i < last; i++ {
		line += pv[i].MakeMoveToString(&pv[i+1]) + " "
	}

	return
}

func (board *Board) MakePv() (pv *Pv) {

	pv = &Pv{}

	pv.Append(board)

	b := board

	repeated := make(map[uint64]*Board)

	for b != nil {
		hash := b.Hash()

		if _, ok := repeated[hash]; ok {
			break
		}

		if h, ok := TransTable[hash]; ok {

			if h.best.move.flag == NO_MOVE {
				break
			}

			b = &h.best

			pv.Append(b)

			repeated[hash] = b
		} else {
			break
		}
	}

	return
}
