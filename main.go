package main

import (
	"log"
	"trippy/engine"
)

func main() {
	log.Println("Starting Trippy Chess Engine")
	eng := engine.NewEngine()
	eng.InitLogger()

	//defer profile.Start().Stop()
	//defer profile.Start(profile.MemProfile).Stop()

	eng.UciLoop()
	// engine.Tester()

	// https://chess.stackexchange.com/questions/29716/positions-that-stump-engines
	// n1QBq1k1/5p1p/5KP1/p7/8/8/8/8 w - - 1 1

	// sg := engine.NewSelfGame("q5k1/5r2/3Q4/8/8/8/1K5n/8 w - - 0 1", engine.StartPerGameTimeControl, "d6g6 g8f8 g6d6 f8g8 d6g6 g8f8 g6d6 f8g8")
	// sg.SetTimeControl(300000, 300000, 100, 100, 75)
	// sg.Run()

	log.Println("Quitting")
}

// "q5k1/5r2/3Q4/8/8/8/1K5n/8 w - - 0 1" and sequence of moves are "d6g6 g8f8 g6d6 f8g8 d6g6 g8f8 g6d6 f8g8" // Draw by repetition
