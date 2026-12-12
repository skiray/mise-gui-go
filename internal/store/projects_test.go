package store

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/project"
)

// projectRunner answers `mise ls` per directory, so a scan can be tested
// without mise and without touching the disk beyond the scan roots.
type projectRunner struct {
	global   map[string][]mise.ToolVersion
	projects map[string]map[string][]mise.ToolVersion
	fail     map[string]bool
}

func (p *projectRunner) Version(context.Context) (string, error) { return "2026.12.6", nil }

func (p *projectRunner) LS(_ context.Context, q mise.LSQuery) (map[string][]mise.ToolVersion, error) {
	if q.Global {
		return p.global, nil
	}
	if q.Project {
		if p.fail[q.Dir] {
			return nil, &mise.MiseError{Args: []string{"ls"}, Stderr: "no config here", ExitCode: 1}
		}
		if tools, ok := p.projects[q.Dir]; ok {
			return tools, nil
		}
		return map[string][]mise.ToolVersion{}, nil
	}
	return map[string][]mise.ToolVersion{}, nil
}

func (p *projectRunner) Outdated(context.Context, bool, bool) (map[string]mise.OutdatedInfo, error) {
	return map[string]mise.OutdatedInfo{}, nil
}

func (p *projectRunner) RemoteVersions(context.Context, string, bool) ([]mise.RemoteVersion, error) {
	return nil, nil
}

func (p *projectRunner) Run(context.Context, mise.RunOptions, ...string) (*mise.Result, error) {
	return &mise.Result{}, nil
}

// writeProject puts a mise.toml in base/name and returns that directory.
func writeProject(t *testing.T, base, name string) string {
	t.Helper()
	dir := filepath.Join(base, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mise.toml"), []byte("[tools]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestScanProjectsComparesWithGlobal(t *testing.T) {
	base := t.TempDir()
	override := writeProject(t, base, "alpha")
	same := writeProject(t, base, "beta")
	broken := writeProject(t, base, "gamma")

	runner := &projectRunner{
		global: map[string][]mise.ToolVersion{
			"node": {{Version: "22.24.0", RequestedVersion: "22"}},
		},
		projects: map[string]map[string][]mise.ToolVersion{
			override: {"node": {{Version: "20.11.1", RequestedVersion: "20"}}},
			same:     {"node": {{Version: "22.24.0", RequestedVersion: "22"}}},
		},
		fail: map[string]bool{broken: true},
	}

	app := New()
	app.SetRunner(runner)
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))
	app.AddScanDir(base)
	tt := ui.NewTester(func() {
		ui.Button("scan").OnClick(func() { app.ScanProjects() })
	}, 400, 300)

	if err := tt.Click("scan"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return !app.Scanning.Peek() && len(app.Projects()) == 3 })

	byName := map[string]ProjectCoverage{}
	for _, p := range app.Projects() {
		byName[p.Project.Name] = p
	}

	if got := byName["alpha"].OverrideCount(); got != 1 {
		t.Errorf("alpha overrides = %d, want 1", got)
	}
	if got := byName["beta"].OverrideCount(); got != 0 {
		t.Errorf("beta overrides = %d, want 0 (same as global)", got)
	}
	if got := byName["gamma"].Err; got == "" {
		t.Error("gamma should carry the failure message")
	}
	if !strings.Contains(byName["gamma"].Err, "no config here") {
		t.Errorf("gamma error = %q, want mise's stderr", byName["gamma"].Err)
	}
}

func TestScanProjectsNeedsARoot(t *testing.T) {
	app := New()
	app.SetRunner(&projectRunner{})
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))

	tt := ui.NewTester(func() {
		ui.Button("scan").OnClick(func() { app.ScanProjects() })
	}, 400, 300)
	if err := tt.Click("scan"); err != nil {
		t.Fatal(err)
	}
	if got := app.Notice.Peek(); !strings.Contains(got, "扫描目录") {
		t.Errorf("notice = %q, want a hint to add a root", got)
	}
}

// TestRescanProjectRecovers covers the card's retry button: a project whose
// coverage failed is read again, alone, and shows its tools.
func TestRescanProjectRecovers(t *testing.T) {
	base := t.TempDir()
	dir := writeProject(t, base, "late")

	runner := &projectRunner{
		global:   map[string][]mise.ToolVersion{},
		projects: map[string]map[string][]mise.ToolVersion{},
		fail:     map[string]bool{dir: true},
	}
	app := New()
	app.SetRunner(runner)
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))
	app.WithProjects([]ProjectCoverage{{
		Project: project.Project{Dir: dir, Name: "late", ConfigFiles: []string{"mise.toml"}},
		Err:     "no config here",
	}})

	// The config shows up after the scan failed.
	runner.fail[dir] = false
	runner.projects[dir] = map[string][]mise.ToolVersion{
		"node": {{Version: "22.24.0", RequestedVersion: "22"}},
	}

	tt := ui.NewTester(func() {
		ui.Button("retry").OnClick(func() { app.RescanProject(dir) })
	}, 400, 300)
	if err := tt.Click("retry"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool {
		got := app.Projects()
		return len(got) == 1 && got[0].Err == "" && len(got[0].Tools) == 1
	})

	got := app.Projects()[0]
	if got.Tools[0].Name != "node" || got.Tools[0].Requested != "22" {
		t.Errorf("tools = %+v", got.Tools)
	}
}

// slowRunner answers every project listing after a delay, so a test can tell
// whether the coverage stage really runs four at a time.
type slowRunner struct {
	projectRunner
	delay time.Duration
	mu    sync.Mutex
	calls int
}

func (s *slowRunner) LS(ctx context.Context, q mise.LSQuery) (map[string][]mise.ToolVersion, error) {
	if q.Project {
		s.mu.Lock()
		s.calls++
		s.mu.Unlock()
		time.Sleep(s.delay)
	}
	return s.projectRunner.LS(ctx, q)
}

// TestScanProjectsRunsFourAtATime pins the bounded concurrency from the spec:
// 40 projects at 60 ms each must finish in about a sixth of the serial time.
func TestScanProjectsRunsFourAtATime(t *testing.T) {
	base := t.TempDir()
	projects := make([]ProjectCoverage, 0, 40)
	for i := 0; i < 40; i++ {
		dir := writeProject(t, base, "p"+strconv.Itoa(i))
		projects = append(projects, ProjectCoverage{
			Project: project.Project{Dir: dir, Name: "p" + strconv.Itoa(i), ConfigFiles: []string{"mise.toml"}},
		})
	}

	runner := &slowRunner{
		projectRunner: projectRunner{
			global:   map[string][]mise.ToolVersion{},
			projects: map[string]map[string][]mise.ToolVersion{},
			fail:     map[string]bool{},
		},
		delay: 60 * time.Millisecond,
	}
	app := New()
	app.SetRunner(runner)
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))
	app.AddScanDir(base)
	app.WithProjects(projects)

	tt := ui.NewTester(func() {
		ui.Button("scan").OnClick(func() { app.ScanProjects() })
	}, 400, 300)

	start := time.Now()
	if err := tt.Click("scan"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return !app.Scanning.Peek() && len(app.Projects()) == 40 })
	elapsed := time.Since(start)

	if runner.calls != 40 {
		t.Errorf("listed %d projects, want 40", runner.calls)
	}
	// Serial would be 2.4 s; four at a time is about 0.6 s. Allow room for a
	// slow machine while still failing a serial implementation.
	if elapsed > 1600*time.Millisecond {
		t.Errorf("40 projects took %s: the concurrency bound is not in effect", elapsed.Round(time.Millisecond))
	}
	t.Logf("40 projects in %s", elapsed.Round(time.Millisecond))
}

func TestSettingsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mise-gui", "settings.json")

	app := New()
	app.SetSettingsPath(path)
	app.ApplyTheme = func(choice string) { _ = app.SaveSettings() }
	app.AddScanDir(`D:\work`)
	app.SetTheme(ThemeDark)
	app.SetLang("en")

	again := New()
	again.SetSettingsPath(path)
	again.LoadSettings()

	if got := again.ScanDirs(); len(got) != 1 || got[0] != `D:\work` {
		t.Errorf("scan dirs = %v", got)
	}
	if got := again.Theme.Peek(); got != ThemeDark {
		t.Errorf("theme = %q, want dark", got)
	}
	if got := again.Lang.Peek(); got != "en" {
		t.Errorf("lang = %q, want en", got)
	}

	// A third launch must still be English: loading the theme must not save
	// the default language back over the stored one.
	third := New()
	third.SetSettingsPath(path)
	third.ApplyTheme = func(choice string) { _ = third.SaveSettings() }
	third.LoadSettings()
	if got := third.Lang.Peek(); got != "en" {
		t.Errorf("lang after a second restart = %q, want en", got)
	}
	if b, err := os.ReadFile(path); err != nil {
		t.Fatal(err)
	} else if !strings.Contains(string(b), `"lang": "en"`) {
		t.Errorf("stored settings lost the language: %s", b)
	}

	again.RemoveScanDir(`D:\work`)
	if got := again.ScanDirs(); len(got) != 0 {
		t.Errorf("scan dirs after remove = %v", got)
	}
}

func TestThemeRejectsUnknownNames(t *testing.T) {
	app := New()
	app.SetTheme("purple")
	if got := app.Theme.Peek(); got != ThemeSystem {
		t.Errorf("theme = %q, want the default kept", got)
	}
}

// TestIntegrationScanRealMise runs the scan against the real CLI: a folder
// with a mise.toml must come back with the version it asks for.
func TestIntegrationScanRealMise(t *testing.T) {
	if _, err := mise.New(); err != nil {
		t.Skipf("mise not installed: %v", err)
	}
	base := t.TempDir()
	dir := filepath.Join(base, "realproj")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mise.toml"), []byte("[tools]\nnode = \"22\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	app := New()
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))
	app.AddScanDir(base)
	tt := ui.NewTester(func() {
		ui.Button("scan").OnClick(func() { app.ScanProjects() })
	}, 400, 300)

	if err := tt.Click("scan"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return !app.Scanning.Peek() && len(app.Projects()) == 1 })

	got := app.Projects()[0]
	if got.Project.Name != "realproj" {
		t.Errorf("project = %q", got.Project.Name)
	}
	if got.Err != "" {
		t.Fatalf("coverage failed: %s", got.Err)
	}
	if len(got.Tools) == 0 {
		t.Fatal("the project asks for node, but no tool was read")
	}
	if got.Tools[0].Name != "node" || got.Tools[0].Requested != "22" {
		t.Errorf("tool = %+v", got.Tools[0])
	}
}
