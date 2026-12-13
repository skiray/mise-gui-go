package pages

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/project"
	"mise-gui-go/internal/store"
)

func seededProjects() []store.ProjectCoverage {
	return []store.ProjectCoverage{
		{
			Project: project.Project{Dir: `D:\work\alpha`, Name: "alpha", ConfigFiles: []string{"mise.toml"}},
			Tools: []store.ToolCoverage{
				{Name: "node", Version: "20.11.1", Requested: "20", Overrides: true},
				{Name: "java", Version: "21.0.13", Requested: "21", Overrides: false},
			},
		},
		{
			Project: project.Project{Dir: `D:\work\beta`, Name: "beta", ConfigFiles: []string{".tool-versions"}},
		},
		{
			Project: project.Project{Dir: `D:\work\gamma`, Name: "gamma"},
			Err:     "no config here",
		},
	}
}

func TestProjectsPageRendersCards(t *testing.T) {
	app := store.New()
	app.WithProjects(seededProjects())
	// Before AddScanDir: adding a root saves the settings file immediately.
	app.SetSettingsPath(t.TempDir() + `/settings.json`)
	app.AddScanDir(`D:\work`)

	tt := ui.NewTester(func() { Projects(app) }, 1100, 800)
	for _, want := range []string{"扫描目录", "alpha", "beta", "gamma", "node@20", "java@21", "1 个覆盖", "打开"} {
		if !tt.HasText(want) {
			t.Errorf("projects page does not show %q; texts: %v", want, tt.Texts())
		}
	}
	if !tt.HasText("no config here") {
		t.Error("the failed project's message is missing")
	}
	if !tt.HasText("没有声明任何工具") {
		t.Error("the empty project's hint is missing")
	}
}

func TestProjectsPageEmptyState(t *testing.T) {
	app := store.New()
	app.SetSettingsPath(t.TempDir() + `/settings.json`)
	tt := ui.NewTester(func() { Projects(app) }, 1100, 800)

	if !tt.HasText("还没有添加扫描目录") {
		t.Errorf("empty state missing; texts: %v", tt.Texts())
	}
}

func TestProjectsPageShowsProgress(t *testing.T) {
	app := store.New()
	app.SetSettingsPath(t.TempDir() + `/settings.json`)
	app.AddScanDir(`D:\work`)
	app.Scanning.Set(true)
	app.ScanDone.Set(3)
	app.ScanTotal.Set(9)

	tt := ui.NewTester(func() { Projects(app) }, 1100, 800)
	if !tt.HasText("正在读取项目… 3/9") {
		t.Errorf("progress missing; texts: %v", tt.Texts())
	}
	if !tt.HasText("取消") {
		t.Errorf("cancel button missing; texts: %v", tt.Texts())
	}
}

// TestProjectCardVersionPicker covers the card's "调整版本": it lists the
// installed versions of the project's tools and stages `use --path`.
func TestProjectCardVersionPicker(t *testing.T) {
	dir := `D:\work\web`
	app := store.New()
	app.SetSettingsPath(t.TempDir() + `/settings.json`)
	app.SetRunner(pageRunner{})
	app.SetTools([]store.Tool{
		{Name: "node", Versions: []mise.ToolVersion{
			{Version: "22.24.0", Installed: true},
			{Version: "20.11.1", Installed: true},
			{Version: "18.0.0", Installed: false},
		}},
	})
	app.WithProjects([]store.ProjectCoverage{{
		Project: project.Project{Dir: dir, Name: "web", ConfigFiles: []string{"mise.toml"}},
		Tools: []store.ToolCoverage{
			{Name: "node", Version: "20.11.1", Requested: "20", Overrides: true},
		},
	}})

	tt := ui.NewTester(func() { Projects(app) }, 1100, 900)
	if !tt.HasText("调整版本") {
		t.Fatalf("no version picker button; texts: %v", tt.Texts())
	}
	if err := tt.Click("调整版本"); err != nil {
		t.Fatalf("click 调整版本: %v", err)
	}
	if got := app.ProjectPanel.Peek(); got != dir {
		t.Fatalf("open panel = %q, want %q", got, dir)
	}
	tt.Frame()
	// Only installed versions are offered.
	if tt.HasText("18.0.0") {
		t.Errorf("a version that is not installed is offered; texts: %v", tt.Texts())
	}
	if err := tt.Click("22.24.0"); err != nil {
		t.Fatalf("click version: %v", err)
	}
	if got, want := app.Command.Peek(), "mise use --path "+dir+" node@22.24.0"; got != want {
		t.Errorf("command = %q, want %q", got, want)
	}
}

// TestProjectsPageSearch filters the cards by name or path.
func TestProjectsPageSearch(t *testing.T) {
	app := store.New()
	app.SetSettingsPath(t.TempDir() + `/settings.json`)
	app.WithProjects([]store.ProjectCoverage{
		{Project: project.Project{Dir: `D:\work\web-console`, Name: "web-console"}},
		{Project: project.Project{Dir: `D:\work\api-server`, Name: "api-server"}},
	})

	tt := ui.NewTester(func() { Projects(app) }, 1100, 900)
	if !tt.HasText("web-console") || !tt.HasText("api-server") {
		t.Fatalf("both projects should show; texts: %v", tt.Texts())
	}

	app.ProjectSearch.Set("api")
	tt.Frame()
	if tt.HasText("web-console") {
		t.Errorf("the search did not filter by name; texts: %v", tt.Texts())
	}
	if !tt.HasText("api-server") {
		t.Errorf("the matching project disappeared; texts: %v", tt.Texts())
	}

	app.ProjectSearch.Set("nothing-here")
	tt.Frame()
	if !tt.HasText("没有匹配的项目") {
		t.Errorf("no no-match hint; texts: %v", tt.Texts())
	}
}

// TestProjectsPageSortedByOverrides checks the card order: the project with
// the most overrides comes first, then names break ties.
func TestProjectsPageSortedByOverrides(t *testing.T) {
	app := store.New()
	app.SetSettingsPath(t.TempDir() + `/settings.json`)
	app.WithProjects([]store.ProjectCoverage{
		{Project: project.Project{Dir: `D:\z`, Name: "zeta"}},
		{Project: project.Project{Dir: `D:\a`, Name: "alpha"}, Tools: []store.ToolCoverage{
			{Name: "node", Version: "20", Requested: "20", Overrides: true},
		}},
		{Project: project.Project{Dir: `D:\b`, Name: "beta"}, Tools: []store.ToolCoverage{
			{Name: "node", Version: "20", Requested: "20", Overrides: true},
			{Name: "java", Version: "17", Requested: "17", Overrides: true},
		}},
		{Project: project.Project{Dir: `D:\g`, Name: "gamma"}, Tools: []store.ToolCoverage{
			{Name: "node", Version: "20", Requested: "20", Overrides: true},
		}},
	})

	got := filterProjects(app)
	var names []string
	for _, p := range got {
		names = append(names, p.Project.Name)
	}
	// beta (2) first; then alpha/gamma (1 each, alphabetical); zeta (0) last.
	want := []string{"beta", "alpha", "gamma", "zeta"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("order = %v, want %v", names, want)
		}
	}
}
