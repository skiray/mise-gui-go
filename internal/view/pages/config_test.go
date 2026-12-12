package pages

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"mise-gui-go/internal/store"
)

// configApp builds an app whose global config is a temporary file.
func configApp(t *testing.T) (*store.App, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("[tools]\nnode = \"22\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", path)

	app := store.New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	return app, path
}

func TestConfigPageEditsAndSaves(t *testing.T) {
	app, path := configApp(t)
	tt := ui.NewTester(func() { Config(app) }, 1100, 800)

	if !tt.HasText("全局") {
		t.Fatalf("the target list is missing the global config; texts: %v", tt.Texts())
	}
	if err := tt.Click("全局"); err != nil {
		t.Fatalf("click 全局: %v", err)
	}
	if app.Editor() == nil {
		t.Fatal("the editor did not open the file")
	}
	if !tt.HasText("保存") {
		t.Errorf("save button missing; texts: %v", tt.Texts())
	}

	// Type into the buffer, then save.
	text := app.EditorText()
	app.Editor().Buffer.Edit(editor.Edit{Start: len(text), End: len(text), Text: "python = \"3.13\"\n"})
	tt.Frame()
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("click 保存: %v", err)
	}
	tt.Frame()
	if !tt.HasText("保存前确认改动") {
		t.Fatalf("the diff panel did not open; texts: %v", tt.Texts())
	}
	if !tt.HasText(`+ python = "3.13"`) {
		t.Errorf("the added line is missing from the diff; texts: %v", tt.Texts())
	}

	if err := tt.Click("确认写入"); err != nil {
		t.Fatalf("click 确认写入: %v", err)
	}
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(onDisk), `python = "3.13"`) {
		t.Errorf("file = %q", onDisk)
	}
	if tt.HasText("保存前确认改动") {
		t.Error("the diff panel stayed after the save")
	}
}

func TestConfigPageWithoutFiles(t *testing.T) {
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", filepath.Join(t.TempDir(), "missing.toml"))
	app := store.New()
	app.SetSettingsPath(t.TempDir() + `/settings.json`)

	tt := ui.NewTester(func() { Config(app) }, 1100, 800)
	if !tt.HasText("未创建") {
		t.Errorf("a missing global config should say so; texts: %v", tt.Texts())
	}
	if !tt.HasText("选一个配置文件开始编辑") {
		t.Errorf("the empty editor hint is missing; texts: %v", tt.Texts())
	}
}

// TestConfigDiffShowsLongFiles covers a change deep in a long file: the panel
// used to cut at 40 lines, which hid the change entirely.
func TestConfigDiffShowsLongFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	var body strings.Builder
	body.WriteString("[tools]\n")
	for i := 0; i < 80; i++ {
		fmt.Fprintf(&body, "# filler %02d\n", i)
	}
	if err := os.WriteFile(path, []byte(body.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", path)

	app := store.New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	if err := app.OpenConfig(path); err != nil {
		t.Fatal(err)
	}
	text := app.EditorText()
	app.Editor().Buffer.Edit(editor.Edit{Start: len(text), End: len(text), Text: "python = \"3.13\"\n"})
	if err := app.PreviewSave(); err != nil {
		t.Fatal(err)
	}

	tt := ui.NewTester(func() { Config(app) }, 1000, 1000)
	if !tt.HasText(`+ python = "3.13"`) {
		t.Errorf("a change past line 40 is not shown; texts: %v", tt.Texts())
	}
}
