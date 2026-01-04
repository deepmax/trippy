package tests

import (
	"testing"
	. "trippy/engine"
)

func TestBoard_IsChecked(t *testing.T) {

	var b Board

	b.LoadBoard("1n6/2b1r3/3p1p2/p1p4Q/5k2/5P2/PP4PP/2R1R1K1 w - - 6 34")

	if b.IsChecked(WHITE) {
		t.Error("Expected no checks, but got white check")
	}

	if b.IsChecked(BLACK) {
		t.Error("Expected no checks, but got black check")
	}

	b.LoadBoard("8/8/6k1/7p/7K/4r2P/8/8 w - - 0 53")

	if b.IsChecked(WHITE) {
		t.Error("White is not in check")
	}
}

func init() {
	InitZorbrisRandoms()
	InitTransTable()
	// InitAttackerTable()
}
