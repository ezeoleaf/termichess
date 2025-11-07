package app

import (
	"fmt"

	"github.com/notnil/chess"
	"github.com/rivo/tview"
)

func (a *App) gamesPage() (string, tview.Primitive) {
	listGames := a.viewsList["games"]
	if listGames == nil {
		listGames = getList()
		listGames.SetTitle("Games")
		a.viewsList["games"] = listGames
	}

	a.generateGamesList(listGames)

	title := gamesSection
	return title, tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(listGames, 0, 1, true)
}

func (a *App) generateGamesList(list *tview.List) {
	list.Clear()

	a.gamesMu.RLock()
	gamesSnapshot := make([]*GameState, len(a.games))
	copy(gamesSnapshot, a.games)
	current := a.currentGame
	a.gamesMu.RUnlock()

	if len(gamesSnapshot) == 0 {
		list.AddItem("No games available", "Press Ctrl+N to start a new game", 0, nil)
		return
	}

	// Show newest game at the top by iterating in reverse order
	for i := len(gamesSnapshot) - 1; i >= 0; i-- {
		game := gamesSnapshot[i]

		status := game.Status
		if !game.IsGameOver {
			turn := game.Game.Position().Turn()
			turnText := "White"
			if turn == chess.Black {
				turnText = "Black"
			}
			status = fmt.Sprintf("In progress (%s to move)", turnText)
		}

		started := game.StartTime.Format("2006-01-02 15:04")
		title := fmt.Sprintf("Game %d - %s", i+1, status)
		desc := fmt.Sprintf("Started: %s", started)

		if game == current {
			title = "➤ " + title
		}

		selectedGame := game
		list.AddItem(title, desc, 0, func() {
			a.gamesMu.Lock()
			a.currentGame = selectedGame
			a.gamesMu.Unlock()
			a.requestRefresh()
			a.goToSection(boardSection, nil)
		})
	}
}
