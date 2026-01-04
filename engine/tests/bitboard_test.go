package tests

import (
	"testing"
	. "trippy/engine"
)

func TestBitboard_SetBit(t *testing.T) {

	var b Bitboard = 0

	b.SetBit(0)

	if b != 1 {
		t.Errorf("Expected value 0x1, but got %X", b)
	}

	b.SetBit(63)

	if b != 0x8000000000000001 {
		t.Errorf("Expected value 0x8000000000000000, but got %X", b)
	}
}

func TestBitboard_ClearBit(t *testing.T) {

	var b Bitboard = 0x8000000000000001

	b.ClearBit(63)

	if b != 1 {
		t.Errorf("Expected value 0x1, but got %X", b)
	}

	b.ClearBit(0)

	if b != 0x0 {
		t.Errorf("Expected value 0x0, but got %X", b)
	}
}

func TestBitboard_ToggleBit(t *testing.T) {

	var b Bitboard = 0x8000000000000000

	b.ToggleBit(63)

	if b != 0 {
		t.Errorf("Expected value 0x0, but got %X", b)
	}

	b.ToggleBit(0)

	if b != 0x1 {
		t.Errorf("Expected value 0x1, but got %X", b)
	}
}

func TestBitboard_TestBit(t *testing.T) {

	var b Bitboard = 0x8000000000000001

	if !b.TestBit(63) {
		t.Errorf("Expected a bit in position 63, but got %X", b)
	}

	if !b.TestBit(0) {
		t.Errorf("Expected a bit in position 0, but got %X", b)
	}
}

func TestBitboard_PopCount(t *testing.T) {

	var b Bitboard = 0x104000A002200810

	if b.PopCount() != 8 {
		t.Errorf("Expected 8 bits in %X", b)
	}
}

func TestBitboard_Lsb(t *testing.T) {

	var b Bitboard = 0x104000A002200810

	if b.Lsb() != 4 {
		t.Errorf("Expected LSB equals 4 in %X", b)
	}
}

func TestBitboard_Pop(t *testing.T) {

	var b Bitboard = 0x104000A002200810

	lsb := b.Pop()

	if lsb != 4 {
		t.Errorf("Expected Pop-LSB equals 4 in %X", b)
	}

	if b != 0x104000A002200800 {
		t.Errorf("Expected Pop equals 0x104000A002200800, but got %X", b)
	}
}
