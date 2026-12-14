package store

import "github.com/egoist/mygo/ui"

// ActivityState holds the history UI: the detail dialog and the clear-history
// confirmation. The stored entries live in App's guarded history slice.
type ActivityState struct {
	HistoryDetail *ui.Signal[*HistoryEntry]
	// ClearHistoryPending asks the settings page's dialog to confirm before
	// the operation record is emptied.
	ClearHistoryPending *ui.Signal[bool]
}

func newActivityState() ActivityState {
	return ActivityState{
		HistoryDetail:       ui.NewSignal[*HistoryEntry](nil),
		ClearHistoryPending: ui.NewSignal(false),
	}
}
