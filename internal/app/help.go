package app

import (
	"github.com/rivo/tview"
)

func (a *App) generateHelpList(listHelp *tview.List) {
	listHelp.Clear()

	listHelp.AddItem("=== TERMICHESS HELP ===", "", 0, nil)
	listHelp.AddItem("", "", 0, nil) // Empty line

	listHelp.AddItem("♟️  GAME OVERVIEW", "", 0, nil)
	listHelp.AddItem("TermiChess is a terminal-based chess application.", "", 0, nil)
	listHelp.AddItem("Play chess against Stockfish engine with adjustable difficulty.", "", 0, nil)
	listHelp.AddItem("", "", 0, nil) // Empty line

	listHelp.AddItem("🎯 GETTING STARTED", "", 0, nil)
	listHelp.AddItem("1. Start a new game with Ctrl+N", "", 0, nil)
	listHelp.AddItem("2. Configure ELO level with Ctrl+E", "", 0, nil)
	listHelp.AddItem("3. Enter moves in algebraic notation", "", 0, nil)
	listHelp.AddItem("4. Stockfish will respond automatically", "", 0, nil)
	listHelp.AddItem("", "", 0, nil) // Empty line

	listHelp.AddItem("⌨️  MOVE NOTATION", "", 0, nil)
	listHelp.AddItem("Standard moves: e2e4 (from e2 to e4)", "", 0, nil)
	listHelp.AddItem("Knight moves: Ng1f3 or Nf3", "", 0, nil)
	listHelp.AddItem("Castling: O-O (kingside) or O-O-O (queenside)", "", 0, nil)
	listHelp.AddItem("Promotion: e7e8Q (pawn promotes to queen)", "", 0, nil)
	listHelp.AddItem("", "", 0, nil) // Empty line

	listHelp.AddItem("📊 ELO LEVELS", "", 0, nil)
	listHelp.AddItem("Beginner: 800-1200", "", 0, nil)
	listHelp.AddItem("Intermediate: 1200-1800", "", 0, nil)
	listHelp.AddItem("Advanced: 1800-2400", "", 0, nil)
	listHelp.AddItem("Expert: 2400+", "", 0, nil)
	listHelp.AddItem("", "", 0, nil) // Empty line

	listHelp.AddItem("⌨️  KEYBOARD CONTROLS", "", 0, nil)
	listHelp.AddItem("Ctrl+N: New Game - Start a new chess game", "", 0, nil)
	listHelp.AddItem("Ctrl+E: ELO Settings - Change Stockfish difficulty", "", 0, nil)
	listHelp.AddItem("Ctrl+V: Events - View game history", "", 0, nil)
	listHelp.AddItem("Ctrl+H: Help - Show this help page", "", 0, nil)
	listHelp.AddItem("Ctrl+C: Quit - Exit the application", "", 0, nil)
	listHelp.AddItem("", "", 0, nil) // Empty line

	listHelp.AddItem("🎮 NAVIGATION", "", 0, nil)
	listHelp.AddItem("• Use arrow keys to navigate lists", "", 0, nil)
	listHelp.AddItem("• Press Enter to select items", "", 0, nil)
	listHelp.AddItem("• Type moves in the input field at the bottom", "", 0, nil)
	listHelp.AddItem("• Press Enter after typing a move", "", 0, nil)
	listHelp.AddItem("", "", 0, nil) // Empty line

	listHelp.AddItem("💾 SAVE SYSTEM", "", 0, nil)
	listHelp.AddItem("Your ELO settings are automatically saved.", "", 0, nil)
	listHelp.AddItem("Data is stored in your config directory.", "", 0, nil)
	listHelp.AddItem("", "", 0, nil) // Empty line

	listHelp.AddItem("🤖 STOCKFISH ENGINE", "", 0, nil)
	listHelp.AddItem("TermiChess requires Stockfish to be installed.", "", 0, nil)
	listHelp.AddItem("Install with: brew install stockfish (macOS)", "", 0, nil)
	listHelp.AddItem("Or: sudo apt-get install stockfish (Linux)", "", 0, nil)
	listHelp.AddItem("", "", 0, nil) // Empty line

	listHelp.AddItem("🐛 TROUBLESHOOTING", "", 0, nil)
	listHelp.AddItem("• If moves are rejected, check the notation", "", 0, nil)
	listHelp.AddItem("• Make sure Stockfish is installed", "", 0, nil)
	listHelp.AddItem("• Check the Events page for error messages", "", 0, nil)
}

func (a *App) helpPage() (title string, content tview.Primitive) {
	listHelp := a.viewsList["help"]
	if listHelp == nil {
		listHelp = getList()
		a.viewsList["help"] = listHelp
	}

	a.generateHelpList(listHelp)

	title = helpSection
	return title, tview.NewFlex().
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexRow).
			AddItem(listHelp, 0, 1, true), 0, 1, true)
}

