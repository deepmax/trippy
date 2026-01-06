package main

import (
	"trippy/engine"
)

func main() {
	engine.InitLogger()

	//defer profile.Start().Stop()
	//defer profile.Start(profile.MemProfile).Stop()

	engine.UciLoop()
	// engine.Tester()
}
