package engine

import (
	"fmt"
	"time"
)

func Tester() {

	InitEngine()

	var b Board

	// b.LoadBoard(INITIAL_FEN)
	// b.LoadBoard(INITIAL_FEN)
	// b.LoadBoard("5r1k/1p1b1p1p/p2ppb2/5P1B/1q6/1Pr3R1/2PQ2PP/5R1K w - - 0 1") // 1. Qh6 Rxg3 2. Bg6 Rxg6 3. fxg6 fxg6 4. Qxf8#
	b.LoadBoard("r4r1k/1R1R2p1/7p/8/8/3Q1Ppq/P7/6K1 w - - 0 1") // 1. Qh7+ Kxh7 2. Rxg7+ Kh8 3. Rh7+ Kg8 Rbg7#
	// b.LoadBoard("3b4/8/7p/5K1k/8/6p1/6P1/2R5 w - - 0 1") // 1. Rh1+ Bh4 2. Rh2 gxh2 3. g4#

	fmt.Println(b.SaveBoard())
	b.Print()

	depth := 10

	t := time.Now()

	// Run the search
	score, bestMove := b.Deepening(depth)

	te := time.Since(t).Nanoseconds() / 1000000000.0

	fmt.Println()

	// Extract PV using new method
	pvMoves := b.ExtractPV(depth + 5)
	pvStr := ""
	for _, m := range pvMoves {
		pvStr += MoveToUCI(m) + " "
	}

	fmt.Println("PV   :", pvStr)
	fmt.Println("Best :", MoveToUCI(bestMove))
	fmt.Println("Score:", score)
	fmt.Println("Time :", te, "secs")
	fmt.Println("Nodes:", ComputedNodes)
	fmt.Println("Hits :", TransTableHits, " TT-size:", TT_SIZE)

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

//b.LoadBoard("5r1k/4Qpq1/4p3/1p1p2P1/2p2P2/1p2P3/3P4/BK6 b - - 0 0") // Horizon
//b.LoadBoard("1n6/2b1r3/3p1p2/p1p4Q/5k2/5P2/PP4PP/2R1R1K1 w - - 6 34") // Mate in 1
//b.LoadBoard("4k3/7Q/4K3/8/8/8/8/8 w - - 0 1") // Mate in 1
//b.LoadBoard("5r1k/1p1b1p1p/p2ppb2/5P1B/1q6/1Pr3R1/2PQ2PP/5R1K w - - 0 1") // 1. Qh6 Rxg3 2. Bg6 Rxg6 3. fxg6 fxg6 4. Qxf8#
//b.LoadBoard("8/8/8/8/8/5k2/6r1/7K b - - 0 1") // Null move has problem here
//b.LoadBoard("4k3/5bp1/1p5p/p7/8/1P4P1/P2B3P/4K3 w - - 0 1") // Attack count
//b.LoadBoard("3rk2n/P7/1K6/3B4/8/8/8/8 w - - 0 1")
//b.LoadBoard("r1bqk2r/pp1p2pp/6n1/b2QP3/2N2p2/PB3N2/1P4P1/R4RK1 b kq - 0 23")
//b.LoadBoard("2R5/8/6K1/1Q6/6P1/8/k7/8 w - - 0 1") // Mate in 1
//b.LoadBoard("r1bqkb1r/ppp1p2p/5p2/8/1n1NQ3/PP1P4/1BP2PPP/R3KB1R b KQkq - 0 13")
//b.LoadBoard("r3k2r/p5Pp/1p6/QPp3p1/2n4b/2P3P1/P5BP/R3K2R w KQkq c6 0 1")
//b.LoadBoard("4r3/p2n1kp1/2bb3p/2P5/P7/4B1PP/1N3P2/2R1R1K1 b - - 0 34")
//b.LoadBoard("2rq1rk1/pp3pp1/6bp/2b1p3/P2nN1P1/3Q1N2/1PPP1P1P/R1B1K2R w KQ - 3 15") // Quies & Asp
//b.LoadBoard("rnbq1rk1/pp3ppp/4pn2/2pp4/2PP4/P1P1PN2/5PPP/R1BQKB1R w KQ - 1 8") // Bug
//b.LoadBoard("7k/p2r4/7p/5p1p/1P1P3P/8/5R2/7K w - - 0 1")
//b.LoadBoard("r1bq1rk1/pppn1ppp/3b1n2/3pp3/3P4/2NBPN2/PPP2PPP/R1BQK2R w KQ - 0 8") // Bd2?
//b.LoadBoard("r3kb1r/ppp2pp1/n2p1n1p/3Pp3/1P2P3/P1N2N1q/2PBKP1P/R2Q2R1 w kq - 0 13")
//b.LoadBoard("5r1k/1p1b1p1p/p2ppb1Q/5P1B/1q6/1P4r1/2P3PP/5R1K w - - 0 2") // bug
//b.LoadBoard("r2qk2r/2pbb1pp/1pn1p3/3pP3/3P2n1/p1PB1N2/PPQB2PP/2K2R1R w kq - 0 14") // bad attack
//b.LoadBoard("2r2rk1/2R2p1p/5Pp1/2R1P1P1/5K2/8/p7/8 w - - 0 1")
//b.LoadBoard("8/8/8/8/4K2k/8/6p1/8 b - - 0 1")
//b.LoadBoard("8/k7/3p4/p2P1p2/P2P1P2/8/8/K7 w - - ") // Fine #70
//b.LoadBoard("2r1k2r/5p1p/6p1/8/8/6P1/5P1P/1R2K2R w Kk - 0 1") // castles
//b.LoadBoard("2k5/p1p2p2/2p5/P2p4/3Q1P2/2P5/K1q5/8 w - - 3 40") // mate ?!
//b.LoadBoard("r2qk2r/ppp2ppp/2n1b3/3n4/5N2/3P1P2/PPP3PP/R1BQKB1R b KQkq - 0 22")
//b.LoadBoard("2r2rk1/1b2bppp/p2qpn2/n3N3/Pp1P3P/3BB3/NP2QPP1/R2R2K1 w - - 2 18")
//b.LoadBoard("r1b1k2r/ppppnppp/2n2q2/2b5/3NP3/2P1B3/PP3PPP/RN1QKB1R w KQkq - 0 1")
//b.LoadBoard("k7/2PK4/8/8/8/8/8/8 w - - 0 1")
//b.LoadBoard("r3k2r/1ppbb3/2q1p3/p3P1p1/P1BBp2p/4P1P1/1PP1Q2P/R3K2R w KQkq - 0 35")
//b.LoadBoard("r7/5p1p/2k4P/1pP1BP2/4P3/8/6K1/3R4 w - - 2 37")
//b.LoadBoard("6k1/5rpp/K2n4/2q5/8/1Q2P3/2P5/8 w - - 2 39")
//b.LoadBoard("rn1q1rk1/1pp2ppp/3p4/1p1n1b2/P3p3/3PPP2/2PB2PP/R2QKBNR w KQ - 0 12")
//b.LoadBoard("r2qk2r/2pbb1pp/1pn1p3/3pP3/p2P2n1/2PB1N2/PPQB2PP/2K2R1R b kq - 1 13") // bad defense

//b.LoadBoard("r1q2rk1/8/7Q/2p5/8/3n4/6PP/6BK w - - 0 1") // Draw by rep
// b.LoadBoard("8/p3rpk1/2r2p1p/2p5/3pP3/3B3R/5PPP/2R3K1 w - - 12 36") // Draw by rep

//b.LoadBoard("8/8/8/2B5/8/5KNk/8/8 w - - 24 49") // Mate in 18

//b.LoadBoard("r2q1rk1/p1p3b1/2p1bnpp/8/2P1p3/2N1P1PN/PPQB3P/R4RK1 w - - 0 15")

//b.LoadBoard("4k3/p1p4p/1p3ppp/8/2P1p3/P1P1P3/2P1P1PP/4K3 w - - 0 1") // Pawns

//b.LoadBoard("2k4r/2pp4/8/8/6n1/6P1/5PBP/1R4K1 w - - 0 1") // Kings

//b.LoadBoard("4N3/4P3/4P3/4P3/kpppPppp/4P3/4P3/4K3 w - - 0 1")

//b.LoadBoard("6k1/ppbb3p/2ppr1p1/4r3/1PP1N3/5B2/P4PPP/R2R2K1 w - - 1 23") // depth 8 bad move bad eval
