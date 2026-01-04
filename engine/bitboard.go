package engine

import (
	"fmt"
	"math/bits"
)

type Bitboard uint64

var deBruijn = [64]uint{
	0, 47, 1, 56, 48, 27, 2, 60,
	57, 49, 41, 37, 28, 16, 3, 61,
	54, 58, 35, 52, 50, 42, 21, 44,
	38, 32, 29, 23, 17, 11, 4, 62,
	46, 55, 26, 59, 40, 36, 15, 53,
	34, 51, 20, 43, 31, 22, 10, 45,
	25, 39, 14, 33, 19, 30, 9, 24,
	13, 18, 8, 12, 7, 6, 5, 63,
}

func (bitboard *Bitboard) SetBit(n uint) {

	*bitboard |= SET_MASK[n]

	//*bitboard |= Bitboard(1) << n
}

func (bitboard *Bitboard) ClearBit(n uint) {

	*bitboard &= RESET_MASK[n]

	//*bitboard &= ^(Bitboard(1) << n)
}

func (bitboard *Bitboard) ToggleBit(n uint) {

	*bitboard ^= SET_MASK[n]

	//*bitboard ^= Bitboard(1) << n
}

func (bitboard Bitboard) TestBit(n uint) bool {

	return SET_MASK[n]&bitboard != 0

	//return bitboard>>n&1 == 1
}

func (bitboard Bitboard) PopCount() uint {

	b := bitboard
	b -= (b >> 1) & 0x5555555555555555
	b = ((b >> 2) & 0x3333333333333333) + (b & 0x3333333333333333)
	b = ((b >> 4) + b) & 0x0F0F0F0F0F0F0F0F
	return uint((b * 0x0101010101010101) >> 56)
}

func (bitboard Bitboard) Lsb() uint {

	return deBruijn[((bitboard^(bitboard-1))*0x03F79D71B4CB0A89)>>58]
}

func (bitboard *Bitboard) Pop() uint {

	mask := *bitboard ^ (*bitboard - 1)
	*bitboard &= *bitboard - 1
	return deBruijn[(mask*0x03F79D71B4CB0A89)>>58]
}

func (bitboard Bitboard) Rotate90L() (rotated Bitboard) {

	return bitboard.FlipVertical().FlipDiagA1H8()
}

func (bitboard Bitboard) Rotate90R() (rotated Bitboard) {

	return bitboard.FlipDiagA1H8().FlipVertical()
}

func (bitboard Bitboard) Rotate45R() (rotated Bitboard) {

	b := uint64(bitboard)
	k1 := uint64(0xAAAAAAAAAAAAAAAA)
	k2 := uint64(0xCCCCCCCCCCCCCCCC)
	k4 := uint64(0xF0F0F0F0F0F0F0F0)
	b ^= k1 & (b ^ bits.RotateLeft64(b, -8))
	b ^= k2 & (b ^ bits.RotateLeft64(b, -16))
	b ^= k4 & (b ^ bits.RotateLeft64(b, -32))

	return Bitboard(b)
}

func (bitboard Bitboard) Rotate45L() (rotated Bitboard) {

	b := uint64(bitboard)
	k1 := uint64(0x5555555555555555)
	k2 := uint64(0x3333333333333333)
	k4 := uint64(0x0f0f0f0f0f0f0f0f)
	b ^= k1 & (b ^ bits.RotateLeft64(b, -8))
	b ^= k2 & (b ^ bits.RotateLeft64(b, -16))
	b ^= k4 & (b ^ bits.RotateLeft64(b, -32))

	return Bitboard(b)
}

func (bitboard Bitboard) FlipVertical() Bitboard {

	b := bitboard
	k1 := Bitboard(0x00FF00FF00FF00FF)
	k2 := Bitboard(0x0000FFFF0000FFFF)
	b = ((b >> 8) & k1) | ((b & k1) << 8)
	b = ((b >> 16) & k2) | ((b & k2) << 16)
	b = (b >> 32) | (b << 32)

	return b
}

func (bitboard Bitboard) MirrorHorizontal() Bitboard {

	b := bitboard
	k1 := Bitboard(0x5555555555555555)
	k2 := Bitboard(0x3333333333333333)
	k4 := Bitboard(0x0f0f0f0f0f0f0f0f)
	b = ((b >> 1) & k1) + 2*(b&k1)
	b = ((b >> 2) & k2) + 4*(b&k2)
	b = ((b >> 4) & k4) + 16*(b&k4)

	return b
}

func (bitboard Bitboard) FlipDiagA1H8() Bitboard {

	b := bitboard
	t := Bitboard(0)
	k1 := Bitboard(0x5500550055005500)
	k2 := Bitboard(0x3333000033330000)
	k4 := Bitboard(0x0f0f0f0f00000000)
	t = k4 & (b ^ (b << 28))
	b ^= t ^ (t >> 28)
	t = k2 & (b ^ (b << 14))
	b ^= t ^ (t >> 14)
	t = k1 & (b ^ (b << 7))
	b ^= t ^ (t >> 7)

	return b
}

func (bitboard Bitboard) FlipDiagA8H1() Bitboard {

	b := bitboard
	t := Bitboard(0)
	k1 := Bitboard(0xaa00aa00aa00aa00)
	k2 := Bitboard(0xcccc0000cccc0000)
	k4 := Bitboard(0xf0f0f0f00f0f0f0f)
	t = b ^ (b << 36)
	b ^= k4 & (t ^ (b >> 36))
	t = k2 & (b ^ (b << 18))
	b ^= t ^ (t >> 18)
	t = k1 & (b ^ (b << 9))
	b ^= t ^ (t >> 9)

	return b
}

func (bitboard Bitboard) Print() {

	for i := 7; i >= 0; i-- {
		r :=  Square(i).RankByte(bitboard)
		for k := 0; k < 8; k++ {
			fmt.Printf("%c ", '0'+(r&1))
			r >>= 1
		}
		fmt.Println()
	}
}
