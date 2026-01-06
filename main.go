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

	log.Println("Quitting")
}
