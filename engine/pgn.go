package engine

import "strings"

// MoveForPGN converts a Move to PGN notation (SAN - Standard Algebraic Notation)
// Requires board context for ambiguity resolution and check/checkmate detection
func MoveForPGN(board *Board, m Move) string {
	// Handle castling
	if m.IsCastle() {
		// Determine kingside (O-O) or queenside (O-O-O)
		if board.turn == WHITE {
			if m.to == G1 {
				return "O-O"
			} else {
				return "O-O-O"
			}
		} else {
			if m.to == G8 {
				return "O-O"
			} else {
				return "O-O-O"
			}
		}
	}

	piece := board.Piece(m.from)
	pieceType := piece.Abs()
	toSquare := SquareToLabel(m.to)
	toSquareLower := strings.ToLower(toSquare)

	var result string

	// Handle pawn moves
	if pieceType == WHITE_PAWN {
		if m.IsCapture() || m.IsEnpassant() {
			// Pawn capture: include source file (e.g., exd5)
			fromFile := string('a' + m.from.File())
			result = fromFile + "x" + toSquareLower
		} else {
			// Pawn move: just destination (e.g., e4)
			result = toSquareLower
		}
	} else {
		// Piece moves: K, Q, R, B, N
		pieceLabel := string(PieceToLabel(piece))
		pieceLabel = strings.ToUpper(pieceLabel)

		// Check for ambiguity: multiple pieces of same type can move to same square
		ambiguity := resolveAmbiguity(board, m, pieceType)
		result = pieceLabel + ambiguity

		if m.IsCapture() {
			result += "x"
		}
		result += toSquareLower
	}

	// Handle promotion
	if m.IsPromotion() {
		promotedLabel := strings.ToUpper(string(PieceToLabel(m.promoted)))
		result += "=" + promotedLabel
	}

	// Check for check or checkmate after the move
	// Make the move temporarily to check
	undo := board.MakeMove(m)
	isCheck := board.IsChecked(-board.turn)
	isCheckmate := false
	if isCheck {
		// Check if it's checkmate (no legal moves)
		legalMoves := board.GenerateLegalMoves()
		isCheckmate = len(legalMoves) == 0
	}
	board.UnmakeMove(m, undo)

	if isCheckmate {
		result += "#"
	} else if isCheck {
		result += "+"
	}

	return result
}

// resolveAmbiguity returns the disambiguation string (file, rank, or full square)
// needed when multiple pieces of the same type can move to the same square
func resolveAmbiguity(board *Board, move Move, pieceType Piece) string {
	from := move.from
	to := move.to

	// Find all pieces of the same type that can legally move to the destination
	// by checking all legal moves
	var ambiguousPieces []Square
	legalMoves := board.GenerateLegalMoves()

	for _, legalMove := range legalMoves {
		// Skip the move we're converting
		if legalMove.from == from && legalMove.to == to {
			continue
		}

		// Check if it's the same piece type moving to the same square
		if legalMove.to == to && board.Piece(legalMove.from).Abs() == pieceType {
			ambiguousPieces = append(ambiguousPieces, legalMove.from)
		}
	}

	// If no ambiguity, return empty string
	if len(ambiguousPieces) == 0 {
		return ""
	}

	// Try file disambiguation first
	// File is sufficient if all ambiguous pieces are on different files
	fromFile := from.File()
	fileSufficient := true
	for _, sq := range ambiguousPieces {
		if sq.File() == fromFile {
			fileSufficient = false
			break
		}
	}
	if fileSufficient {
		// File disambiguation is sufficient
		return string('a' + fromFile)
	}

	// Try rank disambiguation
	// Rank is sufficient if all ambiguous pieces are on different ranks
	fromRank := from.Rank()
	rankSufficient := true
	for _, sq := range ambiguousPieces {
		if sq.Rank() == fromRank {
			rankSufficient = false
			break
		}
	}
	if rankSufficient {
		// Rank disambiguation is sufficient
		return string('1' + fromRank)
	}

	// Need full square disambiguation (both file and rank)
	return strings.ToLower(SquareToLabel(from))
}
