package engine

import "math/rand"

var ZorbrisPieceRandoms [12][64]uint64
var ZorbrisCastleRandoms [4]uint64
var ZorbristWhiteTurnRandom uint64
var ZorbristSquareRandoms [64]uint64

// init initializes Zobrist hash tables once at package load time
func init() {
	ZorbristWhiteTurnRandom = rand.Uint64()

	for i := 0; i < 4; i++ {
		ZorbrisCastleRandoms[i] = rand.Uint64()
	}

	for i := 0; i < 12; i++ {
		for j := 0; j < 64; j++ {
			ZorbrisPieceRandoms[i][j] = rand.Uint64()
		}
	}

	for i := 0; i < 64; i++ {
		ZorbristSquareRandoms[i] = rand.Uint64()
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
