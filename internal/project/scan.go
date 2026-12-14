// Package project finds the directories that carry a mise configuration.
//
// It only reads the filesystem: deciding what those configs ask for is mise's
// job, so this package never starts a process (see the spec's hard rule).
package project

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ErrLimitReached is what Scan returns when it stopped at MaxFiles: the
// projects it found are real, but the tree was not read to the end.
var ErrLimitReached = errors.New("scan stopped at its file limit")

// Limits bound one scan, so a wrong root (a whole drive) cannot hang the app.
type Limits struct {
	// MaxDepth is how many directory levels below each root to look.
	MaxDepth int
	// MaxFiles is how many directory entries to examine overall.
	MaxFiles int
	// Skip are directory trees the walk must not enter, such as roots the
	// user paused. They are compared as normalized paths, so a paused child
	// stays skipped even after a parent of it became a root itself.
	Skip []string
}

// DefaultLimits are what the spec asks for.
func DefaultLimits() Limits { return Limits{MaxDepth: 6, MaxFiles: 5000} }

// Project is one directory holding a mise configuration.
type Project struct {
	// Dir is the absolute directory the configs sit in.
	Dir string
	// Name is the directory's own name, for the card title.
	Name string
	// ConfigFiles are the config paths found in Dir, relative to it and
	// sorted. Most are bare names such as "mise.toml"; mise/ configs are
	// "mise/config.toml".
	ConfigFiles []string
}

// skipDirs never contain a project worth listing, and walking them makes a
// scan of a real worktree take minutes.
var skipDirs = map[string]bool{
	"node_modules": true,
	".git":         true,
	"target":       true,
	"build":        true,
	"dist":         true,
	".venv":        true,
	"venv":         true,
	".idea":        true,
	".vscode":      true,
}

// configFiles are the file names (and one directory name) that make a
// directory a project.
var configFiles = map[string]bool{
	"mise.toml":        true,
	".mise.toml":       true,
	"mise.local.toml":  true,
	".mise.local.toml": true,
	".tool-versions":   true,
}

// configDirs hold the newer mise layout: mise/config.toml, .mise/config.toml
// (and the .local variants). They belong to their parent directory, so the
// parent is the project.
var configDirs = map[string]bool{
	"mise":  true,
	".mise": true,
}

// configDirFiles are the files that make a configDirs entry a project.
var configDirFiles = []string{"config.toml", "config.local.toml"}

// idiomaticFiles name a version for one tool and count as a config too.
var idiomaticFiles = map[string]bool{
	".node-version":        true,
	".nvmrc":               true,
	".python-version":      true,
	".ruby-version":        true,
	".go-version":          true,
	".java-version":        true,
	".terraform-version":   true,
	".rust-toolchain":      true,
	".rust-toolchain.toml": true,
}

// Progress reports how far a scan got, so the UI can show it moving.
type Progress struct {
	// Visited counts directories examined.
	Visited int
	// Found counts candidate projects, including ones whose tool list has not
	// been fetched yet.
	Found int
}

// Scan walks each root and returns the projects it found, sorted by directory.
//
// onProgress may be nil. The returned slice is deduplicated by directory, and
// config files are reported by base name only.
func Scan(ctx context.Context, roots []string, limits Limits, onProgress func(Progress)) ([]Project, error) {
	if limits.MaxDepth <= 0 {
		limits.MaxDepth = DefaultLimits().MaxDepth
	}
	if limits.MaxFiles <= 0 {
		limits.MaxFiles = DefaultLimits().MaxFiles
	}

	byDir := map[string][]string{}
	examined := 0
	visited := 0
	limitHit := false

	for _, root := range roots {
		if root == "" {
			continue
		}
		abs, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		if st, err := os.Stat(abs); err != nil || !st.IsDir() {
			continue
		}

		var walk func(dir string, depth int)
		walk = func(dir string, depth int) {
			if ctx.Err() != nil || examined >= limits.MaxFiles {
				if examined >= limits.MaxFiles {
					limitHit = true
				}
				return
			}
			if skippedDir(limits.Skip, dir) {
				return
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				return
			}
			visited++
			// Report movement even before a config turns up, so the UI is not
			// silent on a big, config-free tree.
			if onProgress != nil && visited%25 == 0 {
				onProgress(Progress{Visited: visited, Found: len(byDir)})
			}

			var found []string
			for _, e := range entries {
				examined++
				if examined > limits.MaxFiles {
					// The walk stops inside this directory, so no later call
					// reaches the check at the top: report the limit here or a
					// flat directory would truncate silently.
					limitHit = true
					return
				}
				name := e.Name()
				if e.IsDir() {
					if skipDirs[name] {
						continue
					}
					// mise/ and .mise/ hold config.toml in the newer layout;
					// the parent directory is the project.
					if configDirs[name] {
						for _, cf := range configDirFiles {
							if fileExists(filepath.Join(dir, name, cf)) {
								found = append(found, name+"/"+cf)
							}
						}
						continue
					}
					// conf.d holds mise config fragments and belongs to its
					// parent directory — but only when it really carries
					// fragments, or any tree with a conf.d directory would
					// count as a project.
					if name == "conf.d" {
						if hasTOML(filepath.Join(dir, name)) {
							found = append(found, "conf.d/")
						}
						continue
					}
					if depth < limits.MaxDepth {
						walk(filepath.Join(dir, name), depth+1)
					}
					continue
				}
				if isConfig(name) {
					found = append(found, name)
				}
			}
			if len(found) > 0 {
				sort.Strings(found)
				byDir[dir] = found
				if onProgress != nil {
					onProgress(Progress{Visited: visited, Found: len(byDir)})
				}
			}
		}
		walk(abs, 0)
	}

	out := make([]Project, 0, len(byDir))
	for dir, files := range byDir {
		out = append(out, Project{Dir: dir, Name: filepath.Base(dir), ConfigFiles: files})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Dir < out[j].Dir })
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	if limitHit {
		return out, ErrLimitReached
	}
	return out, nil
}

// skippedDir reports whether dir sits inside one of the skip roots. Both
// sides are lower-cased with forward slashes, which is how the store
// normalizes Windows paths.
func skippedDir(skip []string, dir string) bool {
	if len(skip) == 0 {
		return false
	}
	key := strings.ToLower(filepath.ToSlash(filepath.Clean(dir))) + "/"
	for _, s := range skip {
		sp := strings.ToLower(filepath.ToSlash(filepath.Clean(s)))
		if !strings.HasSuffix(sp, "/") {
			sp += "/"
		}
		if strings.HasPrefix(key, sp) {
			return true
		}
	}
	return false
}

// hasTOML reports whether the directory holds at least one .toml file.
func hasTOML(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".toml") {
			return true
		}
	}
	return false
}

// fileExists reports whether a regular file is at path.
func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// isConfig reports whether a file name makes its directory a project.
func isConfig(name string) bool {
	if configFiles[name] || idiomaticFiles[name] {
		return true
	}
	// mise.<env>.toml carries one environment's config.
	if strings.HasPrefix(name, "mise.") && strings.HasSuffix(name, ".toml") && name != "mise.local.toml" {
		return true
	}
	return false
}
