package store

import "github.com/egoist/mygo/ui"

// UpdatesState holds the two independent update checks: mise's own releases
// and the app's signed updates through mygo.Updater.
type UpdatesState struct {
	// MiseLatest / MiseUpdateAvailable describe the GitHub release check.
	MiseLatest          *ui.Signal[string]
	MiseUpdateAvailable *ui.Signal[bool]
	MiseUpdateBusy      *ui.Signal[bool]
	MiseUpdateChecked   *ui.Signal[bool]
	// AppUpdate* follow mygo.Updater for builds that configured updates.
	AppUpdateAvailable *ui.Signal[bool]
	AppUpdateVersion   *ui.Signal[string]
	AppUpdateNotes     *ui.Signal[string]
	AppUpdateBusy      *ui.Signal[bool]
	AppUpdateChecked   *ui.Signal[bool]
	AppUpdateError     *ui.Signal[string]
}

func newUpdatesState() UpdatesState {
	return UpdatesState{
		MiseLatest:          ui.NewSignal(""),
		MiseUpdateAvailable: ui.NewSignal(false),
		MiseUpdateBusy:      ui.NewSignal(false),
		MiseUpdateChecked:   ui.NewSignal(false),
		AppUpdateAvailable:  ui.NewSignal(false),
		AppUpdateVersion:    ui.NewSignal(""),
		AppUpdateNotes:      ui.NewSignal(""),
		AppUpdateBusy:       ui.NewSignal(false),
		AppUpdateChecked:    ui.NewSignal(false),
		AppUpdateError:      ui.NewSignal(""),
	}
}
