package engine

import (
	"fmt"
	"math/bits"
)

type Bitboard uint64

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

// PopCount returns the number of set bits (population count).
// Uses math/bits.OnesCount64 which compiles to POPCNT instruction on x86-64
// when available, providing significant performance improvement.
func (bitboard Bitboard) PopCount() uint {
	return uint(bits.OnesCount64(uint64(bitboard)))
}

// Lsb returns the index of the least significant bit (0-63).
// Returns 64 if bitboard is 0.
// Uses math/bits.TrailingZeros64 which compiles to BSF (Bit Scan Forward)
// instruction on x86-64, providing significant performance improvement.
func (bitboard Bitboard) Lsb() uint {
	if bitboard == 0 {
		return 64
	}
	return uint(bits.TrailingZeros64(uint64(bitboard)))
}

// Pop returns and clears the least significant bit.
// Returns 64 if bitboard is 0.
// Uses math/bits.TrailingZeros64 which compiles to BSF instruction on x86-64.
func (bitboard *Bitboard) Pop() uint {
	if *bitboard == 0 {
		return 64
	}
	lsb := uint(bits.TrailingZeros64(uint64(*bitboard)))
	*bitboard &= *bitboard - 1 // Clear the least significant bit
	return lsb
}

// Msb returns the index of the most significant bit (0-63).
// Returns 64 if bitboard is 0.
// Uses math/bits.LeadingZeros64 which compiles to BSR (Bit Scan Reverse)
// instruction on x86-64, providing significant performance improvement.
func (bitboard Bitboard) Msb() uint {
	if bitboard == 0 {
		return 64
	}
	return 63 - uint(bits.LeadingZeros64(uint64(bitboard)))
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
		r := Square(i).RankByte(bitboard)
		for k := 0; k < 8; k++ {
			fmt.Printf("%c ", '0'+(r&1))
			r >>= 1
		}
		fmt.Println()
	}
}
