package store

import "github.com/egoist/mygo/ui"

// ProjectState holds the projects page: the version picker under a card, the
// card search, and the scan's progress.
type ProjectState struct {
	// ProjectPanel names the project whose version picker is open, "" for none.
	ProjectPanel *ui.Signal[string]
	// ProjectSearch filters the project cards by name or path.
	ProjectSearch *ui.Signal[string]
	// PendingScanDir holds a risky scan root waiting for confirmation.
	PendingScanDir *ui.Signal[string]
	// Scanning reports that a project scan runs; ScanDone/ScanTotal show its
	// progress.
	Scanning  *ui.Signal[bool]
	ScanDone  *ui.Signal[int]
	ScanTotal *ui.Signal[int]
}

func newProjectState() ProjectState {
	return ProjectState{
		ProjectPanel:   ui.NewSignal(""),
		ProjectSearch:  ui.NewSignal(""),
		PendingScanDir: ui.NewSignal(""),
		Scanning:       ui.NewSignal(false),
		ScanDone:       ui.NewSignal(0),
		ScanTotal:      ui.NewSignal(0),
	}
}
