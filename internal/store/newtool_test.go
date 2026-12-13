package store

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
)

func TestNewToolLookupAndInstallSequence(t *testing.T) {
	app := New()
	fake := &fakeRunner{remote: []mise.RemoteVersion{{Version: "8.6.3"}, {Version: "7.4.9"}}}
	app.SetRunner(fake)
	tt := ui.NewTester(func() {
		ui.Button("lookup").OnClick(func() { app.LookupNewToolVersions() })
		ui.Button("stage").OnClick(func() { app.PrepareNewToolInstall("redis", "8.6.3") })
	}, 400, 300)

	app.NewToolName.Set("redis")
	if err := tt.Click("lookup"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return len(app.NewToolVersions()) == 2 })
	if !app.NewToolShowVersions.Peek() {
		t.Fatal("version list did not open")
	}
	app.SelectNewToolVersion("8.6.3")
	if got := app.NewToolVersion.Peek(); got != "8.6.3" {
		t.Errorf("selected version = %q", got)
	}
	if app.NewToolShowVersions.Peek() {
		t.Fatal("version list did not collapse after selection")
	}
	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if got := app.Command.Peek(); got != "mise install redis@8.6.3" {
		t.Errorf("command = %q", got)
	}
	if got := app.StagedAfter.Peek(); got != "mise use --global redis@8.6.3" {
		t.Errorf("after = %q", got)
	}
	if app.NewToolOpen.Peek() {
		t.Error("dialog stayed open after staging")
	}
}

func TestNewToolRequiresToolAndVersion(t *testing.T) {
	app := New()
	app.PrepareNewToolInstall("", "1")
	if app.NewToolError.Peek() == "" {
		t.Error("empty tool accepted")
	}
	app.PrepareNewToolInstall("redis", "")
	if app.NewToolError.Peek() == "" {
		t.Error("empty version accepted")
	}
}
