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

	// engine.UciLoop()
	engine.Tester()

	// sg := engine.NewSelfGame("6k1/8/6K1/6R1/8/8/8/8 w - - 0 1", engine.StartPerGameTimeControl)
	// sg.SetTimeControl(300000, 300000, 100, 100, 75)
	// sg.Run()

	log.Println("Quitting")
}
