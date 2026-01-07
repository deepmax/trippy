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

type UciGoParams struct {
	searchmoves []string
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

// UciLoop starts the UCI protocol loop
func (eng *Engine) UciLoop() {
	eng.InitTransTable()
	eng.WaitGroup = &sync.WaitGroup{}

	if eng.Name == "" {
		eng.Name = "trippy"
	}
	log.Printf("-- Starting %s Chess Engine\n", eng.Name)

	eng.Board.LoadBoard(INITIAL_FEN)

	reader := bufio.NewReader(os.Stdin)

	for {
		input, err := reader.ReadString('\n')

		if err != nil && err == io.EOF {
			eng.WaitGroup.Wait()
			break
		}

		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		log.Println(">> " + input)

		tokens := strings.Fields(input)
		if len(tokens) == 0 {
			continue
		}

		cmd := tokens[0]

		switch cmd {
		case "quit":
			eng.UciStop()
			return

		case "uci":
			eng.UciUci()

		case "debug":
			if len(tokens) > 1 {
				eng.Debug = tokens[1] == "on"
			}

		case "isready":
			eng.UciIsReady()

		case "ucinewgame":
			eng.UciNewGame()

		case "position":
			eng.UciPosition(tokens[1:])

		case "go":
			eng.UciGo(UciParseGoParams(tokens[1:]))

		case "stop":
			eng.UciStop()

		case "ponderhit":
			// Simplified: just continue searching (no special ponder handling)

		case "help":
			eng.UciHelp()

		case "board":
			eng.UciBoard()

		default:
			if eng.Debug {
				fmt.Printf("info string unknown command: %s\n", cmd)
			}
		}
	}

	log.Println("-- Quitting")
}

func (eng *Engine) InitLogger() {
	if eng.Name == "" {
		eng.Name = "trippy"
	}

	logFile, err := os.OpenFile(eng.Name+".log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		panic(err)
	}

	log.SetOutput(logFile)

	log.Println("Logging to", eng.Name+".log", "at", time.Now().Format("2006-01-02 15:04:05"))
}

func (eng *Engine) UciUci() {
	if eng.Name == "" {
		eng.Name = "trippy"
	}
	fmt.Printf("id name %s\n", eng.Name)
	fmt.Println("id author DeepMax")
	fmt.Println("uciok")
}

func (eng *Engine) UciNewGame() {
	eng.Abort = true
	eng.WaitGroup.Wait()
	eng.Abort = false
	eng.InitTransTable()
	eng.Board.LoadBoard(INITIAL_FEN)
}

func (eng *Engine) UciIsReady() {
	fmt.Println("readyok")
}

func (eng *Engine) UciHelp() {
	help := `
Trippy Chess Engine - Available Commands
=========================================

UCI Protocol Commands:
  uci           Identify engine and show UCI options
                Example: uci

  isready       Check if engine is ready
                Example: isready

  ucinewgame    Reset the engine for a new game
                Example: ucinewgame

  position      Set up a position on the board
                - startpos: initial chess position
                - fen <string>: custom position in FEN notation
                - moves <move1> <move2>...: apply moves after position
                Examples:
                  position startpos
                  position startpos moves e2e4 e7e5
                  position fen rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1

  go            Start searching for the best move
                - depth <n>: search to depth n
                - movetime <ms>: search for exactly ms milliseconds
                - wtime/btime <ms>: time remaining for white/black
                - winc/binc <ms>: increment per move for white/black
                - infinite: search until 'stop' command
                Examples:
                  go depth 10
                  go movetime 5000
                  go wtime 300000 btime 300000 winc 2000 binc 2000
                  go infinite

  stop          Stop the current search
                Example: stop

  quit          Exit the engine
                Example: quit

  debug [on|off]  Enable/disable debug mode
                  Example: debug on

Custom Commands:
  help          Show this help message
                Example: help

  board         Display the current board position and FEN
                Example: board
`
	fmt.Println(help)
}

func (eng *Engine) UciBoard() {
	fmt.Println()
	eng.Board.Print()
	fmt.Println()
	fmt.Println("FEN:", eng.Board.SaveBoard())
	fmt.Println()
}

func (eng *Engine) UciStop() {
	eng.Abort = true
	eng.WaitGroup.Wait()
}

// UciPosition handles: position [fen <fenstring> | startpos] [moves <move1> ... <movei>]
func (eng *Engine) UciPosition(tokens []string) {
	if len(tokens) == 0 {
		return
	}

	movesIdx := -1

	if tokens[0] == "startpos" {
		eng.Board.LoadBoard(INITIAL_FEN)
		// Look for "moves" after startpos
		for i := 1; i < len(tokens); i++ {
			if tokens[i] == "moves" {
				movesIdx = i + 1
				break
			}
		}
	} else if tokens[0] == "fen" {
		// Collect FEN parts until we hit "moves" or end of tokens
		fenParts := []string{}
		i := 1
		for ; i < len(tokens); i++ {
			if tokens[i] == "moves" {
				movesIdx = i + 1
				break
			}
			fenParts = append(fenParts, tokens[i])
		}
		if len(fenParts) > 0 {
			fen := strings.Join(fenParts, " ")
			eng.Board.LoadBoard(fen)
		}
	}

	// Initialize hash and history for the initial position
	eng.Board.InitHash()
	eng.Board.history = []uint64{}
	eng.Board.history = append(eng.Board.history, eng.Board.GetHash())

	// Apply moves if present
	if movesIdx > 0 && movesIdx < len(tokens) {
		for i := movesIdx; i < len(tokens); i++ {
			moveStr := tokens[i]
			if newBoard, err := eng.Board.ApplyMoveString(moveStr); err == nil {
				eng.Board = *newBoard
			} else {
				if eng.Debug {
					fmt.Printf("info string illegal move: %s\n", moveStr)
				}
				break
			}
		}
	}
}

func UciParseGoParams(tokens []string) (params UciGoParams) {
	params.depth = MAX_DEPTH

	if len(tokens) == 0 {
		params.infinite = true
		return
	}

	for i := 0; i < len(tokens); i++ {
		switch tokens[i] {
		case "wtime":
			if i+1 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%d", &params.wtime)
				i++
			}
		case "btime":
			if i+1 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%d", &params.btime)
				i++
			}
		case "winc":
			if i+1 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%d", &params.winc)
				i++
			}
		case "binc":
			if i+1 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%d", &params.binc)
				i++
			}
		case "movestogo":
			if i+1 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%d", &params.movestogo)
				i++
			}
		case "depth":
			if i+1 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%d", &params.depth)
				i++
			}
		case "nodes":
			if i+1 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%d", &params.nodes)
				i++
			}
		case "mate":
			if i+1 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%d", &params.mate)
				i++
			}
		case "movetime":
			if i+1 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%d", &params.movetime)
				i++
			}
		case "infinite":
			params.infinite = true
		case "ponder":
			params.ponder = true
		case "searchmoves":
			// Collect all following moves until another keyword
			i++
			for ; i < len(tokens); i++ {
				// Stop if we hit a known keyword
				if isGoKeyword(tokens[i]) {
					i--
					break
				}
				params.searchmoves = append(params.searchmoves, tokens[i])
			}
		}
	}

	return
}

func isGoKeyword(s string) bool {
	keywords := []string{"searchmoves", "ponder", "wtime", "btime", "winc", "binc",
		"movestogo", "depth", "nodes", "mate", "movetime", "infinite"}
	for _, k := range keywords {
		if s == k {
			return true
		}
	}
	return false
}

func (eng *Engine) UciGo(params UciGoParams) {
	eng.Abort = true
	eng.WaitGroup.Wait()
	eng.Abort = false

	eng.WaitGroup.Add(1)
	go func() {
		defer eng.WaitGroup.Done()

		// Initialize hash if needed
		if eng.Board.hash == 0 {
			eng.Board.InitHash()
		}

		// Run the search
		_, bestMove := eng.Board.Deepening(eng, params.depth)

		if eng.Abort {
			// Search was stopped, still need to output bestmove
		}

		moveStr := MoveForUCI(bestMove)
		fmt.Println("bestmove", moveStr)
		log.Println("bestmove", moveStr)
	}()

	// Set up time control
	if params.infinite || (params.wtime == 0 && params.btime == 0 && params.movetime == 0) {
		// Infinite mode or depth-only search (no time limits)
		eng.StartInfiniteTimeControl()
	} else if params.movetime > 0 {
		eng.StartPerMoveTimeControl(params.movetime)
	} else {
		eng.StartPerGameTimeControl(eng.Board.turn, params.wtime, params.btime, params.winc, params.binc, params.movestogo)
	}
}

// OutputUciInfo outputs UCI info with Move-based PV
func OutputUciInfo(depth int, score Score, nodes int64, timeMs int, pv []Move) {
	nps := int64(0)
	if timeMs > 0 {
		nps = nodes * 1000 / int64(timeMs)
	}

	scoreStr := ""
	if score >= MATE_SCORE {
		// Positive mate: we are winning
		mateIn := (len(pv) + 1) / 2
		if mateIn < 1 {
			mateIn = 1
		}
		scoreStr = "mate " + itoa(mateIn)
	} else if score <= -MATE_SCORE {
		// Negative mate: we are losing
		mateIn := -((len(pv) + 1) / 2)
		if mateIn > -1 {
			mateIn = -1
		}
		scoreStr = "mate " + itoa(mateIn)
	} else {
		scoreStr = "cp " + itoa(int(score))
	}

	pvStr := ""
	for _, m := range pv {
		pvStr += " " + MoveForUCI(m)
	}

	fmt.Printf("info depth %d score %s nodes %d nps %d time %d pv%s\n", depth, scoreStr, nodes, nps, timeMs, pvStr)
}

// MoveForUCI converts a Move to UCI notation
func MoveForUCI(m Move) string {
	s := strings.ToLower(SquareToLabel(m.from) + SquareToLabel(m.to))
	if m.IsPromotion() {
		s += strings.ToLower(string(PieceToLabel(m.promoted)))
	}
	return s
}

// itoa converts int to string (simple implementation)
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}
