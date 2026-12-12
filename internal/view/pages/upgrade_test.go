package pages

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/store"
)

// pageRunner answers every mise call with empty data, so page tests never
// start a process.
type pageRunner struct{}

func (pageRunner) Version(context.Context) (string, error) { return "2026.12.6", nil }

func (pageRunner) LS(context.Context, mise.LSQuery) (map[string][]mise.ToolVersion, error) {
	return map[string][]mise.ToolVersion{}, nil
}

func (pageRunner) Outdated(context.Context, bool, bool) (map[string]mise.OutdatedInfo, error) {
	return map[string]mise.OutdatedInfo{}, nil
}

func (pageRunner) RemoteVersions(context.Context, string, bool) ([]mise.RemoteVersion, error) {
	return nil, nil
}

func (pageRunner) Run(context.Context, mise.RunOptions, ...string) (*mise.Result, error) {
	return &mise.Result{Stdout: []string{"ok"}}, nil
}

// TestToolsPageUpgradeAndPrune checks the detail header's two buttons stage
// the right commands.
func TestToolsPageUpgradeAndPrune(t *testing.T) {
	app := seeded()
	app.SetRunner(pageRunner{})
	tt := ui.NewTester(func() { Tools(app) }, 1100, 900)

	if !tt.HasText("升级") || !tt.HasText("清理未使用") {
		t.Fatalf("upgrade/prune buttons missing; texts: %v", tt.Texts())
	}
	if err := tt.Click("升级"); err != nil {
		t.Fatalf("click 升级: %v", err)
	}
	if got := app.Command.Peek(); got != "mise upgrade java --inactive" {
		t.Errorf("command = %q", got)
	}

	if err := tt.Click("清理未使用"); err != nil {
		t.Fatalf("click 清理未使用: %v", err)
	}
	if got := app.Command.Peek(); got != "mise prune --tools" {
		t.Errorf("command = %q", got)
	}
}

// TestDashboardUpgradeAll checks the metric's one-click upgrade.
func TestDashboardUpgradeAll(t *testing.T) {
	app := store.New()
	app.SetRunner(pageRunner{})
	app.Loaded.Set(true)
	app.OutdatedCount.Set(2)

	tt := ui.NewTester(func() { Dashboard(app) }, 1100, 900)
	if !tt.HasText("全部升级") {
		t.Fatalf("upgrade-all button missing; texts: %v", tt.Texts())
	}
	if err := tt.Click("全部升级"); err != nil {
		t.Fatalf("click 全部升级: %v", err)
	}
	if got := app.Command.Peek(); got != "mise upgrade --inactive" {
		t.Errorf("command = %q", got)
	}
}

// TestDashboardHidesUpgradeAllWhenCurrent checks the button only shows when
// something is outdated.
func TestDashboardHidesUpgradeAllWhenCurrent(t *testing.T) {
	app := store.New()
	app.SetRunner(pageRunner{})
	app.Loaded.Set(true)
	app.OutdatedCount.Set(0)

	tt := ui.NewTester(func() { Dashboard(app) }, 1100, 900)
	if tt.HasText("全部升级") {
		t.Errorf("upgrade-all shows with nothing to upgrade; texts: %v", tt.Texts())
	}
}
