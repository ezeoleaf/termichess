package app

import (
	"time"

	"github.com/notnil/chess"
)

type GameState struct {
	Game           *chess.Game
	CurrentPlayer  chess.Color
	Status         string
	MoveHistory    []string
	LastMove       string
	StartTime      time.Time
	LastMoveTime   time.Time
	IsGameOver     bool
}

type GameEvent struct {
	Type      string
	Message   string
	Timestamp time.Time
}

