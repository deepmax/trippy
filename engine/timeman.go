package engine

import (
	"time"
)

var Abort = false

func InitTimeMan() {

}

func StartInfiniteTimeControl() {

	Abort = false
}

func StartPerMoveTimeControl(movetime int) {

	Abort = false

	timer := time.NewTimer(time.Duration(movetime) * time.Millisecond)

	go func() {
		<-timer.C
		Abort = true
	}()
}

func StartPerGameTimeControl(side Color, timeWhite int, timeBlack int, incWhite int, incBlack int, movesToGo int) {

	time := 0
	inc := 0

	if side == WHITE {
		time = timeWhite
		inc = incWhite
	} else {
		time = timeBlack
		inc = incBlack
	}

	if movesToGo == 0 {
		movesToGo = 60 // TODO
	}

	time += (movesToGo / 2) * inc

	StartPerMoveTimeControl(time / (movesToGo + 1))
}
