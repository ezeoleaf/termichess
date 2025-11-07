package app

import (
	"fmt"

	"github.com/ezeoleaf/termichess/internal/config"
	"github.com/rivo/tview"
)

var eloLevels = []int{
	800, 1000, 1200, 1400, 1500, 1600, 1800, 2000, 2200, 2400, 2600, 2800,
}

var eloLabels = map[int]string{
	800:  "Beginner",
	1000: "Beginner+",
	1200: "Intermediate-",
	1400: "Intermediate",
	1500: "Intermediate+",
	1600: "Advanced-",
	1800: "Advanced",
	2000: "Advanced+",
	2200: "Expert-",
	2400: "Expert",
	2600: "Expert+",
	2800: "Master",
}

func (a *App) generateEloList(listElo *tview.List) {
	listElo.Clear()

	listElo.AddItem("=== ELO SETTINGS ===", "", 0, nil)
	listElo.AddItem("", "", 0, nil) // Empty line

	currentElo := a.Config.Game.EloLevel
	listElo.AddItem(fmt.Sprintf("Current ELO: %d (%s)", currentElo, eloLabels[currentElo]), "", 0, nil)
	listElo.AddItem("", "", 0, nil) // Empty line

	listElo.AddItem("=== SELECT ELO LEVEL ===", "", 0, nil)
	listElo.AddItem("", "", 0, nil) // Empty line

	for _, elo := range eloLevels {
		eloValue := elo // Capture for closure
		label := eloLabels[elo]
		selected := ""
		if elo == currentElo {
			selected = " ← Current"
		}
		listElo.AddItem(
			fmt.Sprintf("%d - %s%s", elo, label, selected),
			"",
			0,
			func() {
				a.setEloLevel(eloValue)
				a.generateEloList(listElo)
			},
		)
	}

	listElo.AddItem("", "", 0, nil) // Empty line
	listElo.AddItem("=== INFO ===", "", 0, nil)
	listElo.AddItem("ELO (Elo rating) determines the strength of Stockfish.", "", 0, nil)
	listElo.AddItem("Lower ELO = Easier opponent", "", 0, nil)
	listElo.AddItem("Higher ELO = Harder opponent", "", 0, nil)
	listElo.AddItem("", "", 0, nil)
	listElo.AddItem("Note: Changes take effect in the next game.", "", 0, nil)
}

func (a *App) setEloLevel(elo int) {
	a.Config.Game.EloLevel = elo

	// Update Stockfish ELO - can be synchronous now since it's fast
	if a.stockfish != nil {
		if err := a.stockfish.SetElo(elo); err != nil {
			fmt.Println("setEloLevel: error setting ELO", err)
		}
	}

	a.addGameEvent("SETTINGS", fmt.Sprintf("ELO level set to %d (%s)", elo, eloLabels[elo]))

	// Save config asynchronously to avoid blocking
	go func() {
		if err := config.SaveConfig(a.Config); err != nil {
			fmt.Println("setEloLevel: failed to save config", err)
			a.addGameEvent("ERROR", fmt.Sprintf("Failed to save config: %v", err))
		}
	}()
}

func (a *App) eloPage() (title string, content tview.Primitive) {
	listElo := a.viewsList["elo"]
	if listElo == nil {
		listElo = getList()
		a.viewsList["elo"] = listElo
	}

	a.generateEloList(listElo)

	title = eloSection
	return title, tview.NewFlex().
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexRow).
			AddItem(listElo, 0, 1, true), 0, 1, true)
}
