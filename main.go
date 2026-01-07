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

	// eng.UciLoop()
	engine.Tester()

	// https://chess.stackexchange.com/questions/29716/positions-that-stump-engines
	// n1QBq1k1/5p1p/5KP1/p7/8/8/8/8 w - - 1 1

	// sg := engine.NewSelfGame("q4rk1/8/3Q4/8/8/8/1K5n/8 w - - 0 1", engine.StartPerGameTimeControl)
	// sg.SetTimeControl(300000, 300000, 100, 100, 75)
	// sg.Run()

	log.Println("Quitting")
}
