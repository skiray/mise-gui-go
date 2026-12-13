package store

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui/editor"

	"mise-gui-go/internal/diff"
)

// ConfigTarget is one mise.toml the config page can edit.
type ConfigTarget struct {
	// Path is the file on disk.
	Path string
	// Label is what the list shows: 全局, or the project's name.
	Label string
	// Dir is the project's directory for a project config, "" for the global.
	Dir string
	// Exists is false when the file is not there yet.
	Exists bool
}

// GlobalConfigPath is where mise writes `use --global`: MISE_GLOBAL_CONFIG_FILE
// if set, else the XDG location.
func GlobalConfigPath() string {
	if p := os.Getenv("MISE_GLOBAL_CONFIG_FILE"); p != "" {
		return p
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "mise", "config.toml")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "mise", "config.toml")
}

// ConfigTargets lists the global config and every project config the scan
// found that mise can edit as TOML. .tool-versions is left alone: it is not
// TOML, and the page would corrupt it.
//
// It reads the targets revision, so the list re-runs after a save creates a
// file and its "未创建" badge does not outlive the file it described.
func (a *App) ConfigTargets() []ConfigTarget {
	_ = a.configTargetsRev.Get()
	out := []ConfigTarget{}
	if p := GlobalConfigPath(); p != "" {
		out = append(out, ConfigTarget{Path: p, Label: a.T("config.global"), Exists: fileExists(p)})
	}
	for _, pc := range a.Projects() {
		for _, name := range pc.Project.ConfigFiles {
			if !editableConfig(name) {
				continue
			}
			p := filepath.Join(pc.Project.Dir, filepath.FromSlash(name))
			out = append(out, ConfigTarget{
				Path:   p,
				Label:  pc.Project.Name,
				Dir:    pc.Project.Dir,
				Exists: true,
			})
			break
		}
	}
	return out
}

// editableConfig reports whether the page can write this config safely. It
// skips .tool-versions (not TOML) and conf.d fragments (edited as a set), but
// accepts both the root files and the mise/ and .mise/ layouts.
func editableConfig(name string) bool {
	switch name {
	case "mise.toml", ".mise.toml", "mise.local.toml", ".mise.local.toml",
		"mise/config.toml", "mise/config.local.toml",
		".mise/config.toml", ".mise/config.local.toml":
		return true
	}
	return false
}

// OpenConfig loads a file into the editor, remembering its original text so a
// save can show what changed.
func (a *App) OpenConfig(path string) error {
	b, err := os.ReadFile(path)
	// A config the user has not created yet is a valid target: open an empty
	// buffer so ConfirmSave can create it (it already makes the directory).
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(b)
	buf := editor.NewBuffer(text)
	buf.SetLanguage(editor.LanguageFor("mise.toml"))

	var mod time.Time
	if info, err := os.Stat(path); err == nil {
		mod = info.ModTime()
	}
	a.mu.Lock()
	a.editorState = &editor.State{Buffer: buf}
	a.editorOriginal = text
	a.editorPath = path
	a.editorMod = mod
	a.mu.Unlock()

	a.ConfigPath.Set(path)
	a.ConfigDiff.Set("")
	a.ConfigPending.Set(false)
	a.configRev.Set(a.configRev.Peek() + 1)
	if path == GlobalConfigPath() {
		a.loadStructured(text)
	}
	return nil
}

// Editor returns the editor state, or nil before a file is opened.
//
// It reads the revision signal so a binding that calls it follows the editor
// appearing, which is what the config page's pane does.
func (a *App) Editor() *editor.State {
	_ = a.configRev.Get()
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.editorState
}

// EditorText is the text in the editor right now.
//
// It goes through WriteTo, not String: the buffer keeps every line as \n and
// remembers the ending the file had, so String reads a CRLF file back as LF
// and a save would rewrite every line ending. WriteTo writes each line with
// its own ending again, which is what the diff and the save must compare.
func (a *App) EditorText() string {
	st := a.Editor()
	if st == nil {
		return ""
	}
	var b strings.Builder
	if _, err := st.Buffer.WriteTo(&b); err != nil {
		return st.Buffer.String()
	}
	return b.String()
}

// EditorDirty reports whether the buffer differs from what was loaded.
func (a *App) EditorDirty() bool {
	st := a.Editor()
	return st != nil && st.Buffer.Modified()
}

// PreviewSave compares the editor with the file and stages the write: nothing
// reaches disk until ConfirmSave runs.
func (a *App) PreviewSave() error {
	a.mu.Lock()
	path, original := a.editorPath, a.editorOriginal
	a.mu.Unlock()
	if path == "" {
		return os.ErrNotExist
	}
	current := a.EditorText()
	if !diff.Changed(original, current) {
		a.Notice.Set(a.T("notice.unchanged"))
		return nil
	}
	a.ConfigDiff.Set(diff.Text(original, current))
	a.ConfigPending.Set(true)
	return nil
}

// CancelSave drops the staged write, leaving the editor as it is.
func (a *App) CancelSave() {
	a.ConfigPending.Set(false)
	a.ConfigDiff.Set("")
}

// ConfirmSave writes the editor's text over the file, then reloads the tool
// state so the version lists match what the config now asks for.
func (a *App) ConfirmSave() error {
	a.mu.Lock()
	path := a.editorPath
	a.mu.Unlock()
	if path == "" {
		return os.ErrNotExist
	}
	text := a.EditorText()
	if err := writeFile(path, []byte(text), 0o644); err != nil {
		return err
	}
	if st := a.Editor(); st != nil {
		st.Buffer.MarkSaved()
	}
	var mod time.Time
	if info, err := os.Stat(path); err == nil {
		mod = info.ModTime()
	}
	a.mu.Lock()
	a.editorOriginal = text
	a.editorMod = mod
	a.mu.Unlock()

	a.ConfigPending.Set(false)
	a.ConfigDiff.Set("")
	a.Notice.Set(a.T("notice.saved", filepath.Base(path)))
	a.record("config", path, "", "", nil, nil, 0)
	// The file now exists: the config list's badge has to re-check.
	a.configTargetsRev.Set(a.configTargetsRev.Peek() + 1)
	return nil
}

// fileExists reports whether a regular file is at path.
func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
