package store

import (
	"os"
	"strconv"
	"time"
)

// autoRefreshInterval matches the reference dashboard; other pages only
// reload when one of their files changes.
const autoRefreshInterval = 5 * time.Second

// StartAutoRefresh starts the one background ticker the app needs. refresh
// must hand the work to the UI thread (main uses Window.Update).
func (a *App) StartAutoRefresh(refresh func()) {
	a.autoRefresh.Do(func() {
		go func() {
			t := time.NewTicker(autoRefreshInterval)
			defer t.Stop()
			for range t.C {
				refresh()
			}
		}()
	})
}

// AutoRefresh is run on the UI thread by the ticker: the dashboard polls,
// while projects and config only reload when a watched file changed.
func (a *App) AutoRefresh() {
	switch a.Page.Peek() {
	case PageDashboard:
		if !a.Loading.Peek() && !a.MiseMissing.Peek() {
			// Quiet: polling must not flash the header's 刷新中 every five
			// seconds, nor wipe the error a failed action left.
			a.load(true)
		}
	case PageProjects:
		a.refreshProjectsIfChanged()
	case PageConfig:
		a.refreshConfigIfChanged()
	}
}

func (a *App) refreshProjectsIfChanged() {
	if a.Scanning.Peek() || a.Busy.Peek() != "" {
		return
	}
	projects := a.Projects()
	if len(projects) == 0 {
		return
	}
	sig := projectSignature(projects)
	a.mu.Lock()
	previous := a.projectSig
	a.projectSig = sig
	a.mu.Unlock()
	if previous != "" && previous != sig {
		a.ScanProjects()
	}
}

func (a *App) refreshConfigIfChanged() {
	a.mu.Lock()
	path, mod := a.editorPath, a.editorMod
	a.mu.Unlock()
	if path == "" || mod.IsZero() || a.EditorDirty() {
		return
	}
	info, err := os.Stat(path)
	if err != nil || !info.ModTime().After(mod) {
		return
	}
	if err := a.OpenConfig(path); err != nil {
		a.Error.Set(err.Error())
	}
}

func projectSignature(projects []ProjectCoverage) string {
	var b []byte
	for _, p := range projects {
		for _, name := range p.Project.ConfigFiles {
			path := p.Project.Dir + "/" + name
			info, err := os.Stat(path)
			if err != nil {
				b = append(b, path...)
				b = append(b, '?', ';')
				continue
			}
			b = append(b, path...)
			b = append(b, ':', ';')
			b = append(b, strconv.FormatInt(info.ModTime().UnixNano(), 10)...)
			b = append(b, ';')
			b = append(b, strconv.FormatInt(info.Size(), 10)...)
			b = append(b, ';')
		}
	}
	return string(b)
}

// refreshProjectSignatureLocked stores the current signature after a scan.
// It assumes a.mu is held.
func (a *App) refreshProjectSignatureLocked(projects []ProjectCoverage) {
	a.projectSig = projectSignature(projects)
}
