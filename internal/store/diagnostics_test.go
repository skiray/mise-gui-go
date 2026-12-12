package store

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
)

func TestRunDiagnosticCommands(t *testing.T) {
	app := New()
	fake := &fakeRunner{result: &mise.Result{Stdout: []string{"diag-output"}}}
	app.SetRunner(fake)
	tt := ui.NewTester(func() {
		ui.Button("current").OnClick(func() { app.RunDiagnostic("current") })
		ui.Button("which").OnClick(func() { app.RunDiagnostic("which") })
		ui.Button("env").OnClick(func() { app.RunDiagnostic("env") })
		ui.Button("settings").OnClick(func() { app.RunDiagnostic("settings") })
	}, 400, 300)

	app.DiagTool.Set("node")
	for _, button := range []string{"current", "which", "env", "settings"} {
		if err := tt.Click(button); err != nil {
			t.Fatal(err)
		}
		waitFor(t, tt, func() bool { return !app.DiagBusy.Peek() && app.DiagOutput.Peek() != "" })
	}
	if !sawCall(fake.calls, []string{"current"}) ||
		!sawCall(fake.calls, []string{"which", "node"}) ||
		!sawCall(fake.calls, []string{"env", "-J"}) ||
		!sawCall(fake.calls, []string{"settings", "ls", "--json-extended"}) {
		t.Errorf("calls = %v", fake.calls)
	}
	if !strings.Contains(app.DiagOutput.Peek(), "diag-output") {
		t.Errorf("output = %q", app.DiagOutput.Peek())
	}
}

func TestRunDiagnosticWhichRequiresTool(t *testing.T) {
	app := New()
	app.SetRunner(&fakeRunner{})
	app.RunDiagnostic("which")
	if app.DiagOutput.Peek() == "" || app.DiagBusy.Peek() {
		t.Errorf("output=%q busy=%v", app.DiagOutput.Peek(), app.DiagBusy.Peek())
	}
}
