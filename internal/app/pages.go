package app

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	boardSection  = "Board"
	gamesSection  = "Games"
	eloSection    = "ELO Settings"
	eventsSection = "Events"
	helpSection   = "Help"
)

func (a *App) getPagesInfo() (tview.Primitive, tview.Primitive) {
	pages := tview.NewPages()

	// Add all pages
	_, boardContent := a.boardPage()
	pages.AddPage(boardSection, boardContent, true, true)

	_, gamesContent := a.gamesPage()
	pages.AddPage(gamesSection, gamesContent, true, false)

	_, eloContent := a.eloPage()
	pages.AddPage(eloSection, eloContent, true, false)

	_, eventsContent := a.eventsPage()
	pages.AddPage(eventsSection, eventsContent, true, false)

	_, helpContent := a.helpPage()
	pages.AddPage(helpSection, helpContent, true, false)

	// Info bar
	info := tview.NewTextView().
		SetDynamicColors(true).
		SetText("Ctrl+N: New Game | Ctrl+G: Games | Ctrl+E: ELO Settings | Ctrl+V: Events | Ctrl+H: Help | Ctrl+C: Quit")

	return pages, info
}

func (a *App) goToSection(section string, info tview.Primitive) {
	pages := a.TLayout.GetItem(0).(*tview.Pages)
	if pages == nil {
		return
	}
	pages.SwitchToPage(section)
	pages.SendToFront(section)
}

func getList() *tview.List {
	list := tview.NewList()
	list.ShowSecondaryText(false)
	list.SetMainTextColor(tcell.ColorWhite)
	list.SetSelectedTextColor(tcell.ColorBlack)
	list.SetSelectedBackgroundColor(tcell.ColorYellow)
	list.SetBorder(true)
	list.SetTitle("TermiChess")
	return list
}
