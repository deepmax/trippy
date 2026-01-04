package engine

import (
	"errors"
	"strings"
)

type Square uint8

const (
	A1 Square = iota
	B1
	C1
	D1
	E1
	F1
	G1
	H1
	A2
	B2
	C2
	D2
	E2
	F2
	G2
	H2
	A3
	B3
	C3
	D3
	E3
	F3
	G3
	H3
	A4
	B4
	C4
	D4
	E4
	F4
	G4
	H4
	A5
	B5
	C5
	D5
	E5
	F5
	G5
	H5
	A6
	B6
	C6
	D6
	E6
	F6
	G6
	H6
	A7
	B7
	C7
	D7
	E7
	F7
	G7
	H7
	A8
	B8
	C8
	D8
	E8
	F8
	G8
	H8
)

func ToSquare(file int, rank int) Square {
	return Square(rank<<3 + file)
}

func (s Square) RankByte(i Bitboard) Square {
	return Square((i >> (s << 3)) & 0xFF)
}

func (s Square) Rank() Square {
	return s >> 3
}

func (s Square) File() Square {
	return s & 7
}

func SquareToLabel(s Square) string {

	return string('A'+uint(s.File())) + string('1'+uint(s.Rank()))
}

func LabelToSquare(label string) (Square, error) {

	if len(label) != 2 {
		return A1, errors.New("Invalid square")
	}

	label = strings.ToUpper(label)

	return ToSquare(int(label[0]-'A'), int(label[1]-'0')-1), nil
}

func (s Square) Rotate90R() (sq Square) {

	// ROTATE_90R[uint(sq)]

	sq = (((s >> 3) | (s << 3)) & 63) ^ 56
	sq = Square((uint32(s) * 0x20800000 >> 26) ^ 56)

	return
}

func (s Square) Rotate90L() (sq Square) {

	// ROTATE_90L[uint(sq)]

	sq = (((s >> 3) | (s << 3)) & 63) ^ 7
	sq = Square((uint32(s)*0x20800000)>>26 ^ 7)

	return
}

func (s Square) Rotate45R() (sq Square) {

	sq = Square((s + 8*(sq&7)) & 63)

	return
}

func (s Square) Rotate45L() (sq Square) {

	// ROTATE_UN_45[uint(sq)]

	sq = Square((s + 8*((s&7)^7)) & 63)

	return
}
