package app

import (
	"fmt"
	"time"

	"github.com/notnil/chess"
)

func (a *App) newGame() {
	game := chess.NewGame()
	gameState := &GameState{
		Game:          game,
		CurrentPlayer: chess.White,
		Status:        "Playing",
		MoveHistory:   make([]string, 0),
		StartTime:     time.Now(),
		LastMoveTime:  time.Now(),
		IsGameOver:    false,
	}

	a.gamesMu.Lock()
	a.games = append(a.games, gameState)
	a.currentGame = gameState
	a.gamesMu.Unlock()

	a.addGameEvent("GAME_START", "New game started! You are playing as White.")
	// Request a UI refresh so the game loop can redraw
	a.requestRefresh()
}

func (a *App) makeMove(moveStr string) error {
	a.gamesMu.RLock()
	game := a.currentGame
	a.gamesMu.RUnlock()

	if game == nil || game.IsGameOver {
		return fmt.Errorf("no active game")
	}

	// Check if it's player's turn
	pos := game.Game.Position()
	if pos.Turn() != chess.White {
		return fmt.Errorf("not your turn")
	}

	// Try to parse move using LongAlgebraicNotation first (e2e4)
	var move *chess.Move
	var err error

	// Try LongAlgebraicNotation (e2e4 format)
	longNotation := chess.LongAlgebraicNotation{}
	move, err = longNotation.Decode(pos, moveStr)
	if err != nil {
		// Try standard AlgebraicNotation (e4, Nf3, etc.)
		algNotation := chess.AlgebraicNotation{}
		move, err = algNotation.Decode(pos, moveStr)
		if err != nil {
			return fmt.Errorf("invalid move format: %w", err)
		}
	}

	// Validate and make the move
	if err := game.Game.Move(move); err != nil {
		return fmt.Errorf("illegal move: %w", err)
	}

	// Record move (get position before the move was made)
	// Since Move() already advanced the position, we use the move we just made
	algNotation := chess.AlgebraicNotation{}
	// Create a temporary position to encode the move properly
	tempGame := chess.NewGame()
	// Replay all moves except the last one to get the position before this move
	allMoves := game.Game.Moves()
	for i := 0; i < len(allMoves)-1; i++ {
		tempGame.Move(allMoves[i])
	}
	// Encode the last move from the position before it
	moveNotation := algNotation.Encode(tempGame.Position(), move)
	game.MoveHistory = append(game.MoveHistory, moveNotation)
	game.LastMove = moveNotation
	game.LastMoveTime = time.Now()

	// Update current player based on game state
	game.CurrentPlayer = game.Game.Position().Turn()

	// Check game status
	a.updateGameStatus(game)

	// If game is over, add event
	if game.IsGameOver {
		a.addGameEvent("GAME_END", fmt.Sprintf("Game over: %s", game.Status))
		return nil
	}

	// If it's Stockfish's turn, make the move
	if game.CurrentPlayer == chess.Black && !game.IsGameOver {
		if a.stockfish != nil && a.stockfish.running && a.stockfish.ready {
			go a.makeStockfishMove()
		} else {
			a.addGameEvent("ERROR", "Stockfish engine is not ready yet. Please wait a moment.")
		}
	}

	return nil
}

func (a *App) makeStockfishMove() {
	a.gamesMu.RLock()
	game := a.currentGame
	a.gamesMu.RUnlock()

	if game == nil || game.IsGameOver {
		return
	}

	move, err := a.stockfish.GetBestMove(game.Game, 10)
	if err != nil {
		a.addGameEvent("ERROR", fmt.Sprintf("Stockfish error: %v", err))
		return
	}

	// Make the move
	if err := game.Game.Move(move); err != nil {
		a.addGameEvent("ERROR", fmt.Sprintf("Failed to apply Stockfish move: %v", err))
		return
	}

	// Record move
	moveNotation := chess.AlgebraicNotation{}.Encode(game.Game.Position(), move)
	game.MoveHistory = append(game.MoveHistory, moveNotation)
	game.LastMove = moveNotation
	game.LastMoveTime = time.Now()

	// Update current player based on game state
	game.CurrentPlayer = game.Game.Position().Turn()

	// Update game status
	a.updateGameStatus(game)

	// Request UI refresh
	a.requestRefresh()

	// If game is over, add event
	if game.IsGameOver {
		a.addGameEvent("GAME_END", fmt.Sprintf("Game over: %s", game.Status))
	}
}

func (a *App) updateGameStatus(game *GameState) {
	if game == nil {
		return
	}
	prevStatus := game.Status
	prevOutcome := game.IsGameOver

	switch game.Game.Outcome() {
	case chess.WhiteWon:
		game.Status = "White wins!"
		game.IsGameOver = true
	case chess.BlackWon:
		game.Status = "Black wins!"
		game.IsGameOver = true
	case chess.Draw:
		game.Status = "Draw"
		game.IsGameOver = true
	default:
		// Game is still in progress
		game.Status = "Playing"
	}

	if game.Status != prevStatus || game.IsGameOver != prevOutcome {
		a.requestRefresh()
	}
}

func (a *App) addGameEvent(eventType, message string) {
	event := GameEvent{
		Type:      eventType,
		Message:   message,
		Timestamp: time.Now(),
	}
	a.gameEvents = append(a.gameEvents, event)

	// Keep only last 50 events
	if len(a.gameEvents) > 50 {
		a.gameEvents = a.gameEvents[len(a.gameEvents)-50:]
	}

	// Mark the UI as needing a refresh; the game loop will handle drawing
	a.requestRefresh()
}
