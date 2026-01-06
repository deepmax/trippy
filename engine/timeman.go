package engine

import (
	"time"
)

// StartInfiniteTimeControl starts infinite time control (no time limit)
func (eng *Engine) StartInfiniteTimeControl() {
	eng.Abort = false
}

// StartPerMoveTimeControl starts per-move time control
func (eng *Engine) StartPerMoveTimeControl(movetime int) {
	eng.Abort = false

	timer := time.NewTimer(time.Duration(movetime) * time.Millisecond)

	go func() {
		<-timer.C
		eng.Abort = true
	}()
}

// StartPerGameTimeControl starts per-game time control with increment
func (eng *Engine) StartPerGameTimeControl(side Color, timeWhite int, timeBlack int, incWhite int, incBlack int, movesToGo int) {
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

	eng.StartPerMoveTimeControl(time / (movesToGo + 1))
}
