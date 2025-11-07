package app

import (
	"log"
	"sync"
	"time"

	"github.com/ezeoleaf/termichess/internal/config"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// App contains the tview application, the layout for the display, and the loaded config
type App struct {
	TApp         *tview.Application
	TLayout      *tview.Flex
	Config       *config.Config
	viewsList    map[string]*tview.List
	games        []*GameState
	currentGame  *GameState
	gamesMu      sync.RWMutex
	stockfish    *StockfishEngine
	gameEvents   []GameEvent
	modal        *tview.Modal
	tuiRunning   bool
	needsRefresh bool
}

// NewApp returns an instance of the application, initialized with the provided config
func NewApp(cfg *config.Config) *App {
	app := &App{
		TApp:         tview.NewApplication(),
		Config:       cfg,
		viewsList:    make(map[string]*tview.List),
		games:        make([]*GameState, 0),
		currentGame:  nil,
		gameEvents:   make([]GameEvent, 0),
		needsRefresh: true,
	}

	// Check if Stockfish is installed
	installed, path := CheckStockfishInstalled()
	if !installed {
		log.Fatalf("stockfish not found. Please install Stockfish:\n  macOS: brew install stockfish\n  Linux: sudo apt-get install stockfish")
	}

	// Use config path if set, otherwise use detected path
	if cfg.Engine.StockfishPath == "" {
		cfg.Engine.StockfishPath = path
	}

	// Initialize Stockfish engine - wait for it to be ready
	stockfish, err := NewStockfishEngine(cfg.Engine.StockfishPath, cfg.Game.EloLevel)
	if err != nil {
		log.Fatalf("failed to initialize Stockfish: %v", err)
	}
	app.stockfish = stockfish

	pages, info := app.getPagesInfo()

	layout := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(pages, 0, 1, true).
		AddItem(info, 1, 1, false)

	app.TApp.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch ek := event.Key(); ek {
		case tcell.KeyCtrlH:
			app.goToSection(helpSection, info)
		case tcell.KeyCtrlN:
			app.showNewGameModal()
		case tcell.KeyCtrlG:
			app.goToSection(gamesSection, info)
		case tcell.KeyCtrlE:
			app.goToSection(eloSection, info)
		case tcell.KeyCtrlV:
			app.goToSection(eventsSection, info)
		}
		return event
	})

	app.TLayout = layout

	go app.gameLoop()

	return app
}

func (a *App) gameLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if !a.tuiRunning {
			continue
		}

		a.gamesMu.RLock()
		gamesSnapshot := make([]*GameState, len(a.games))
		copy(gamesSnapshot, a.games)
		a.gamesMu.RUnlock()

		for _, game := range gamesSnapshot {
			a.updateGameStatus(game)
		}

		if a.needsRefresh {
			a.refreshUI()
		}
	}
}

func (a *App) Run() {
	a.tuiRunning = true

	// Ensure cleanup happens even if the TUI run returns with an error
	defer func() {
		a.tuiRunning = false
		// Save config
		if err := config.SaveConfig(a.Config); err != nil {
			log.Fatalf("failed to save config: %v", err)
		}

		// Close Stockfish engine
		if a.stockfish != nil {
			if err := a.stockfish.Close(); err != nil {
				log.Fatalf("failed to close Stockfish: %v", err)
			}
		}
	}()

	if err := a.TApp.SetRoot(a.TLayout, true).EnableMouse(true).Run(); err != nil {
		panic(err)
	}
}

func (a *App) refreshUI() {
	if !a.tuiRunning || a.TApp == nil {
		return
	}

	// Reset the refresh flag before scheduling the UI update
	a.needsRefresh = false

	a.gamesMu.RLock()
	current := a.currentGame
	a.gamesMu.RUnlock()

	a.TApp.QueueUpdateDraw(func() {
		if list := a.viewsList["board"]; list != nil {
			a.generateBoardList(list, current)
		}
		if list := a.viewsList["games"]; list != nil {
			a.generateGamesList(list)
		}
		if list := a.viewsList["events"]; list != nil {
			a.generateEventsList(list)
		}
	})
}

func (a *App) requestRefresh() {
	a.needsRefresh = true
	// If the TUI is already running, the game loop will pick this up within a second.
}

func (a *App) showNewGameModal() {
	if a.modal != nil {
		return // Modal already showing
	}

	a.modal = tview.NewModal().
		SetText("Start a new game?\n\nThis will reset the current game if one is in progress.").
		AddButtons([]string{"Cancel", "New Game"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.modal = nil

			if buttonLabel == "New Game" {
				// Create new game
				a.newGame()
			}

			// Always switch back to main layout
			a.TApp.SetRoot(a.TLayout, true)

			if buttonLabel == "New Game" {
				// Update UI after switching back
				a.goToSection(boardSection, nil)
				a.requestRefresh()
			}
		})

	a.TApp.SetRoot(a.modal, true).SetFocus(a.modal)
}

func (a *App) gameIndex(game *GameState) int {
	if game == nil {
		return -1
	}
	for i, g := range a.games {
		if g == game {
			return i
		}
	}
	return -1
}
