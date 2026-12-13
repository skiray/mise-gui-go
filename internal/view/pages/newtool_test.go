package pages

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/store"
)

type newToolRunner struct{ pageRunner }

func (newToolRunner) RemoteVersions(context.Context, string, bool) ([]mise.RemoteVersion, error) {
	return []mise.RemoteVersion{{Version: "8.6.3"}, {Version: "8.6.2"}}, nil
}

func TestNewToolDialogShowsInputs(t *testing.T) {
	app := store.New()
	app.NewToolName.Set("redis")
	tt := ui.NewTester(func() { NewToolDialog(app) }, 900, 800)
	app.NewToolOpen.Set(true)
	tt.Frame()
	for _, want := range []string{"安装新工具", "Tool", "Version", "查询远端版本", "安装", "安装后会写入全局默认版本"} {
		if !tt.HasText(want) {
			t.Errorf("new tool dialog missing %q; texts: %v", want, tt.Texts())
		}
	}
}

func TestNewToolDialogSelectsVersionAndCollapses(t *testing.T) {
	app := store.New()
	app.SetRunner(newToolRunner{})
	app.NewToolName.Set("redis")
	tt := ui.NewTester(func() { NewToolDialog(app) }, 900, 800)
	app.NewToolOpen.Set(true)
	tt.Frame()

	if err := tt.Click("查询远端版本"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(app.NewToolVersions()) == 0 {
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	if len(app.NewToolVersions()) == 0 {
		t.Fatal("remote versions did not arrive")
	}
	if !app.NewToolShowVersions.Peek() {
		t.Fatal("version list did not open")
	}
	if err := tt.Click("8.6.3"); err != nil {
		t.Fatalf("click version: %v", err)
	}
	if got := app.NewToolVersion.Peek(); got != "8.6.3" {
		t.Errorf("selected version = %q", got)
	}
	if app.NewToolShowVersions.Peek() {
		t.Fatal("version list did not collapse after selection")
	}
}
