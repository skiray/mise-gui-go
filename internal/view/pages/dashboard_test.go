package pages

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/project"
	"mise-gui-go/internal/store"
	"mise-gui-go/internal/sysinfo"
)

// TestDashboardShowsRecentActivities checks the feed: status, the action label
// and, for a failure, mise's own words.
func TestDashboardShowsRecentActivities(t *testing.T) {
	app := store.New()
	app.Loaded.Set(true)
	app.MiseVersion.Set("2026.12.6")
	app.WithHistory([]store.HistoryEntry{
		{At: time.Now(), Kind: "install", Spec: "node@22.24.0", OK: true},
		{At: time.Now().Add(-90 * time.Minute), Kind: "uninstall", Spec: "java@17", OK: false, Err: "没了"},
	})

	tt := ui.NewTester(func() { Dashboard(app) }, 1100, 1100)
	for _, want := range []string{"最近活动", "查看全部", "成功 ·", "失败 ·", "安装 node@22.24.0", "卸载 java@17", "没了"} {
		if !tt.HasText(want) {
			t.Errorf("dashboard does not show %q; texts: %v", want, tt.Texts())
		}
	}
	// A recent row opens its detail dialog target, not just a dead row.
	if err := tt.Click("安装 node@22.24.0"); err != nil {
		t.Fatalf("click a recent activity: %v", err)
	}
	if got := app.HistoryDetail.Peek(); got == nil || got.Spec != "node@22.24.0" {
		t.Fatalf("history detail = %+v, want the node install", got)
	}
}

func TestDashboardWithoutHistory(t *testing.T) {
	app := store.New()
	app.Loaded.Set(true)
	tt := ui.NewTester(func() { Dashboard(app) }, 1100, 1100)

	if !tt.HasText("还没有操作记录") {
		t.Errorf("empty history hint missing; texts: %v", tt.Texts())
	}
}

// TestSettingsHistoryClear keeps the settings page's history card honest.
func TestSettingsHistoryClear(t *testing.T) {
	app := store.New()
	app.SetSettingsPath(t.TempDir() + `/settings.json`)
	app.WithHistory([]store.HistoryEntry{
		{At: time.Now(), Kind: "install", Spec: "node@22", OK: true},
	})
	tt := ui.NewTester(func() { Settings(app) }, 900, 1200)

	if !tt.HasText("共 1 条记录") {
		t.Fatalf("history count missing; texts: %v", tt.Texts())
	}
	if !tt.HasText("安装 node@22") {
		t.Fatalf("settings does not list the history entry; texts: %v", tt.Texts())
	}
	if err := tt.Click("安装 node@22"); err != nil {
		t.Fatalf("click a history row: %v", err)
	}
	if got := app.HistoryDetail.Peek(); got == nil || got.Spec != "node@22" {
		t.Fatalf("history detail = %+v, want the node install", got)
	}
	app.CloseHistoryDetail()
	if err := tt.Click("清空历史"); err != nil {
		t.Fatalf("click 清空历史: %v", err)
	}
	if !tt.HasText("还没有记录") {
		t.Errorf("after clearing the page still shows entries; texts: %v", tt.Texts())
	}
}

// TestDashboardProjectCard covers the 项目覆盖 metric: the number of projects
// that override, how many were scanned, and that the card opens the page.
func TestDashboardProjectCard(t *testing.T) {
	app := store.New()
	app.Loaded.Set(true)
	app.WithProjects([]store.ProjectCoverage{
		{Project: project.Project{Dir: `D:\a`, Name: "alpha"}, Tools: []store.ToolCoverage{
			{Name: "node", Version: "20.11.1", Requested: "20", Overrides: true},
		}},
		{Project: project.Project{Dir: `D:\b`, Name: "beta"}, Tools: []store.ToolCoverage{
			{Name: "node", Version: "22.24.0", Requested: "22"},
		}},
		{Project: project.Project{Dir: `D:\c`, Name: "gamma"}},
	})

	tt := ui.NewTester(func() { Dashboard(app) }, 1100, 1100)
	for _, want := range []string{"项目覆盖", "1 个项目", "已扫描 3 个项目"} {
		if !tt.HasText(want) {
			t.Errorf("dashboard does not show %q; texts: %v", want, tt.Texts())
		}
	}

	if err := tt.Click("1 个项目"); err != nil {
		t.Fatalf("click the project card: %v", err)
	}
	if got := app.Page.Peek(); got != store.PageProjects {
		t.Errorf("page = %q, want projects", got)
	}
}

// TestDashboardProjectCardWithoutScan keeps the empty case honest.
func TestDashboardProjectCardWithoutScan(t *testing.T) {
	app := store.New()
	app.Loaded.Set(true)
	tt := ui.NewTester(func() { Dashboard(app) }, 1100, 1100)
	if !tt.HasText("还没有扫描项目") {
		t.Errorf("the project card does not say nothing was scanned; texts: %v", tt.Texts())
	}
}

// TestDashboardShowsSystemCard checks the hero card reads the machine.
func TestDashboardShowsSystemCard(t *testing.T) {
	app := store.New()
	app.Loaded.Set(true)
	app.System.Set(sysinfo.Info{
		OSName: "Windows 11 Pro", Build: "26100", Arch: "amd64", CPU: "Test CPU",
		MemoryTotal: 32 << 30, MemoryAvailable: 16 << 30,
		DiskTotal: 512 << 30, DiskFree: 256 << 30,
	})

	tt := ui.NewTester(func() { Dashboard(app) }, 1100, 1100)
	for _, want := range []string{"当前系统", "Windows 11 Pro", "Build 26100", "架构 amd64", "Test CPU", "16 GB 可用 / 32 GB 总计", "256 GB 可用 / 512 GB 总计"} {
		if !tt.HasText(want) {
			t.Errorf("the system card does not show %q; texts: %v", want, tt.Texts())
		}
	}
}

// TestDashboardShowsDiskUsage checks the mise footprint chip in the hero card.
func TestDashboardShowsDiskUsage(t *testing.T) {
	app := store.New()
	app.Loaded.Set(true)
	app.DiskUsage.Set(3 * 1024 * 1024 * 1024)

	tt := ui.NewTester(func() { Dashboard(app) }, 1100, 1100)
	if !tt.HasText("mise 占用 3.0 GB") {
		t.Errorf("dashboard does not show the mise footprint; texts: %v", tt.Texts())
	}
}

// TestDashboardShowsMeasuring checks the placeholder before the walk finishes.
func TestDashboardShowsMeasuring(t *testing.T) {
	app := store.New()
	app.Loaded.Set(true)
	app.DiskBusy.Set(true)

	tt := ui.NewTester(func() { Dashboard(app) }, 1100, 1100)
	if !tt.HasText("计算中…") {
		t.Errorf("no measuring placeholder; texts: %v", tt.Texts())
	}
}
