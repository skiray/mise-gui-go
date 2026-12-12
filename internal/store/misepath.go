package store

import (
	"os"

	"mise-gui-go/internal/mise"
)

// MisePathSetting is the executable the user pinned, "" for auto-detect.
//
// It reads the revision signal, so a binding that calls it follows the
// setting changing.
func (a *App) MisePathSetting() string {
	_ = a.misePathRev.Get()
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.miseOverride
}

// SetMisePath pins the mise executable and re-reads the machine with it.
//
// A path that is not a file is refused, so a typo cannot leave the app unable
// to find mise at all: the setting keeps its previous value.
func (a *App) SetMisePath(path string) error {
	if path != "" {
		if st, err := os.Stat(path); err != nil || st.IsDir() {
			a.Notice.Set(a.T("settings.misePathBad", path))
			return os.ErrNotExist
		}
	}

	a.mu.Lock()
	a.miseOverride = path
	// The cached client was located the old way: drop it so run() re-locates.
	a.runner = nil
	a.mu.Unlock()

	if err := a.SaveSettings(); err != nil {
		return err
	}
	a.misePathRev.Set(a.misePathRev.Peek() + 1)
	a.MisePathInput.Set(path)
	if path == "" {
		a.Notice.Set(a.T("settings.misePathAutoSet"))
	} else {
		a.Notice.Set(a.T("settings.misePathSet", path))
	}
	a.Load()
	return nil
}

// ClearMisePath goes back to auto-detection.
func (a *App) ClearMisePath() error {
	return a.SetMisePath("")
}

// pinnedClient returns a client for the pinned path, or nil.
func (a *App) pinnedClient() *mise.Client {
	a.mu.Lock()
	path := a.miseOverride
	a.mu.Unlock()
	if path == "" {
		return nil
	}
	return mise.NewWithPath(path, mise.DefaultDir())
}
