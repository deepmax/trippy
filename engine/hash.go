package engine

var ZorbrisPieceRandoms [12][64]uint64
var ZorbrisCastleRandoms [4]uint64
var ZorbristWhiteTurnRandom uint64
var ZorbristSquareRandoms [64]uint64

// xorshift64star is a simple, fast PRNG that works well for Zobrist hashing
// This avoids TinyGo issues with math/rand in init functions
func xorshift64star(seed uint64) uint64 {
	seed ^= seed >> 12
	seed ^= seed << 25
	seed ^= seed >> 27
	return seed * 0x2545F4914F6CDD1D
}

// init initializes Zobrist hash tables once at package load time
// Uses a deterministic PRNG instead of math/rand for TinyGo compatibility
func init() {
	// Use a fixed seed for reproducibility, but generate pseudo-random values
	seed := uint64(0x123456789ABCDEF0)

	seed = xorshift64star(seed)
	ZorbristWhiteTurnRandom = seed

	for i := 0; i < 4; i++ {
		seed = xorshift64star(seed)
		ZorbrisCastleRandoms[i] = seed
	}

	for i := 0; i < 12; i++ {
		for j := 0; j < 64; j++ {
			seed = xorshift64star(seed)
			ZorbrisPieceRandoms[i][j] = seed
		}
	}

	for i := 0; i < 64; i++ {
		seed = xorshift64star(seed)
		ZorbristSquareRandoms[i] = seed
	}
}

func (board *Board) Hash() (hash uint64) {

	hash = 0

	if board.turn == WHITE {
		hash ^= ZorbristWhiteTurnRandom
	}

	for i := CastleSide(0); i < 4; i++ {
		if board.castle&i == i {
			hash ^= ZorbrisCastleRandoms[i]
		}
	}

	hash ^= uint64(board.enpassant)

	occupied := board.whites | board.blacks

	for occupied != 0 {

		square := Square(occupied.Pop())

		if piece := board.Piece(square); piece != NO_PIECE {

			i := uint64(piece + 6)

			if piece > 0 {
				i -= 1
			}

			hash ^= ZorbrisPieceRandoms[i][square]
		}
	}

	return
}
