package pages

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
)

// TestSettingsShowsState checks the page's read-only parts: the mise path it
// found and the app's own version line.
func TestSettingsShowsState(t *testing.T) {
	app := store.New()
	app.MisePath.Set(`C:\Users\me\.local\bin\mise.exe`)
	app.MiseVersion.Set("2026.12.6")

	tt := ui.NewTester(func() { Settings(app) }, 900, 700)
	for _, want := range []string{"主题", "跟随系统", "深色", "浅色", "mise", "2026.12.6", "诊断命令", "关于"} {
		if !tt.HasText(want) {
			t.Errorf("settings does not show %q; texts: %v", want, tt.Texts())
		}
	}
}

// TestSettingsThemeChoice checks that a click records the choice and hands it
// to the platform hook exactly once.
func TestSettingsThemeChoice(t *testing.T) {
	app := store.New()
	var applied []string
	app.ApplyTheme = func(choice string) { applied = append(applied, choice) }

	tt := ui.NewTester(func() { Settings(app) }, 900, 700)
	if got := app.Theme.Peek(); got != store.ThemeSystem {
		t.Errorf("initial theme = %q, want system", got)
	}

	if err := tt.Click("深色"); err != nil {
		t.Fatalf("click 深色: %v", err)
	}
	if got := app.Theme.Peek(); got != store.ThemeDark {
		t.Errorf("theme = %q, want dark", got)
	}
	if len(applied) != 1 || applied[0] != store.ThemeDark {
		t.Errorf("applied = %v, want one dark call", applied)
	}

	if err := tt.Click("浅色"); err != nil {
		t.Fatalf("click 浅色: %v", err)
	}
	if got := app.Theme.Peek(); got != store.ThemeLight {
		t.Errorf("theme = %q, want light", got)
	}
}

// TestSettingsShowsDataDir checks the about card's data folder line and its
// open button.
func TestSettingsShowsDataDir(t *testing.T) {
	dir := t.TempDir()
	app := store.New()
	app.SetSettingsPath(dir + `/settings.json`)

	tt := ui.NewTester(func() { Settings(app) }, 900, 800)
	if !tt.HasText("数据目录：" + dir) {
		t.Errorf("data dir line missing; texts: %v", tt.Texts())
	}
	if !tt.HasText("打开数据目录") {
		t.Errorf("open button missing; texts: %v", tt.Texts())
	}
}

// TestSettingsLanguageButtons checks the language choices: each button records
// its language, and the page follows the choice.
func TestSettingsLanguageButtons(t *testing.T) {
	app := store.New()
	app.SetSettingsPath(t.TempDir() + `/settings.json`)

	tt := ui.NewTester(func() { Settings(app) }, 900, 900)
	if !tt.HasText("语言") || !tt.HasText("中文") || !tt.HasText("English") {
		t.Fatalf("language card missing; texts: %v", tt.Texts())
	}

	if err := tt.Click("English"); err != nil {
		t.Fatalf("click English: %v", err)
	}
	if got := app.Lang.Peek(); got != "en" {
		t.Fatalf("lang = %q, want en", got)
	}
	tt.Frame()
	if !tt.HasText("Appearance") {
		t.Errorf("the page did not switch to English; texts: %v", tt.Texts())
	}

	if err := tt.Click("中文"); err != nil {
		t.Fatalf("click 中文: %v", err)
	}
	if got := app.Lang.Peek(); got != "zh" {
		t.Fatalf("lang = %q, want zh", got)
	}
}

// TestSettingsMisePathCard checks the manual-path card: field, browse, apply
// and the reset button, plus the pinned label once a path is set.
func TestSettingsMisePathCard(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "mise.exe")
	if err := os.WriteFile(exe, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	app := store.New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	app.SetRunner(pageRunner{})

	tt := ui.NewTester(func() {
		Settings(app)
	}, 1000, 1000)
	for _, want := range []string{"mise 路径", "浏览…", "使用此路径", "恢复自动检测"} {
		if !tt.HasText(want) {
			t.Errorf("settings does not show %q; texts: %v", want, tt.Texts())
		}
	}

	// Pin through the same call the button makes, from inside the view so the
	// reload has a window context.
	pin := ui.NewTester(func() {
		ui.Button("pin").OnClick(func() { _ = app.SetMisePath(exe) })
	}, 400, 300)
	if err := pin.Click("pin"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("已手动指定: " + exe) {
		t.Errorf("the pinned path is not shown; texts: %v", tt.Texts())
	}
}
