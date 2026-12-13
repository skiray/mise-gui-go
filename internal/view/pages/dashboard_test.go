package pages

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/project"
	"mise-gui-go/internal/store"
	"mise-gui-go/internal/sysinfo"
)

// stubRunner answers the dry run a staged action makes, so the confirm bar can
// be exercised on the dashboard without a real mise.
type stubRunner struct{}

func (stubRunner) Version(context.Context) (string, error) { return "2026.12.6", nil }

func (stubRunner) LS(context.Context, mise.LSQuery) (map[string][]mise.ToolVersion, error) {
	return map[string][]mise.ToolVersion{}, nil
}

func (stubRunner) Outdated(context.Context, bool, bool) (map[string]mise.OutdatedInfo, error) {
	return map[string]mise.OutdatedInfo{}, nil
}

func (stubRunner) RemoteVersions(context.Context, string, bool) ([]mise.RemoteVersion, error) {
	return nil, nil
}

func (stubRunner) Run(context.Context, mise.RunOptions, ...string) (*mise.Result, error) {
	return &mise.Result{Stdout: []string{"nothing to upgrade"}}, nil
}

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
	tt := ui.NewTester(func() { Settings(app); ClearHistoryDialog(app) }, 900, 1200)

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
	// The clear asks for confirmation first.
	if !tt.HasText("确认清空") {
		t.Fatalf("no confirmation dialog; texts: %v", tt.Texts())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("安装 node@22") {
		t.Fatal("canceling the dialog still cleared the history")
	}
	if err := tt.Click("清空历史"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("确认清空"); err != nil {
		t.Fatal(err)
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

// TestDashboardUpgradeAllConfirmsOnTheDashboard keeps the staged action on the
// page whose button staged it: "全部升级" must surface a confirm bar here, not
// only after the user happens to navigate to the tools or projects page.
func TestDashboardUpgradeAllConfirmsOnTheDashboard(t *testing.T) {
	app := store.New()
	app.SetSettingsPath(t.TempDir() + `/settings.json`)
	app.SetRunner(stubRunner{})
	app.Loaded.Set(true)
	app.OutdatedCount.Set(2)

	tt := ui.NewTester(func() { Dashboard(app) }, 1100, 1100)
	if err := tt.Click("全部升级"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && app.Previewing.Peek() {
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	tt.Frame()

	if got := app.ActionLabel.Peek(); got != "全部升级" {
		t.Errorf("label = %q, want 全部升级 without an EXTRA-arguments suffix", got)
	}
	for _, want := range []string{"mise upgrade --inactive", "确认执行", "取消"} {
		if !tt.HasText(want) {
			t.Errorf("after staging, the dashboard lacks %q; texts: %v", want, tt.Texts())
		}
	}
}

// TestConfigListDropsNotCreatedBadgeAfterFirstSave keeps the badge honest: a
// file the first save created must not stay marked 未创建.
func TestConfigListDropsNotCreatedBadgeAfterFirstSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", path)
	t.Setenv("XDG_CONFIG_HOME", dir) // the app checks this first when the file env is unset

	app := store.New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	tt := ui.NewTester(func() { Config(app) }, 1100, 800)

	badge := app.T("config.notCreated")
	if !tt.HasText(badge) {
		t.Fatalf("setup: %q missing; texts: %v", badge, tt.Texts())
	}
	if err := tt.Click(app.T("config.global")); err != nil {
		t.Fatal(err)
	}
	st := app.Editor()
	if st == nil {
		t.Fatal("setup: no editor after opening the global config")
	}
	st.Buffer.Edit(editor.Edit{Start: 0, End: 0, Text: "[tools]\n"})
	if err := app.PreviewSave(); err != nil {
		t.Fatal(err)
	}
	if err := app.ConfirmSave(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("setup: the file was not created: %v", err)
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	if tt.HasText(badge) {
		t.Errorf("the config file now exists but the list still marks it %q", badge)
	}
}
