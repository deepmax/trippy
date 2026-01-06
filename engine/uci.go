package engine

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync"
	"time"
)

var uciWaitGroup *sync.WaitGroup
var uciBoard Board

type UciGoParams struct {
	searchmoves string
	ponder      bool
	wtime       int
	btime       int
	winc        int
	binc        int
	movestogo   int
	depth       int
	nodes       int
	mate        int
	movetime    int
	infinite    bool
}

func UciLoop() {

	InitEngine()

	log.Println("-- Staring Trippy Chess Engine")

	uciBoard.LoadBoard(INITIAL_FEN)

	reader := bufio.NewReader(os.Stdin)

	for {
		input, err := reader.ReadString('\n')

		if err != nil && err == io.EOF {
			uciWaitGroup.Wait()
			break
		}

		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		log.Println(input)

		if input == "quit" {
			break
		} else if input == "uci" {
			UciUci()
		} else if input == "register" {
			UciRegister()
		} else if input == "ucinewgame" {
			UciNewGame()
		} else if input == "isready" {
			UciIsReady()
		} else if input == "board" {
			UciBoard()
		} else if input == "fen" {
			UciFen()
		} else if input == "stop" {
			UciStop()
		} else if strings.HasPrefix(input, "move") {
			UciMove(input[5:])
		} else if strings.HasPrefix(input, "position startpos") {
			if len(input) > 17 && strings.HasPrefix(input[18:], "moves") {
				UciPositionStart(input[24:])
			} else {
				UciPositionStart("")
			}
		} else if strings.HasPrefix(input, "position fen") {
			UciPositionFen(input[13:])
		} else if strings.HasPrefix(input, "go") {
			UciGo(UciParseGoParams(input))
		} else if input == "ponderhit" {
		} else if input == "setoption" {
		} else if input == "debug on" {
		} else if input == "debug off" {
		} else {
			fmt.Printf("Unknown or bad command: %s\n", input)
		}
	}

	log.Println("-- Quiting")
}

func InitEngine() {

	uciWaitGroup = &sync.WaitGroup{}

	InitZorbrisRandoms()
	InitTransTable()
	InitTimeMan()
}

func InitLogger() {

	//if err := os.MkdirAll("/var/log/trippy/", os.ModePerm); err != nil {
	//	println(err.Error())
	//}

	logName := fmt.Sprintf("trippy-%s.log", time.Now().Format("20060102150405"))
	logFile, err := os.OpenFile(logName, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		panic(err)
	}

	//syscall.Dup2(int(logFile.Fd()), 2)

	log.SetOutput(logFile)
	//log.SetOutput(io.MultiWriter(logFile, os.Stdout))

}

func UciUci() {

	fmt.Println("id name GoKing")
	fmt.Println("id author DeepMax")
	fmt.Println("uciok")
}

func UciRegister() {

	fmt.Println("register name DeepMax code 12345")
}

func UciNewGame() {

	Abort = true
	uciWaitGroup.Wait()
	Abort = false
	InitEngine()
}

func UciIsReady() {

	fmt.Println("readyok")
}

func UciBoard() {

	uciBoard.Print()
}

func UciFen() {

	fmt.Println(uciBoard.SaveBoard())
}

func UciStop() {

	Abort = true
	uciWaitGroup.Wait()
}

func UciPositionStart(moves string) {

	uciBoard.LoadBoard(INITIAL_FEN)
	//if len(input) > 17 && strings.HasPrefix(input[18:], "moves") {
	if len(moves) > 0 {
		uciBoard.ApplyMoveSeq(moves) // input[24:]
	}
}

func UciPositionFen(fen string) {

	uciBoard.LoadBoard(fen)
}

func UciMove(move string) {

	if move, err := uciBoard.MakeStringToMove(move); err == nil {
		uciWaitGroup.Wait()
		uciBoard = *move
	}
}

func UciParseGoParams(input string) (params UciGoParams) {

	fields := strings.Fields(input)

	count := len(fields)

	params.depth = MAX_DEPTH

	if count == 1 {
		params.infinite = true
		return
	}

	for i := 1; i < count; i++ {

		if fields[i] == "wtime" && i < count {
			if _, err := fmt.Sscanf(fields[i+1], "%d", &params.wtime); err != nil {
				continue
			}
			i++
		}
		if fields[i] == "btime" && i < count {
			if _, err := fmt.Sscanf(fields[i+1], "%d", &params.btime); err != nil {
				continue
			}
			i++
		}
		if fields[i] == "winc" && i < count {
			if _, err := fmt.Sscanf(fields[i+1], "%d", &params.winc); err != nil {
				continue
			}
			i++
		}
		if fields[i] == "binc" && i < count {
			if _, err := fmt.Sscanf(fields[i+1], "%d", &params.binc); err != nil {
				continue
			}
			i++
		}
		if fields[i] == "movestogo" && i < count {
			if _, err := fmt.Sscanf(fields[i+1], "%d", &params.movestogo); err != nil {
				continue
			}
			i++
		}
		if fields[i] == "depth" && i < count {
			if _, err := fmt.Sscanf(fields[i+1], "%d", &params.depth); err != nil {
				continue
			}
			i++
		}
		if fields[i] == "nodes" && i < count {
			if _, err := fmt.Sscanf(fields[i+1], "%d", &params.nodes); err != nil {
				continue
			}
			i++
		}
		if fields[i] == "mate" && i < count {
			if _, err := fmt.Sscanf(fields[i+1], "%d", &params.mate); err != nil {
				continue
			}
			i++
		}
		if fields[i] == "movetime" && i < count {
			if _, err := fmt.Sscanf(fields[i+1], "%d", &params.movetime); err != nil {
				continue
			}
			i++
		}
		if fields[i] == "infinite" {
			params.infinite = true
		}
		if fields[i] == "ponder" {
			params.ponder = true
		}
		if fields[i] == "searchmoves" {
			// TODO
		}
	}

	return
}

func UciGo(params UciGoParams) {

	Abort = true
	uciWaitGroup.Wait()
	Abort = false

	uciWaitGroup.Add(1)
	go func() {
		defer uciWaitGroup.Done()

		_, pv := uciBoard.Deepening(params.depth)

		fmt.Println("bestmove", pv.MoveAt(0))
		log.Println("bestmove", pv.MoveAt(0))
	}()

	if params.infinite {
		StartInfiniteTimeControl()
	} else if params.movetime > 0 {
		StartPerMoveTimeControl(params.movetime)
	} else {
		StartPerGameTimeControl(uciBoard.turn, params.wtime, params.btime, params.winc, params.binc, params.movestogo)
	}
}

// formatUciScore formats a score for UCI output (cp or mate)
func formatUciScore(score Score, depth int) string {
	if score >= MATE_SCORE {
		// Mate in X moves (positive for winning)
		// MateDepth adds depth to mate scores: score = original_mate_score + depth
		// Mate scores typically encode distance: mate_in_N = MATE_SCORE - N
		// So: original_mate_score = score - depth, and N = MATE_SCORE - original_mate_score
		originalMateScore := score - Score(depth)
		mateInPlies := int(MATE_SCORE - originalMateScore)
		// Convert plies to moves (1 move = 2 plies), round up
		mateInMoves := (mateInPlies + 1) / 2
		if mateInMoves < 1 {
			mateInMoves = 1
		}
		// Cap at reasonable value (mate in 100 moves max)
		if mateInMoves > 100 {
			mateInMoves = 100
		}
		return fmt.Sprintf("mate %d", mateInMoves)
	} else if score <= -MATE_SCORE {
		// Mate in X moves (negative for losing)
		originalMateScore := score + Score(depth)
		mateInPlies := int(originalMateScore + MATE_SCORE)
		mateInMoves := -(mateInPlies + 1) / 2
		if mateInMoves > -1 {
			mateInMoves = -1
		}
		// Cap at reasonable value
		if mateInMoves < -100 {
			mateInMoves = -100
		}
		return fmt.Sprintf("mate %d", mateInMoves)
	}
	// Centipawns
	return fmt.Sprintf("cp %d", int(score))
}

// outputUciInfo outputs UCI info string with depth, score, nodes, time, nps, tbhits, and pv
func outputUciInfo(depth int, score Score, nodes int64, elapsedMs int, pv Pv) {
	scoreStr := formatUciScore(score, depth)
	pvString := pv.LineString()

	// Calculate nodes per second
	var nps int64 = 0
	if elapsedMs > 0 {
		nps = (nodes * 1000) / int64(elapsedMs)
	}

	tbhits := int64(TransTableHits)

	if pvString != "" {
		fmt.Printf("info depth %d score %s nodes %d time %d nps %d tbhits %d pv %s\n", depth, scoreStr, nodes, elapsedMs, nps, tbhits, pvString)
	} else {
		fmt.Printf("info depth %d score %s nodes %d time %d nps %d tbhits %d\n", depth, scoreStr, nodes, elapsedMs, nps, tbhits)
	}
}
