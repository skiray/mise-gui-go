package pages

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/store"
)

// TestInstallPanelFiltersBySearch checks that typing in the search box
// narrows the version list: the list is rebuilt on every keystroke, not read
// once when the panel is made.
func TestInstallPanelFiltersBySearch(t *testing.T) {
	app := seeded()
	app.Select("java")
	app.WithRemote("java", []mise.RemoteVersion{
		{Version: "21.0.13.1+2.0.LTS", CreatedAt: "2026-11-18T15:41:19"},
		{Version: "21.0.12+8.0.LTS", CreatedAt: "2026-07-24T15:51:55"},
		{Version: "17.0.21+9", CreatedAt: "2026-10-22T17:28:09"},
	})
	tt := ui.NewTester(func() { Tools(app) }, 1000, 700)

	if !tt.HasText("17.0.21+9") {
		t.Fatalf("the panel does not list every version; texts: %v", tt.Texts())
	}
	app.Search.Set("21.0.12")
	tt.Frame()
	if !tt.HasText("21.0.12+8.0.LTS") {
		t.Errorf("the match is missing; texts: %v", tt.Texts())
	}
	if tt.HasText("17.0.21+9") {
		t.Errorf("the filter kept a non-matching remote version; texts: %v", tt.Texts())
	}
	// 21.0.13.1 stays visible once, from the tool's own version table.
	seen := 0
	for _, s := range tt.Texts() {
		if s == "21.0.13.1+2.0.LTS" {
			seen++
		}
	}
	if seen != 1 {
		t.Errorf("21.0.13.1 shown %d times, want 1 (the version table); texts: %v", seen, tt.Texts())
	}
}

// seeded builds an app holding the shapes the tools page has to draw: an
// installed and active version, an installed but idle one, and one that is
// only requested by a config file.
func seeded() *store.App {
	return store.WithTools([]store.Tool{
		{Name: "java", Versions: []mise.ToolVersion{
			{Version: "21.0.13.1+2.0.LTS", RequestedVersion: "21", Installed: false, Active: false,
				Source: map[string]string{"type": "mise.toml"}},
		}},
		{Name: "node", Versions: []mise.ToolVersion{
			{Version: "22.24.0", RequestedVersion: "22", Installed: true, Active: true,
				Source: map[string]string{"type": "mise.toml"}},
			{Version: "20.11.1", Installed: true},
		}},
	})
}

func TestToolsPageListsTools(t *testing.T) {
	app := seeded()
	tt := ui.NewTester(func() { Tools(app) }, 1000, 700)

	for _, want := range []string{"java", "node", "2 个版本", "未安装"} {
		if !tt.HasText(want) {
			t.Errorf("the list does not show %q; texts: %v", want, tt.Texts())
		}
	}
	// The first tool wins the initial selection.
	if got := app.Selected.Peek(); got != "java" {
		t.Errorf("selection = %q, want java", got)
	}
	if !tt.HasText("请求 21") {
		t.Errorf("the requested version is missing; texts: %v", tt.Texts())
	}
}

func TestToolsPageSelectsOnClick(t *testing.T) {
	app := seeded()
	tt := ui.NewTester(func() { Tools(app) }, 1000, 700)

	if err := tt.Click("node"); err != nil {
		t.Fatalf("click node: %v", err)
	}
	if got := app.Selected.Peek(); got != "node" {
		t.Fatalf("selection = %q, want node", got)
	}
	for _, want := range []string{"22.24.0", "当前生效", "20.11.1", "请求 22"} {
		if !tt.HasText(want) {
			t.Errorf("the detail pane does not show %q; texts: %v", want, tt.Texts())
		}
	}
}

func TestToolsPageEmptyState(t *testing.T) {
	app := store.WithTools(nil)
	tt := ui.NewTester(func() { Tools(app) }, 1000, 700)

	if !tt.HasText("还没有工具") {
		t.Errorf("empty state missing; texts: %v", tt.Texts())
	}
	if got := app.Selected.Peek(); got != "" {
		t.Errorf("selection = %q, want none", got)
	}
}

// TestInstallPanelMarksInstalledVersions checks that a remote version already
// on disk says so, so the list does not invite a pointless reinstall.
func TestInstallPanelMarksInstalledVersions(t *testing.T) {
	app := seeded()
	app.Select("node")
	app.WithRemote("node", []mise.RemoteVersion{
		{Version: "22.24.0"},
		{Version: "20.11.1"},
		{Version: "18.0.0"},
	})

	tt := ui.NewTester(func() { Tools(app) }, 1100, 900)
	if !tt.HasText("已安装") {
		t.Errorf("no installed marker in the version list; texts: %v", tt.Texts())
	}
}

// TestToolsPageShowsBackendHint checks the version table when one version
// comes from two backends: both rows name their installation.
func TestToolsPageShowsBackendHint(t *testing.T) {
	app := store.WithTools([]store.Tool{
		{Name: "java", Versions: []mise.ToolVersion{
			{Version: "21.0.5", Installed: true, InstallPath: `C:\mise\installs\java\temurin-21.0.5`},
			{Version: "21.0.5", Installed: true, InstallPath: `C:\mise\installs\java\oracle-21.0.5`},
		}},
	})
	app.Select("java")

	tt := ui.NewTester(func() { Tools(app) }, 1100, 900)
	for _, want := range []string{"temurin-21.0.5", "oracle-21.0.5"} {
		if !tt.HasText(want) {
			t.Errorf("version row does not show %q; texts: %v", want, tt.Texts())
		}
	}
}

// TestInstallPanelHidesInstalled checks the "uninstalled only" switch against
// the list itself: the rendered page also shows the tool's own version table,
// which legitimately keeps the installed versions.
func TestInstallPanelHidesInstalled(t *testing.T) {
	app := seeded()
	app.Select("node")
	app.WithRemote("node", []mise.RemoteVersion{
		{Version: "22.24.0"},
		{Version: "20.11.1"},
		{Version: "18.0.0"},
	})

	tt := ui.NewTester(func() { Tools(app) }, 1100, 900)
	if !tt.HasText("仅看未安装") {
		t.Fatalf("the toggle is missing; texts: %v", tt.Texts())
	}

	before := filteredRemote(app)
	if len(before) != 3 {
		t.Fatalf("unfiltered list = %+v, want 3 versions", before)
	}

	app.HideInstalled.Set(true)
	after := filteredRemote(app)
	if len(after) != 1 || after[0].Version != "18.0.0" {
		t.Fatalf("filtered list = %+v, want only the uninstalled 18.0.0", after)
	}
}

// TestInstallPanelCountsMatches checks the line above the list.
func TestInstallPanelCountsMatches(t *testing.T) {
	app := seeded()
	app.Select("node")
	app.WithRemote("node", []mise.RemoteVersion{
		{Version: "22.24.0"},
		{Version: "20.11.1"},
		{Version: "18.0.0"},
	})
	tt := ui.NewTester(func() { Tools(app) }, 1100, 900)

	if !tt.HasText("命中 3 个版本") {
		t.Errorf("no match count; texts: %v", tt.Texts())
	}

	app.HideInstalled.Set(true)
	tt.Frame()
	if !tt.HasText("命中 1 个版本") {
		t.Errorf("the count does not follow the filter; texts: %v", tt.Texts())
	}
}
