package store

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	scanDriveRoot = regexp.MustCompile(`^[A-Za-z]:/?$`)
	scanUNCRoot   = regexp.MustCompile(`^//[^/]+/[^/]+/?$`)
	scanMountRoot = regexp.MustCompile(`^/(mnt|media|run/media)/[^/]+(/[^/]+)?$`)
)

// NormalizeScanDir turns a picked folder into the form stored in settings.
func NormalizeScanDir(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return ""
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	abs = filepath.Clean(abs)
	if abs != "/" && !scanDriveRoot.MatchString(filepath.ToSlash(abs)) {
		abs = strings.TrimRight(abs, `\\/`)
	}
	return abs
}

// ScanDirRisk names a dangerous root, or "" when the path is ordinary. The
// UI asks for confirmation before adding a risky one.
func ScanDirRisk(dir string) string {
	p := filepath.ToSlash(filepath.Clean(dir))
	lower := strings.ToLower(p)
	switch {
	case scanDriveRoot.MatchString(p):
		return "driveRoot"
	case scanUNCRoot.MatchString(p):
		return "uncRoot"
	case p == "/":
		return "systemRoot"
	case strings.HasPrefix(lower, "/volumes/") &&
		strings.Count(strings.TrimPrefix(lower, "/volumes/"), "/") == 0:
		return "volumeRoot"
	case scanMountRoot.MatchString(lower):
		return "mountRoot"
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && pathKey(dir) == pathKey(home) {
		return "homeRoot"
	}
	return ""
}

// AskAddScanDir adds an ordinary root immediately, but puts a risky root in
// PendingScanDir so the page can ask before walking a whole drive.
func (a *App) AskAddScanDir(dir string) {
	dir = NormalizeScanDir(dir)
	if dir == "" {
		return
	}
	if ScanDirRisk(dir) != "" {
		a.PendingScanDir.Set(dir)
		return
	}
	a.AddScanDir(dir)
}

// ConfirmPendingScanDir accepts the risky root the dialog asked about.
func (a *App) ConfirmPendingScanDir() {
	dir := a.PendingScanDir.Peek()
	a.PendingScanDir.Set("")
	if dir != "" {
		a.AddScanDir(dir)
	}
}

// CancelPendingScanDir drops the risky root without adding it.
func (a *App) CancelPendingScanDir() {
	a.PendingScanDir.Set("")
}

// AddScanDir adds a root, enables it when it already exists, removes roots
// covered by it, and saves the settings.
func (a *App) AddScanDir(dir string) {
	dir = NormalizeScanDir(dir)
	if dir == "" {
		return
	}
	a.mu.Lock()
	// Same root: re-enable it instead of adding a duplicate.
	for _, d := range a.scanDirs {
		if pathKey(d) == pathKey(dir) {
			a.disabledScanDirs = removePath(a.disabledScanDirs, d)
			a.mu.Unlock()
			a.scanDirsRev.Set(a.scanDirsRev.Peek() + 1)
			_ = a.SaveSettings()
			return
		}
	}
	// An enabled parent already covers it.
	for _, d := range a.scanDirs {
		if !a.isDisabled(d) && pathContains(d, dir) {
			a.mu.Unlock()
			a.Notice.Set(a.T("notice.scanDirCovered", d))
			return
		}
	}
	// Keep the list normalized: children of the new root are redundant.
	kept := make([]string, 0, len(a.scanDirs)+1)
	for _, d := range a.scanDirs {
		if !pathContains(dir, d) {
			kept = append(kept, d)
		}
	}
	a.scanDirs = append(kept, dir)
	a.disabledScanDirs = removePath(a.disabledScanDirs, dir)
	a.mu.Unlock()
	a.scanDirsRev.Set(a.scanDirsRev.Peek() + 1)
	_ = a.SaveSettings()
}

// SetScanDirEnabled pauses or resumes one root.
func (a *App) SetScanDirEnabled(dir string, enabled bool) {
	dir = NormalizeScanDir(dir)
	if dir == "" {
		return
	}
	a.mu.Lock()
	found := false
	for _, d := range a.scanDirs {
		if pathKey(d) == pathKey(dir) {
			dir = d
			found = true
			break
		}
	}
	if !found {
		a.mu.Unlock()
		return
	}
	if enabled {
		a.disabledScanDirs = removePath(a.disabledScanDirs, dir)
	} else if !containsPath(a.disabledScanDirs, dir) {
		a.disabledScanDirs = append(a.disabledScanDirs, dir)
	}
	a.mu.Unlock()
	a.scanDirsRev.Set(a.scanDirsRev.Peek() + 1)
	_ = a.SaveSettings()
}

// ScanDirEnabled reports whether a root takes part in scans.
func (a *App) ScanDirEnabled(dir string) bool {
	_ = a.scanDirsRev.Get()
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, d := range a.scanDirs {
		if pathKey(d) == pathKey(dir) {
			return !a.isDisabled(d)
		}
	}
	return false
}

// RemoveScanDir drops a root and saves the settings.
func (a *App) RemoveScanDir(dir string) {
	dir = NormalizeScanDir(dir)
	a.mu.Lock()
	kept := make([]string, 0, len(a.scanDirs))
	for _, d := range a.scanDirs {
		if pathKey(d) != pathKey(dir) {
			kept = append(kept, d)
		}
	}
	a.scanDirs = kept
	a.disabledScanDirs = removePath(a.disabledScanDirs, dir)
	a.mu.Unlock()
	a.scanDirsRev.Set(a.scanDirsRev.Peek() + 1)
	_ = a.SaveSettings()
}

// isDisabled assumes a.mu is held.
func (a *App) isDisabled(dir string) bool {
	for _, d := range a.disabledScanDirs {
		if pathKey(d) == pathKey(dir) {
			return true
		}
	}
	return false
}

func containsPath(paths []string, dir string) bool {
	for _, p := range paths {
		if pathKey(p) == pathKey(dir) {
			return true
		}
	}
	return false
}

func removePath(paths []string, dir string) []string {
	kept := make([]string, 0, len(paths))
	for _, p := range paths {
		if pathKey(p) != pathKey(dir) {
			kept = append(kept, p)
		}
	}
	return kept
}

func pathKey(path string) string {
	return strings.ToLower(filepath.ToSlash(filepath.Clean(path)))
}

func pathContains(parent, child string) bool {
	p, c := pathKey(parent), pathKey(child)
	if p == c {
		return true
	}
	if !strings.HasSuffix(p, "/") {
		p += "/"
	}
	return strings.HasPrefix(c, p)
}
