package engine

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

// TimeControlType represents the type of time control
type TimeControlType int

const (
	StartPerMoveTimeControl TimeControlType = iota
	StartPerGameTimeControl
)

// SelfGame manages a self-play game between two engine instances
type SelfGame struct {
	whiteEngine *Engine
	blackEngine *Engine

	startPosition string

	timeControlType TimeControlType

	// Time control variables
	wtime     int // White time remaining in milliseconds
	btime     int // Black time remaining in milliseconds
	winc      int // White increment per move in milliseconds
	binc      int // Black increment per move in milliseconds
	movestogo int // Moves remaining until time control

	// Per-move time control
	movetime int // Time per move in milliseconds (for StartPerMoveTimeControl)

	// Game state
	currentPosition *Board
	moveHistory     []string

	mu sync.Mutex
}

// NewSelfGame creates a new self-play game
func NewSelfGame(startPosition string, timeControlType TimeControlType, moves string) *SelfGame {
	sg := &SelfGame{
		startPosition:   startPosition,
		timeControlType: timeControlType,
		whiteEngine:     NewEngine(),
		blackEngine:     NewEngine(),
		moveHistory:     make([]string, 0),
	}

	sg.whiteEngine.Name = "trippy-white"
	sg.blackEngine.Name = "trippy-black"

	// Initialize position
	sg.currentPosition = &Board{}
	sg.currentPosition.LoadBoard(startPosition)

	// Initialize hash and history
	sg.currentPosition.InitHash()
	sg.currentPosition.history = []uint64{}
	sg.currentPosition.history = append(sg.currentPosition.history, sg.currentPosition.GetHash())

	// Apply initial moves if provided
	if moves != "" {
		moveStrings := strings.Fields(strings.TrimSpace(moves))
		for _, moveStr := range moveStrings {
			if newBoard, err := sg.currentPosition.ApplyMoveString(moveStr); err == nil {
				sg.currentPosition = newBoard
				sg.moveHistory = append(sg.moveHistory, moveStr)
			} else {
				// If a move fails, stop applying moves
				break
			}
		}
	}

	return sg
}

// SetTimeControl sets the time control parameters
func (sg *SelfGame) SetTimeControl(wtime, btime, winc, binc, movestogo int) {
	sg.wtime = wtime
	sg.btime = btime
	sg.winc = winc
	sg.binc = binc
	sg.movestogo = movestogo
}

// SetMoveTime sets the time per move (for StartPerMoveTimeControl)
func (sg *SelfGame) SetMoveTime(movetime int) {
	sg.movetime = movetime
}

// getBestMoveDirectly calls the search directly and returns the best move
func (sg *SelfGame) getBestMoveDirectly(engine *Engine, params UciGoParams) (string, error) {
	engine.Abort = true
	engine.WaitGroup.Wait()
	engine.Abort = false

	// Initialize hash if needed
	if engine.Board.hash == 0 {
		engine.Board.InitHash()
	}

	// Set up time control
	if params.infinite || (params.wtime == 0 && params.btime == 0 && params.movetime == 0) {
		engine.StartInfiniteTimeControl()
	} else if params.movetime > 0 {
		engine.StartPerMoveTimeControl(params.movetime)
	} else {
		engine.StartPerGameTimeControl(engine.Board.turn, params.wtime, params.btime, params.winc, params.binc, params.movestogo)
	}

	// Run search in goroutine but capture result
	resultChan := make(chan Move, 1)
	engine.WaitGroup.Add(1)
	go func() {
		defer engine.WaitGroup.Done()
		_, bestMove := engine.Board.Deepening(engine, params.depth)
		resultChan <- bestMove
	}()

	// Wait for result
	bestMove := <-resultChan
	engine.WaitGroup.Wait()

	return MoveForUCI(bestMove), nil
}

// sendPosition sends a position command to the appropriate engine
func (sg *SelfGame) sendPosition(engine *Engine, fen string, moves []string) {
	// Build position command
	var cmd strings.Builder
	cmd.WriteString("position fen ")
	cmd.WriteString(fen)

	if len(moves) > 0 {
		cmd.WriteString(" moves")
		for _, move := range moves {
			cmd.WriteString(" ")
			cmd.WriteString(move)
		}
	}

	cmdStr := cmd.String()
	fmt.Printf("-> %s: %s\n", engine.Name, cmdStr)

	tokens := strings.Fields(cmdStr)
	if len(tokens) > 1 {
		engine.UciPosition(tokens[1:])
	}
}

// playMove plays a single move in the game
func (sg *SelfGame) playMove() (string, error) {
	sg.mu.Lock()
	defer sg.mu.Unlock()

	isWhite := sg.currentPosition.turn == WHITE
	engine := sg.whiteEngine
	if !isWhite {
		engine = sg.blackEngine
	}

	// Send position command - use start position FEN and apply all moves
	sg.sendPosition(engine, sg.startPosition, sg.moveHistory)

	// Send isready and wait
	fmt.Printf("-> %s: isready\n", engine.Name)
	engine.UciIsReady()
	// For now, assume ready immediately (UciIsReady is synchronous)
	time.Sleep(10 * time.Millisecond) // Small delay to ensure processing

	// Prepare go command
	var goParams UciGoParams
	goParams.depth = MAX_DEPTH

	var goCmd strings.Builder
	goCmd.WriteString("go")
	if sg.timeControlType == StartPerMoveTimeControl {
		goParams.movetime = sg.movetime
		goCmd.WriteString(fmt.Sprintf(" movetime %d", sg.movetime))
	} else {
		// StartPerGameTimeControl
		if isWhite {
			goParams.wtime = sg.wtime
			goParams.btime = sg.btime
			goParams.winc = sg.winc
			goParams.binc = sg.binc
			goParams.movestogo = sg.movestogo
		} else {
			goParams.wtime = sg.wtime
			goParams.btime = sg.btime
			goParams.winc = sg.winc
			goParams.binc = sg.binc
			goParams.movestogo = sg.movestogo
		}
		goCmd.WriteString(fmt.Sprintf(" wtime %d btime %d winc %d binc %d movestogo %d", sg.wtime, sg.btime, sg.winc, sg.binc, sg.movestogo))
	}
	if goParams.depth > 0 {
		goCmd.WriteString(fmt.Sprintf(" depth %d", goParams.depth))
	}
	fmt.Printf("-> %s: %s\n", engine.Name, goCmd.String())

	// Get best move
	startTime := time.Now()
	bestMove, err := sg.getBestMoveDirectly(engine, goParams)
	if err != nil {
		return "", err
	}
	elapsed := time.Since(startTime)
	elapsedMs := int(elapsed.Milliseconds())

	// Update time remaining
	if sg.timeControlType == StartPerGameTimeControl {
		if isWhite {
			sg.wtime -= elapsedMs
			sg.wtime += sg.winc // Add increment
			if sg.wtime < 0 {
				sg.wtime = 0
			}
		} else {
			sg.btime -= elapsedMs
			sg.btime += sg.binc // Add increment
			if sg.btime < 0 {
				sg.btime = 0
			}
		}
		sg.movestogo--
		if sg.movestogo <= 0 {
			sg.movestogo = 40 // Reset for next time control
		}
	}

	// Apply move to position
	newBoard, err := sg.currentPosition.ApplyMoveString(bestMove)
	if err != nil {
		return "", fmt.Errorf("failed to apply move %s: %v", bestMove, err)
	}

	sg.currentPosition = newBoard
	sg.moveHistory = append(sg.moveHistory, bestMove)

	// Update both engines' boards to the new position
	sg.whiteEngine.Board = *sg.currentPosition
	sg.blackEngine.Board = *sg.currentPosition

	return bestMove, nil
}

func (sg *SelfGame) printMoveList() {
	if len(sg.moveHistory) == 0 {
		fmt.Println("  (no moves yet)")
		return
	}

	var moveList strings.Builder
	moveNum := 1

	for i := 0; i < len(sg.moveHistory); i += 2 {
		moveList.WriteString(fmt.Sprintf("%d. ", moveNum))

		// White's move
		if i < len(sg.moveHistory) {
			moveList.WriteString(sg.moveHistory[i])
		}

		// Black's move (if exists)
		if i+1 < len(sg.moveHistory) {
			moveList.WriteString(" ")
			moveList.WriteString(sg.moveHistory[i+1])
		}

		moveList.WriteString("  ")
		moveNum++

		// Print in lines of 5 moves each for readability
		if moveNum > 1 && (moveNum-1)%5 == 0 {
			fmt.Println("  " + moveList.String())
			moveList.Reset()
		}
	}

	// Print remaining moves
	if moveList.Len() > 0 {
		fmt.Println("  " + moveList.String())
	}
}

func (sg *SelfGame) printMoveListPGN() {
	if len(sg.moveHistory) == 0 {
		fmt.Println("  (no moves yet)")
		return
	}

	// Reconstruct board from start position
	board := &Board{}
	board.LoadBoard(sg.startPosition)

	// Check if first move is for black
	firstMoveIsBlack := board.turn == BLACK

	var moveList strings.Builder
	moveNum := 1
	i := 0

	// Handle first move if it's for black
	if firstMoveIsBlack && len(sg.moveHistory) > 0 {
		move, err := board.ParseMove(sg.moveHistory[i])
		if err != nil {
			fmt.Printf("  Error parsing move %s: %v\n", sg.moveHistory[i], err)
			return
		}
		pgnMove := MoveForPGN(board, move)
		moveList.WriteString(fmt.Sprintf("%d... %s", moveNum, pgnMove))
		board.MakeMove(move)
		i++
	}

	// Process remaining moves in pairs (white, black)
	for i < len(sg.moveHistory) {
		if moveList.Len() > 0 {
			moveList.WriteString("  ")
		}

		moveList.WriteString(fmt.Sprintf("%d. ", moveNum))

		// White's move
		if i < len(sg.moveHistory) {
			move, err := board.ParseMove(sg.moveHistory[i])
			if err != nil {
				fmt.Printf("  Error parsing move %s: %v\n", sg.moveHistory[i], err)
				return
			}
			pgnMove := MoveForPGN(board, move)
			moveList.WriteString(pgnMove)
			board.MakeMove(move)
			i++
		}

		// Black's move (if exists)
		if i < len(sg.moveHistory) {
			move, err := board.ParseMove(sg.moveHistory[i])
			if err != nil {
				fmt.Printf("  Error parsing move %s: %v\n", sg.moveHistory[i], err)
				return
			}
			pgnMove := MoveForPGN(board, move)
			moveList.WriteString(" " + pgnMove)
			board.MakeMove(move)
			i++
		}

		moveNum++

		// Print in lines of 5 moves each for readability
		if moveNum > 1 && (moveNum-1)%5 == 0 {
			fmt.Println("  " + moveList.String())
			moveList.Reset()
		}
	}

	// Print remaining moves
	if moveList.Len() > 0 {
		fmt.Println("  " + moveList.String())
	}
}

// Run starts the self-play game
func (sg *SelfGame) Run() error {
	// Initialize both engines with current position (after initial moves if any)
	sg.whiteEngine.Board = *sg.currentPosition
	sg.blackEngine.Board = *sg.currentPosition

	fmt.Printf("Starting self-play game from position: %s\n", sg.startPosition)
	if len(sg.moveHistory) > 0 {
		fmt.Printf("Initial moves applied: %s\n", strings.Join(sg.moveHistory, " "))
	}
	sg.currentPosition.Print()
	fmt.Printf("Time control: %v\n", sg.timeControlType)
	if sg.timeControlType == StartPerMoveTimeControl {
		fmt.Printf("Time per move: %d ms\n", sg.movetime)
	} else {
		fmt.Printf("White time: %d ms, Black time: %d ms\n", sg.wtime, sg.btime)
		fmt.Printf("White increment: %d ms, Black increment: %d ms\n", sg.winc, sg.binc)
		fmt.Printf("Moves to go: %d\n", sg.movestogo)
	}
	fmt.Println()

	moveNumber := 1

	for {
		// Check for game end conditions
		legalMoves := sg.currentPosition.GenerateLegalMoves()
		if len(legalMoves) == 0 {
			// Checkmate or stalemate
			if sg.currentPosition.IsChecked(sg.currentPosition.turn) {
				if sg.currentPosition.turn == WHITE {
					fmt.Println("Black wins by checkmate!")
				} else {
					fmt.Println("White wins by checkmate!")
				}
			} else {
				fmt.Println("Game drawn by stalemate")
			}
			break
		}

		// Check for draw conditions (repetition, 50-move rule, insufficient material)
		if sg.currentPosition.IsDrawByRules() {
			if sg.currentPosition.IsDrawByRepetition(sg.currentPosition.GetHash()) {
				fmt.Println("Game drawn by repetition")
			} else if sg.currentPosition.plyClock >= 100 {
				fmt.Println("Game drawn by 50-move rule")
			} else {
				fmt.Println("Game drawn by insufficient material")
			}
			break
		}

		// Play a move
		isWhite := sg.currentPosition.turn == WHITE
		sideName := "White"
		if !isWhite {
			sideName = "Black"
		}

		fmt.Printf("%d. %s to move...\n", moveNumber, sideName)

		bestMove, err := sg.playMove()
		if err != nil {
			return fmt.Errorf("error playing move: %v", err)
		}

		fmt.Printf("%d. %s plays %s\n", moveNumber, sideName, bestMove)
		if sg.timeControlType == StartPerGameTimeControl {
			if isWhite {
				fmt.Printf("   White time remaining: %d ms\n", sg.wtime)
			} else {
				fmt.Printf("   Black time remaining: %d ms\n", sg.btime)
			}
		}

		// Print board
		log.Println("\nBoard after move:")
		sg.currentPosition.Print()
		fmt.Printf("FEN: %s\n", sg.currentPosition.SaveBoard())
		log.Println()

		// Print move list in human-readable format
		log.Println("Move list:")
		sg.printMoveList()
		log.Println()

		fmt.Println()

		// Check if time ran out
		if sg.timeControlType == StartPerGameTimeControl {
			if (isWhite && sg.wtime <= 0) || (!isWhite && sg.btime <= 0) {
				if isWhite {
					fmt.Println("White loses on time!")
				} else {
					fmt.Println("Black loses on time!")
				}
				break
			}
		}

		if !isWhite {
			moveNumber++
		}

		// Safety limit
		if len(sg.moveHistory) > 500 {
			fmt.Println("Game limit reached (500 moves)")
			break
		}
	}

	fmt.Printf("\nGame finished. Total moves: %d\n", len(sg.moveHistory))
	fmt.Printf("Final position: %s\n", sg.currentPosition.SaveBoard())

	// Print complete move list
	fmt.Println("\nComplete move list:")
	sg.printMoveListPGN()
	fmt.Println()

	return nil
}
