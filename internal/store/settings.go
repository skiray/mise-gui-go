package store

import (
	"encoding/json"
	"os"
	"path/filepath"

	"mise-gui-go/internal/i18n"
)

// Settings is what the app keeps between launches.
type Settings struct {
	// ScanDirs are the roots the projects page searches.
	ScanDirs []string `json:"scanDirs"`
	// DisabledScanDirs are roots the user paused; they stay in the list but
	// are skipped by a scan.
	DisabledScanDirs []string `json:"disabledScanDirs,omitempty"`
	// Theme is the chosen appearance.
	Theme string `json:"theme"`
	// Lang is the chosen UI language.
	Lang string `json:"lang"`
	// MisePath is the mise executable the user pinned; "" means auto-detect.
	MisePath string `json:"misePath,omitempty"`
}

// SettingsPath is where the settings file lives: %APPDATA%\mise-gui\settings.json.
func SettingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "mise-gui", "settings.json"), nil
}

// SetSettingsPath overrides where settings are read and written. Tests use a
// temporary file so they never touch the user's real settings.
func (a *App) SetSettingsPath(path string) {
	a.mu.Lock()
	a.settingsPath = path
	a.mu.Unlock()
}

// settingsFile returns the override, or the standard location.
func (a *App) settingsFile() (string, error) {
	a.mu.Lock()
	p := a.settingsPath
	a.mu.Unlock()
	if p != "" {
		return p, nil
	}
	return SettingsPath()
}

// DataDir is the folder the app keeps its settings and history in.
func (a *App) DataDir() string {
	p, err := a.settingsFile()
	if err != nil {
		return ""
	}
	return filepath.Dir(p)
}

// LoadSettings reads the settings file into the app. A missing or broken file
// leaves the defaults, which is what a first run looks like.
func (a *App) LoadSettings() {
	p, err := a.settingsFile()
	if err != nil {
		return
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var s Settings
	if err := json.Unmarshal(b, &s); err != nil {
		return
	}
	a.mu.Lock()
	a.scanDirs = append([]string(nil), s.ScanDirs...)
	a.disabledScanDirs = append([]string(nil), s.DisabledScanDirs...)
	a.miseOverride = s.MisePath
	a.mu.Unlock()
	a.scanDirsRev.Set(a.scanDirsRev.Peek() + 1)
	a.MisePathInput.Set(s.MisePath)
	a.misePathRev.Set(a.misePathRev.Peek() + 1)
	// Load the language before applying the theme: applying it calls
	// ApplyTheme, and main's ApplyTheme saves the settings file. Saving while
	// Lang still held its default would write zh back over the saved en.
	if s.Lang != "" {
		if i18n.Valid(s.Lang) {
			a.Lang.Set(s.Lang)
		}
	}
	if s.Theme != "" {
		a.SetTheme(s.Theme)
	}
}

// SaveSettings writes the settings file, creating its directory.
func (a *App) SaveSettings() error {
	p, err := a.settingsFile()
	if err != nil {
		return err
	}
	a.mu.Lock()
	override := a.miseOverride
	a.mu.Unlock()
	s := Settings{
		ScanDirs:         a.ScanDirs(),
		DisabledScanDirs: a.disabledDirs(),
		Theme:            a.Theme.Peek(),
		Lang:             a.Lang.Peek(),
		MisePath:         override,
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(p, b, 0o644)
}

// ScanDirs returns the scan roots.
//
// It reads the revision signal so a binding that calls it follows changes.
func (a *App) ScanDirs() []string {
	_ = a.scanDirsRev.Get()
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.scanDirs...)
}

// EnabledScanDirs returns the roots a scan should walk.
func (a *App) EnabledScanDirs() []string {
	_ = a.scanDirsRev.Get()
	a.mu.Lock()
	defer a.mu.Unlock()
	disabled := make(map[string]bool, len(a.disabledScanDirs))
	for _, d := range a.disabledScanDirs {
		disabled[d] = true
	}
	out := make([]string, 0, len(a.scanDirs))
	for _, d := range a.scanDirs {
		if !disabled[d] {
			out = append(out, d)
		}
	}
	return out
}

// disabledDirs returns a copy of the paused roots.
func (a *App) disabledDirs() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.disabledScanDirs...)
}
