package app

import (
	"fmt"

	"github.com/rivo/tview"
)

func (a *App) generateEventsList(listEvents *tview.List) {
	listEvents.Clear()

	listEvents.AddItem("=== GAME EVENTS ===", "", 0, nil)
	listEvents.AddItem("", "", 0, nil) // Empty line

	if len(a.gameEvents) == 0 {
		listEvents.AddItem("No events yet", "", 0, nil)
		return
	}

	// Show events in reverse order (newest first)
	for i := len(a.gameEvents) - 1; i >= 0; i-- {
		event := a.gameEvents[i]
		timestamp := event.Timestamp.Format("15:04:05")
		listEvents.AddItem(
			fmt.Sprintf("[%s] %s: %s", timestamp, event.Type, event.Message),
			"",
			0,
			nil,
		)
	}
}

func (a *App) eventsPage() (title string, content tview.Primitive) {
	listEvents := a.viewsList["events"]
	if listEvents == nil {
		listEvents = getList()
		a.viewsList["events"] = listEvents
	}

	a.generateEventsList(listEvents)

	title = eventsSection
	return title, tview.NewFlex().
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexRow).
			AddItem(listEvents, 0, 1, true), 0, 1, true)
}

