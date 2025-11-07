package app

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/notnil/chess"
	"github.com/rivo/tview"
)

// Unicode chess pieces
var pieceSymbols = map[chess.Piece]string{
	chess.WhiteKing:   "♔",
	chess.WhiteQueen:  "♕",
	chess.WhiteRook:   "♖",
	chess.WhiteBishop: "♗",
	chess.WhiteKnight: "♘",
	chess.WhitePawn:   "♙",
	chess.BlackKing:   "♚",
	chess.BlackQueen:  "♛",
	chess.BlackRook:   "♜",
	chess.BlackBishop: "♝",
	chess.BlackKnight: "♞",
	chess.BlackPawn:   "♟",
}

func (a *App) generateBoardList(listBoard *tview.List, game *GameState) {
	listBoard.Clear()

	if game == nil {
		listBoard.SetTitle("Chess Board")
		listBoard.AddItem("No game in progress", "", 0, nil)
		listBoard.AddItem("Press Ctrl+N to start a new game", "", 0, nil)
		return
	}

	board := game.Game.Position().Board()

	// Build board grid
	const cell = "───"
	top := "   ┌" + strings.Repeat(cell+"┬", 7) + cell + "┐"
	mid := "   ├" + strings.Repeat(cell+"┼", 7) + cell + "┤"
	bottom := "   └" + strings.Repeat(cell+"┴", 7) + cell + "┘"

	listBoard.AddItem(top, "", 0, nil)

	for rank := 7; rank >= 0; rank-- {
		var row strings.Builder
		row.WriteString(fmt.Sprintf(" %d │", rank+1))

		for file := 0; file < 8; file++ {
			square := chess.Square(rank*8 + file)
			piece := board.Piece(square)
			symbol := " "
			if piece != chess.NoPiece {
				symbol = pieceSymbols[piece]
			} else {
				if (rank+file)%2 == 0 {
					symbol = "·"
				} else {
					symbol = " "
				}
			}
			row.WriteString(fmt.Sprintf(" %s │", symbol))
		}

		listBoard.AddItem(row.String(), "", 0, nil)

		if rank > 0 {
			listBoard.AddItem(mid, "", 0, nil)
		}
	}

	listBoard.AddItem(bottom, "", 0, nil)

	var filesRow strings.Builder
	filesRow.WriteString("    ")
	for file := 0; file < 8; file++ {
		filesRow.WriteString(fmt.Sprintf(" %c  ", 'a'+file))
	}
	listBoard.AddItem(filesRow.String(), "", 0, nil)

	listBoard.AddItem("", "", 0, nil)
	listBoard.AddItem("White pieces start at the bottom (rank 1).", "", 0, nil)

	listBoard.AddItem("", "", 0, nil)
	listBoard.AddItem("=== GAME INFO ===", "", 0, nil)

	pos := game.Game.Position()
	currentPlayer := "White"
	if pos.Turn() == chess.Black {
		currentPlayer = "Black"
	}
	listBoard.AddItem(fmt.Sprintf("Current Player: %s", currentPlayer), "", 0, nil)
	listBoard.AddItem(fmt.Sprintf("Status: %s", game.Status), "", 0, nil)
	listBoard.AddItem(fmt.Sprintf("Total Moves: %d", len(game.MoveHistory)/2+len(game.MoveHistory)%2), "", 0, nil)
	listBoard.AddItem(fmt.Sprintf("Started: %s", game.StartTime.Format("2006-01-02 15:04")), "", 0, nil)
	if !game.LastMoveTime.IsZero() {
		listBoard.AddItem(fmt.Sprintf("Last Move At: %s", game.LastMoveTime.Format("15:04:05")), "", 0, nil)
	}
	if game.LastMove != "" {
		listBoard.AddItem(fmt.Sprintf("Last Move: %s", game.LastMove), "", 0, nil)
	}

	listBoard.AddItem("", "", 0, nil)
	listBoard.AddItem("=== MOVE INPUT ===", "", 0, nil)
	listBoard.AddItem("Enter move in algebraic notation", "", 0, nil)
	listBoard.AddItem("Examples: e2e4, Nf3, O-O", "", 0, nil)

	if len(game.MoveHistory) > 0 {
		listBoard.AddItem("", "", 0, nil)
		listBoard.AddItem("=== RECENT MOVES ===", "", 0, nil)
		start := len(game.MoveHistory) - 10
		if start < 0 {
			start = 0
		}
		moveNumber := start/2 + 1
		for i := start; i < len(game.MoveHistory); i += 2 {
			if i+1 < len(game.MoveHistory) {
				listBoard.AddItem(fmt.Sprintf("%d. %s %s", moveNumber, game.MoveHistory[i], game.MoveHistory[i+1]), "", 0, nil)
			} else {
				listBoard.AddItem(fmt.Sprintf("%d. %s", moveNumber, game.MoveHistory[i]), "", 0, nil)
			}
			moveNumber++
		}
	}
}

func (a *App) boardPage() (title string, content tview.Primitive) {
	listBoard := a.viewsList["board"]
	if listBoard == nil {
		listBoard = getList()
		listBoard.SetTitle("Chess Board")
		a.viewsList["board"] = listBoard
	}

	a.gamesMu.RLock()
	game := a.currentGame
	a.gamesMu.RUnlock()

	// Don't generate board list here - do it after TUI starts
	// Just initialize with empty state
	if game == nil {
		listBoard.SetTitle("Chess Board")
		listBoard.Clear()
		listBoard.AddItem("No game in progress", "", 0, nil)
		listBoard.AddItem("Press Ctrl+N to start a new game", "", 0, nil)
	} else {
		if idx := a.gameIndex(game); idx >= 0 {
			listBoard.SetTitle(fmt.Sprintf("Game %d", idx+1))
		} else {
			listBoard.SetTitle("Chess Board")
		}
		// Game exists, generate the board
		a.generateBoardList(listBoard, game)
	}

	// Input field for moves
	inputField := tview.NewInputField().
		SetLabel("Move: ").
		SetFieldWidth(20).
		SetAcceptanceFunc(func(textToCheck string, lastChar rune) bool {
			return len(textToCheck) <= 10 // Max move length
		})

	// Set up the done function after inputField is created
	inputField.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			moveStr := inputField.GetText()
			if moveStr != "" {
				if err := a.makeMove(moveStr); err != nil {
					a.addGameEvent("ERROR", fmt.Sprintf("Move failed: %v", err))
				} else {
					a.addGameEvent("MOVE", fmt.Sprintf("You played: %s", moveStr))
					inputField.SetText("")
					a.requestRefresh()
				}
			}
		}
	})

	title = "Board"
	return title, tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(listBoard, 0, 1, false).
		AddItem(inputField, 1, 1, true)
}
