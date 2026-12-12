package mise

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var lockfilePathPattern = regexp.MustCompile(`(?i)(?:^|\s)(~?[^\s]+[/\\]mise[/\\]lockfiles[/\\][A-Za-z0-9._-]+)`)

// LockfileDirs are the places mise keeps its lock files. The list mirrors the
// locations the reference app checks, with MISE_CACHE_DIR taking priority.
func LockfileDirs() []string {
	if dir := os.Getenv("MISE_CACHE_DIR"); dir != "" {
		return []string{filepath.Join(dir, "lockfiles")}
	}
	var dirs []string
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		dirs = append(dirs, filepath.Join(local, "mise", "lockfiles"))
	}
	if cache := os.Getenv("XDG_CACHE_HOME"); cache != "" {
		dirs = append(dirs, filepath.Join(cache, "mise", "lockfiles"))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs, filepath.Join(home, ".cache", "mise", "lockfiles"))
	}
	return dirs
}

// SnapshotLockfiles records the files and modification times under the
// lockfile directories before a command runs.
func SnapshotLockfiles() map[string]time.Time {
	out := map[string]time.Time{}
	for _, dir := range LockfileDirs() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			out[filepath.Join(dir, e.Name())] = info.ModTime()
		}
	}
	return out
}

// CleanupLockfiles removes lock files created or touched by a failed command,
// or named in its output. It refuses paths outside the lockfile directories.
func CleanupLockfiles(before map[string]time.Time, output string) []string {
	candidates := map[string]bool{}
	for _, dir := range LockfileDirs() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			path := filepath.Join(dir, e.Name())
			info, err := e.Info()
			if err != nil {
				continue
			}
			old, existed := before[path]
			if !existed || info.ModTime().After(old) {
				candidates[path] = true
			}
		}
	}
	for _, m := range lockfilePathPattern.FindAllStringSubmatch(output, -1) {
		if len(m) > 1 {
			candidates[expandHome(m[1])] = true
		}
	}

	var removed []string
	for path := range candidates {
		if !safeLockfilePath(path) {
			continue
		}
		if err := os.Remove(path); err == nil {
			removed = append(removed, path)
		}
	}
	return removed
}

func safeLockfilePath(path string) bool {
	path = filepath.Clean(path)
	for _, dir := range LockfileDirs() {
		dir = filepath.Clean(dir)
		rel, err := filepath.Rel(dir, path)
		if err != nil || rel == "." || rel == ".." ||
			strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		return true
	}
	return false
}

func expandHome(path string) string {
	if !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[2:])
}
