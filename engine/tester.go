package engine

import (
	"fmt"
	"time"
)

func Tester() {

	eng := NewEngine()

	eng.UseQuiesce = true
	eng.UseNullMovePrune = false
	eng.UseLateMoveReduction = false
	eng.UseCheckExtension = true
	eng.UseReverseFutility = false
	eng.UseFutilityPrune = false
	eng.UseSeePrune = false
	eng.UseLateMovePrune = false
	eng.UseIIR = false

	var b Board

	// b.LoadBoard(INITIAL_FEN)
	// b.LoadBoard("5r1k/1p1b1p1p/p2ppb2/5P1B/1q6/1Pr3R1/2PQ2PP/5R1K w - - 0 1") // 1. Qh6 Rxg3 2. Bg6 Rxg6 3. fxg6 fxg6 4. Qxf8#
	b.LoadBoard("r4r1k/1R1R2p1/7p/8/8/3Q1Ppq/P7/6K1 w - - 0 1") // 1. Qh7+ Kxh7 2. Rxg7+ Kh8 3. Rh7+ Kg8 Rbg7#
	// b.LoadBoard("3b4/8/7p/5K1k/8/6p1/6P1/2R5 w - - 0 1") // 1. Rh1+ Bh4 2. Rh2 gxh2 3. g4#
	// b.LoadBoard("r1b1r1k1/ppp1qp1p/7Q/2p1n3/2Bp4/5N1P/PPP2PP1/R4RK1 w - - 0 16")
	// b.LoadBoard("7r/5pb1/3Q4/3Pn1k1/B3P1p1/4NqPp/PP3P1P/2R2RK1 b - - 0 1") // 1... Qg2+ 2. Nxg2 Nf3+ 3. Kh1 hxg2+ 4. Kxg2 Rxh2#
	// b.LoadBoard("n1QBq1k1/5p1p/5KP1/p7/8/8/8/8 w - - 1 1")

	// "q5k1/5r2/3Q4/8/8/8/1K5n/8 w - - 0 1" and sequence of moves are "d6g6 g8f8 g6d6 f8g8 d6g6 g8f8 g6d6 f8g8" // Draw by repetition

	// b.LoadBoard("q4rk1/8/3Q4/8/8/8/1K5n/8 w - - 0 1") // Draw by repetition
	fmt.Println(b.SaveBoard())
	b.Print()

	depth := 32

	t := time.Now()

	// Run the search
	score, bestMove := b.Deepening(eng, depth)

	te := time.Since(t).Nanoseconds() / 1000000000.0

	fmt.Println()

	// Extract PV using new method
	pvMoves := b.ExtractPV(eng, depth+5)
	pvStr := ""
	for _, m := range pvMoves {
		pvStr += MoveForPGN(&b, m) + " "
	}

	fmt.Println("PV   :", pvStr)
	fmt.Println("Best :", MoveForUCI(bestMove))
	fmt.Println("Score:", score)
	fmt.Println("Time :", te, "secs")
	fmt.Println("Nodes:", eng.ComputedNodes)
	fmt.Println("Hits :", eng.TransTableHits(), " TT-size:", TT_SIZE)

	// Show final position
	finalBoard := b
	for _, m := range pvMoves {
		finalBoard.MakeMove(m)
	}
	finalBoard.Print()
	fmt.Println("Final eval:", finalBoard.Eval())
}

/*
-	https://github.com/int8/gomcts
-	https://stackoverflow.com/questions/6807590/how-to-stop-a-goroutine
-	https://stackoverflow.com/questions/42606049/stop-all-recursive-functions-in-a-goroutine
-	chess.js chessboard.js ?!
-	TestBit or SET_MAKE, which one is faster? Example: board.Piece

-	https://github.com/christiandaley/JFresh/blob/master/src/Eval.c
-	http://www.chessbin.com/post/Piece-Square-Table
-	http://www.seanet.com:80/~brucemo/topics/topics.htm
-	http://web.archive.org/web/20060721061040/http://www.brucemo.com:80/compchess/programming/index.htm
-	https://github.com/AndyGrant/Ethereal/blob/master/src/search.c
-	https://github.com/GunshipPenguin/shallow-blue/blob/master/src/search.cc
-	https://github.com/christiandaley/JFresh/blob/master/src/Search.c
-	https://en.wikipedia.org/wiki/Negamax#Negamax_with_alpha_beta_pruning_and_transposition_tables
-	http://www.open-chess.org/viewtopic.php?f=5&t=2852
-	https://homepages.cwi.nl/~paulk/theses/Carolus.pdf
*/
