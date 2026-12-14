package store

import "github.com/egoist/mygo/ui"

// DiagnosticsState holds the settings page's troubleshooting panel.
type DiagnosticsState struct {
	// DiagTool is the tool name for `which`, the command, busy state and its
	// output.
	DiagTool    *ui.Signal[string]
	DiagBusy    *ui.Signal[bool]
	DiagCommand *ui.Signal[string]
	DiagOutput  *ui.Signal[string]
}

func newDiagnosticsState() DiagnosticsState {
	return DiagnosticsState{
		DiagTool:    ui.NewSignal(""),
		DiagBusy:    ui.NewSignal(false),
		DiagCommand: ui.NewSignal(""),
		DiagOutput:  ui.NewSignal(""),
	}
}
