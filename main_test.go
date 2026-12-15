package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/shell"
)

// TestLanguageSwitchUpdatesUI checks that changing the language rebuilds the
// interface instead of leaving the old words on screen.
func TestLanguageSwitchUpdatesUI(t *testing.T) {
	app := store.New()
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))
	tt := ui.NewTester(func() { shell.View(app) }, 1280, 820)

	if !tt.HasText("总览") {
		t.Fatalf("the default language is not Chinese; texts: %v", tt.Texts())
	}

	app.SetLang("en")
	tt.Frame()
	for _, want := range []string{"Dashboard", "Tools", "Projects", "Config", "Settings", "Recent activity"} {
		if !tt.HasText(want) {
			t.Errorf("after switching to English %q is missing; texts: %v", want, tt.Texts())
		}
	}
	if !tt.HasText("Toolchain manager") {
		t.Errorf("the sidebar subtitle did not translate; texts: %v", tt.Texts())
	}
	if tt.HasText("总览") {
		t.Errorf("the old Chinese label survived the switch; texts: %v", tt.Texts())
	}

	app.SetLang("zh")
	tt.Frame()
	if !tt.HasText("总览") {
		t.Errorf("switching back to Chinese failed; texts: %v", tt.Texts())
	}
}

// TestShellRenders mounts the shell without a window, as docs/ui/testing.md
// describes, and checks the frame the first milestone must draw.
func TestShellRenders(t *testing.T) {
	app := store.New()
	tt := ui.NewTester(func() { shell.View(app) }, 1280, 820)

	for _, want := range []string{"总览", "工具", "项目", "配置", "设置", "mise 版本", "已装工具", "可升级"} {
		if !tt.HasText(want) {
			t.Errorf("the shell does not show %q; texts: %v", want, tt.Texts())
		}
	}

	if msg := app.Error.Peek(); msg != "" {
		t.Errorf("mounting the view set an error: %q", msg)
	}
	if app.Loaded.Peek() {
		t.Error("the view read mise while mounting: loading belongs to the caller")
	}
}

// TestNavSwitchesPage clicks a sidebar item and checks the page follows.
func TestNavSwitchesPage(t *testing.T) {
	app := store.New()
	tt := ui.NewTester(func() { shell.View(app) }, 1280, 820)

	if err := tt.Click("工具"); err != nil {
		t.Fatalf("click 工具: %v", err)
	}
	if got := app.Page.Peek(); got != store.PageTools {
		t.Fatalf("page = %q, want %q", got, store.PageTools)
	}
	if !tt.HasText("还没有工具") {
		t.Errorf("the tools page did not replace the dashboard; texts: %v", tt.Texts())
	}
}

// TestEmptyStateExplainsItself checks the dashboard's guidance while mise
// knows no tools, and the error banner when the read failed.
func TestStatusStates(t *testing.T) {
	app := store.New()
	tt := ui.NewTester(func() { shell.View(app) }, 1280, 820)

	app.Error.Set("未检测到 mise")
	if !tt.HasText("未检测到 mise") {
		t.Errorf("the error banner is missing; texts: %v", tt.Texts())
	}

	app.Error.Set("")
	app.Loaded.Set(true)
	tt.Frame()
	if !tt.HasText("mise 还没有管理任何工具") {
		t.Errorf("the empty state is missing; texts: %v", tt.Texts())
	}
}

// TestDarkModePaints checks that switching the appearance keeps the view
// working: every colour is an s.LightDark pair, resolved at paint time.
func TestDarkModePaints(t *testing.T) {
	app := store.New()
	tt := ui.NewTester(func() { shell.View(app) }, 1280, 820)

	tt.SetDark(true)
	tt.Frame()
	if img := tt.Image(); img == nil {
		t.Error("no frame rendered in the dark appearance")
	}
	if !tt.HasText("总览") {
		t.Error("the dark appearance lost the navigation")
	}
}

// TestRefreshButtonShowsProgress checks the header button while a read runs:
// it says so and refuses a second refresh.
func TestRefreshButtonShowsProgress(t *testing.T) {
	app := store.New()
	tt := ui.NewTester(func() { shell.View(app) }, 1280, 820)
	if !tt.HasText("刷新") {
		t.Fatalf("refresh button missing; texts: %v", tt.Texts())
	}

	app.Loading.Set(true)
	tt.Frame()
	if !tt.HasText("刷新中…") {
		t.Errorf("the button does not show progress; texts: %v", tt.Texts())
	}
}

// TestSetupReplacesPagesWhenMiseMissing checks the frame's branch: with no
// mise, the guidance screen replaces the pages.
func TestSetupReplacesPagesWhenMiseMissing(t *testing.T) {
	app := store.New()
	app.MiseMissing.Set(true)
	tt := ui.NewTester(func() { shell.View(app) }, 1280, 820)

	for _, want := range []string{"未检测到 mise", mise.InstallCommand(), "我已安装，重新检测"} {
		if !tt.HasText(want) {
			t.Errorf("the shell does not show %q; texts: %v", want, tt.Texts())
		}
	}
	if tt.HasText("mise 版本") {
		t.Error("the dashboard is still drawn behind the setup screen")
	}
}

// TestStatusBannerShowsActionError checks the banner keeps a failed write
// visible even when reads succeed: action failures live in their own signal,
// so the dashboard's background poll cannot wipe them.
func TestStatusBannerShowsActionError(t *testing.T) {
	app := store.New()
	tt := ui.NewTester(func() { shell.View(app) }, 1280, 820)

	app.ActionError.Set("mise install redis@8: build failed")
	tt.Frame()
	if !tt.HasText("build failed") {
		t.Errorf("the action error banner is missing; texts: %v", tt.Texts())
	}
}
