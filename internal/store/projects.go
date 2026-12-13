package store

import (
	"context"
	"errors"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/project"
)

// ProjectCoverage is one project card: what it asks for, and whether that
// differs from the global config.
type ProjectCoverage struct {
	Project project.Project
	Tools   []ToolCoverage
	// Err is why this project's tools could not be read, if they could not.
	Err string
}

// ToolCoverage is one tool chip on a project card.
type ToolCoverage struct {
	Name      string
	Version   string
	Requested string
	// Overrides is true when the project asks for a version the global config
	// does not: the chip is drawn in the accent colour.
	Overrides bool
}

// ConfigPath is the config file a trust action should name. It prefers the
// TOML files over .tool-versions and conf.d fragments.
func (p ProjectCoverage) ConfigPath() string {
	for _, name := range p.Project.ConfigFiles {
		if name == "conf.d/" || name == ".tool-versions" {
			continue
		}
		return filepath.Join(p.Project.Dir, filepath.FromSlash(name))
	}
	return p.Project.Dir
}

// OverrideCount counts the tools this project overrides.
func (p ProjectCoverage) OverrideCount() int {
	n := 0
	for _, t := range p.Tools {
		if t.Overrides {
			n++
		}
	}
	return n
}

// Projects returns the last scan's cards.
//
// It reads the revision signal, so a binding that calls it re-runs when a scan
// finishes.
func (a *App) Projects() []ProjectCoverage {
	_ = a.projectsRev.Get()
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]ProjectCoverage(nil), a.projects...)
}

// WithProjects fills the projects page, as a finished scan leaves it. Tests and
// previews use it instead of walking the filesystem.
func (a *App) WithProjects(covered []ProjectCoverage) {
	a.mu.Lock()
	a.projects = covered
	a.refreshProjectSignatureLocked(covered)
	a.mu.Unlock()
	a.projectsRev.Set(a.projectsRev.Peek() + 1)
	a.Loaded.Set(true)
}

// RescanProject re-reads one project after its coverage failed, without
// walking the scan roots again.
func (a *App) RescanProject(dir string) {
	c := ui.Current()
	runner, err := a.run()
	if err != nil {
		c.Post(func() { a.Error.Set(a.T("notice.notFound")) })
		return
	}
	var target project.Project
	found := false
	for _, p := range a.Projects() {
		if p.Project.Dir == dir {
			target, found = p.Project, true
			break
		}
	}
	if !found {
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		global := globalRequests(ctx, runner)
		covered := a.coverProject(ctx, runner, target, global)
		c.Post(func() {
			a.mu.Lock()
			for i := range a.projects {
				if a.projects[i].Project.Dir == dir {
					a.projects[i] = covered
					break
				}
			}
			a.refreshProjectSignatureLocked(a.projects)
			a.mu.Unlock()
			a.projectsRev.Set(a.projectsRev.Peek() + 1)
		})
	}()
}

// PrepareTrust stages `mise trust` for a project whose config mise
// refused to load. It is shown only when the error mentions trust, so the
// button is not a generic "run arbitrary command" escape hatch.
func (a *App) PrepareTrust(dir, configPath string) {
	if configPath == "" {
		configPath = dir
	}
	a.PrepareThen(a.T("notice.trust", configPath), a.T("notice.trusted", configPath), nil, "trust", "-y", configPath)
	a.StagedImpact.Set(configPath)
	a.mu.Lock()
	if a.pendingAction != nil {
		a.pendingAction.rescan = dir
	}
	a.mu.Unlock()
}

// OpenProjectPanel shows the version picker under one project's card.
func (a *App) OpenProjectPanel(dir string) {
	a.ProjectPanel.Set(dir)
}

// CloseProjectPanel hides it.
func (a *App) CloseProjectPanel() {
	a.ProjectPanel.Set("")
}

// InstalledVersions lists the installed versions of a tool, newest last as
// mise lists them, so a project card can offer them directly.
func (a *App) InstalledVersions(tool string) []mise.ToolVersion {
	t, ok := a.Tool(tool)
	if !ok {
		return nil
	}
	out := make([]mise.ToolVersion, 0, len(t.Versions))
	for _, v := range t.Versions {
		if v.Installed {
			out = append(out, v)
		}
	}
	return out
}

// ScanProjects searches the scan roots and fills in each project's tools.
//
// The filesystem walk runs here; the per-project `mise ls --project` calls run
// on the goroutine, at most four at a time.
func (a *App) ScanProjects() {
	if a.Scanning.Peek() {
		return
	}
	c := ui.Current()
	runner, err := a.run()
	if err != nil {
		c.Post(func() { a.Error.Set(a.T("notice.notFound")) })
		return
	}
	roots := a.EnabledScanDirs()
	if len(roots) == 0 {
		c.Post(func() { a.Notice.Set(a.T("notice.addScanDirFirst")) })
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.setScanCancel(cancel)
	a.Scanning.Set(true)
	a.ScanDone.Set(0)
	a.ScanTotal.Set(0)
	a.Error.Set("")

	go func() {
		defer func() {
			a.setScanCancel(nil)
			cancel()
		}()

		limits := project.DefaultLimits()
		// A paused root must stay out even when a parent of it is a root:
		// adding the parent must not quietly resume the paused child.
		limits.Skip = a.disabledDirs()
		projects, err := project.Scan(ctx, roots, limits, func(p project.Progress) {
			visited := p.Visited
			c.Post(func() {
				// Total stays 0 while walking: the number of projects is not
				// known until the walk ends.
				a.ScanDone.Set(visited)
				a.ScanTotal.Set(0)
			})
		})
		limited := errors.Is(err, project.ErrLimitReached) && len(projects) > 0
		if err != nil && !limited {
			c.Post(func() {
				a.Scanning.Set(false)
				a.Error.Set(a.T("notice.scanCanceled"))
			})
			return
		}

		global := globalRequests(ctx, runner)
		c.Post(func() {
			a.ScanDone.Set(0)
			a.ScanTotal.Set(len(projects))
		})
		coverage := a.readCoverage(ctx, runner, projects, global, c)

		// Read the cancellation here, on this goroutine, before its deferred
		// cancel() runs: on the UI thread the flag would already be set for
		// every finished scan. The card errors are a second look, for a stop
		// that lands between readCoverage returning and the flag read.
		stopped := ctx.Err() != nil
		if !stopped {
			for _, pc := range coverage {
				if pc.Err != "" && strings.Contains(pc.Err, context.Canceled.Error()) {
					stopped = true
					break
				}
			}
		}

		c.Post(func() {
			a.Scanning.Set(false)
			if stopped {
				// A stop during the coverage phase arrives as an error on
				// every card; keep the cards that were shown instead of
				// replacing them with a wall of "context canceled".
				a.Notice.Set(a.T("notice.scanCanceled"))
				return
			}
			a.mu.Lock()
			a.projects = coverage
			a.refreshProjectSignatureLocked(coverage)
			a.mu.Unlock()
			a.projectsRev.Set(a.projectsRev.Peek() + 1)
			if limited {
				a.Notice.Set(a.T("notice.scanLimited"))
			} else if len(coverage) == 0 {
				a.Notice.Set(a.T("notice.scanNone"))
			} else {
				a.Notice.Set("")
			}
		})
	}()
}

// globalRequests maps a tool name to the version the global config asks for.
func globalRequests(ctx context.Context, runner Runner) map[string]string {
	out := map[string]string{}
	tools, err := runner.LS(ctx, mise.LSQuery{Global: true})
	if err != nil {
		return out
	}
	for name, versions := range tools {
		for _, v := range versions {
			if v.RequestedVersion != "" {
				out[name] = v.RequestedVersion
				break
			}
		}
	}
	return out
}

// readCoverage asks mise what each project asks for, four at a time.
func (a *App) readCoverage(ctx context.Context, runner Runner, projects []project.Project, global map[string]string, c *ui.Context) []ProjectCoverage {
	type result struct {
		at      int
		covered ProjectCoverage
	}
	results := make([]result, 0, len(projects))
	slots := make(chan struct{}, 4)
	out := make(chan result, len(projects))

	for i, p := range projects {
		slots <- struct{}{}
		go func(i int, p project.Project) {
			defer func() { <-slots }()
			out <- result{at: i, covered: a.coverProject(ctx, runner, p, global)}
		}(i, p)
	}

	for i := 0; i < len(projects); i++ {
		r := <-out
		results = append(results, r)
		sort.Slice(results, func(x, y int) bool { return results[x].at < results[y].at })
		c.Post(func() { a.ScanDone.Set(len(results)) })
	}

	done := make([]ProjectCoverage, 0, len(results))
	for _, r := range results {
		done = append(done, r.covered)
	}
	return done
}

// coverProject reads one project's requests and compares them with the global.
func (a *App) coverProject(ctx context.Context, runner Runner, p project.Project, global map[string]string) ProjectCoverage {
	out := ProjectCoverage{Project: p}
	tools, err := runner.LS(ctx, mise.LSQuery{Project: true, Dir: p.Dir})
	if err != nil {
		out.Err = errText(err)
		return out
	}
	names := make([]string, 0, len(tools))
	for name := range tools {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		for _, v := range tools[name] {
			if v.RequestedVersion == "" {
				continue
			}
			out.Tools = append(out.Tools, ToolCoverage{
				Name:      name,
				Version:   v.Version,
				Requested: v.RequestedVersion,
				Overrides: global[name] != v.RequestedVersion,
			})
		}
	}
	return out
}
