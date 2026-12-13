package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"mise-gui-go/internal/project"
)

func TestOpenPreviewAndSaveConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mise.toml")
	if err := os.WriteFile(path, []byte("[tools]\nnode = \"22\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	if err := app.OpenConfig(path); err != nil {
		t.Fatalf("OpenConfig: %v", err)
	}
	if got := app.EditorText(); got != "[tools]\nnode = \"22\"\n" {
		t.Fatalf("editor text = %q", got)
	}
	if app.EditorDirty() {
		t.Error("a freshly opened file is dirty")
	}

	// Saving without a change says so instead of staging anything.
	if err := app.PreviewSave(); err != nil {
		t.Fatalf("PreviewSave: %v", err)
	}
	if app.ConfigPending.Peek() {
		t.Error("an unchanged file staged a write")
	}

	// Edit the buffer, then preview and confirm.
	st := app.Editor()
	st.Buffer.Edit(editor.Edit{Start: len("[tools]\nnode = \"22\"\n"), End: len("[tools]\nnode = \"22\"\n"), Text: "python = \"3.13\"\n"})
	if !app.EditorDirty() {
		t.Fatal("the edit did not mark the buffer dirty")
	}
	if err := app.PreviewSave(); err != nil {
		t.Fatalf("PreviewSave: %v", err)
	}
	diff := app.ConfigDiff.Peek()
	if !strings.Contains(diff, "+ python = \"3.13\"") {
		t.Errorf("diff = %q", diff)
	}
	if !app.ConfigPending.Peek() {
		t.Fatal("no write was staged")
	}

	// The file is untouched until ConfirmSave.
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(onDisk), "python") {
		t.Fatal("the file changed before confirmation")
	}

	if err := app.ConfirmSave(); err != nil {
		t.Fatalf("ConfirmSave: %v", err)
	}
	onDisk, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(onDisk), "python = \"3.13\"") {
		t.Errorf("saved file = %q", onDisk)
	}
	if app.ConfigPending.Peek() {
		t.Error("the staged write survived the save")
	}
	if app.EditorDirty() {
		t.Error("the buffer still looks dirty after saving")
	}
	if got := len(app.History()); got != 1 {
		t.Fatalf("history = %d entries, want the save", got)
	}
	if got := app.HistoryLabel(app.History()[0]); got != "保存配置 mise.toml" {
		t.Errorf("history label = %q", got)
	}
}

func TestCancelSaveKeepsTheFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mise.toml")
	if err := os.WriteFile(path, []byte("a = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	if err := app.OpenConfig(path); err != nil {
		t.Fatal(err)
	}
	st := app.Editor()
	st.Buffer.Edit(editor.Edit{Start: 0, End: 0, Text: "b = 2\n"})
	if err := app.PreviewSave(); err != nil {
		t.Fatal(err)
	}
	app.CancelSave()
	if app.ConfigPending.Peek() || app.ConfigDiff.Peek() != "" {
		t.Error("CancelSave left the preview in place")
	}
	onDisk, _ := os.ReadFile(path)
	if string(onDisk) != "a = 1\n" {
		t.Errorf("file changed after cancel: %q", onDisk)
	}
}

func TestConfigTargetsListsGlobalAndProjects(t *testing.T) {
	dir := t.TempDir()
	global := filepath.Join(dir, "global.toml")
	if err := os.WriteFile(global, []byte("[tools]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", global)

	projDir := filepath.Join(dir, "proj")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	projConfig := filepath.Join(projDir, "mise.toml")
	if err := os.WriteFile(projConfig, []byte("[tools]\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	app := New()
	app.WithProjects([]ProjectCoverage{{
		Project: project.Project{Dir: projDir, Name: "proj", ConfigFiles: []string{"mise.toml"}},
	}})

	targets := app.ConfigTargets()
	if len(targets) != 2 {
		t.Fatalf("targets = %+v", targets)
	}
	if targets[0].Label != "全局" || !targets[0].Exists {
		t.Errorf("global target = %+v", targets[0])
	}
	if targets[1].Label != "proj" || targets[1].Path != projConfig {
		t.Errorf("project target = %+v", targets[1])
	}
}

func TestOpenMissingConfigCanBeCreated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new", "config.toml")
	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))

	if err := app.OpenConfig(path); err != nil {
		t.Fatalf("OpenConfig on a not-yet-created file: %v", err)
	}
	if got := app.EditorText(); got != "" {
		t.Fatalf("editor text = %q, want empty", got)
	}
	st := app.Editor()
	st.Buffer.Edit(editor.Edit{Start: 0, End: 0, Text: "[tools]\n"})
	if err := app.PreviewSave(); err != nil {
		t.Fatalf("PreviewSave: %v", err)
	}
	if !app.ConfigPending.Peek() {
		t.Fatal("no write was staged")
	}
	if err := app.ConfirmSave(); err != nil {
		t.Fatalf("ConfirmSave: %v", err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("created config: %v", err)
	}
	if string(b) != "[tools]\n" {
		t.Errorf("created config = %q", b)
	}
}

func TestConfigTargetsListsNewLayouts(t *testing.T) {
	dir := t.TempDir()
	global := filepath.Join(dir, "global.toml")
	if err := os.WriteFile(global, []byte("[tools]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", global)

	projDir := filepath.Join(dir, "proj")
	if err := os.MkdirAll(filepath.Join(projDir, "mise"), 0o755); err != nil {
		t.Fatal(err)
	}
	projConfig := filepath.Join(projDir, "mise", "config.toml")
	if err := os.WriteFile(projConfig, []byte("[tools]\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	app := New()
	app.WithProjects([]ProjectCoverage{{
		Project: project.Project{Dir: projDir, Name: "proj", ConfigFiles: []string{"mise/config.toml"}},
	}})

	targets := app.ConfigTargets()
	if len(targets) != 2 {
		t.Fatalf("targets = %+v", targets)
	}
	if targets[1].Path != projConfig {
		t.Errorf("project target = %+v, want %s", targets[1], projConfig)
	}
}

// TestConfigPageRequiresAFile keeps the empty case honest: no editor, no save.
func TestConfigSaveWithoutOpen(t *testing.T) {
	app := New()
	if err := app.PreviewSave(); err == nil {
		t.Error("PreviewSave without an open file should fail")
	}
	if err := app.ConfirmSave(); err == nil {
		t.Error("ConfirmSave without an open file should fail")
	}
}

var _ = ui.NewSignal[int] // keep the ui import used if signals move out

// TestOpenPreviewAndSaveKeepsCRLF pins the line-ending behavior: an untouched
// CRLF file must not stage a write, a one-line edit must show one changed
// line, and a save must keep the file's CRLF endings instead of rewriting
// every line as LF.
func TestOpenPreviewAndSaveKeepsCRLF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mise.toml")
	if err := os.WriteFile(path, []byte("[tools]\r\nnode = \"22\"\r\npython = \"3.13\"\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	if err := app.OpenConfig(path); err != nil {
		t.Fatal(err)
	}

	// Saving without typing anything must not stage a write.
	if err := app.PreviewSave(); err != nil {
		t.Fatal(err)
	}
	if app.ConfigPending.Peek() {
		t.Errorf("an untouched CRLF file staged a write; diff:\n%s", app.ConfigDiff.Peek())
	}
	app.CancelSave()

	// Changing one line shows one removed and one added line.
	st := app.Editor()
	text := app.EditorText()
	at := strings.Index(text, "3.13")
	if at < 0 {
		t.Fatalf("editor text = %q", text)
	}
	st.Buffer.Edit(editor.Edit{Start: at, End: at + len("3.13"), Text: "3.14"})
	if err := app.PreviewSave(); err != nil {
		t.Fatal(err)
	}
	removed, added := 0, 0
	for _, line := range strings.Split(strings.TrimRight(app.ConfigDiff.Peek(), "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "- "):
			removed++
		case strings.HasPrefix(line, "+ "):
			added++
		}
	}
	if removed != 1 || added != 1 {
		t.Errorf("a one-line edit produced %d removed / %d added lines:\n%s", removed, added, app.ConfigDiff.Peek())
	}

	if err := app.ConfirmSave(); err != nil {
		t.Fatal(err)
	}
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(onDisk), "\r\n") {
		t.Errorf("saving converted the file's CRLF endings to LF: %q", onDisk)
	}
	if !strings.Contains(string(onDisk), "3.14") {
		t.Errorf("the edit did not survive the save: %q", onDisk)
	}
}
