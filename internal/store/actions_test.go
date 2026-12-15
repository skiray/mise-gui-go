package store

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/project"
)

// newTestApp returns an app whose settings and history live in a temporary
// directory, so running an action in a test never writes the user's real
// %APPDATA%\mise-gui files.
func newTestApp(t *testing.T) *App {
	t.Helper()
	app := New()
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))
	return app
}

// fakeRunner stands in for mise so the write flow can be tested without
// downloads: it records the commands and replays canned versions and output.
type fakeRunner struct {
	remote   []mise.RemoteVersion
	stream   []string
	result   *mise.Result
	err      error
	calls    [][]string
	lsResult map[string][]mise.ToolVersion
	// prunable answers `ls --prunable`.
	prunable []string
}

func (f *fakeRunner) Version(context.Context) (string, error) { return "2026.12.6", nil }

func (f *fakeRunner) LS(context.Context, mise.LSQuery) (map[string][]mise.ToolVersion, error) {
	if f.lsResult == nil {
		return map[string][]mise.ToolVersion{}, nil
	}
	return f.lsResult, nil
}

func (f *fakeRunner) Outdated(context.Context, bool, bool) (map[string]mise.OutdatedInfo, error) {
	return map[string]mise.OutdatedInfo{}, nil
}

func (f *fakeRunner) RemoteVersions(context.Context, string, bool) ([]mise.RemoteVersion, error) {
	return f.remote, nil
}

func (f *fakeRunner) Run(_ context.Context, opts mise.RunOptions, args ...string) (*mise.Result, error) {
	f.calls = append(f.calls, args)
	if len(args) > 1 && args[0] == "ls" && args[1] == "--prunable" {
		return &mise.Result{Stdout: f.prunable}, nil
	}
	for _, line := range f.stream {
		if opts.OnStdout != nil {
			opts.OnStdout(line)
		}
	}
	res := f.result
	if res == nil {
		res = &mise.Result{Stdout: []string{"22.24.0 would be installed"}}
	}
	return res, f.err
}

// TestPrepareUpgradeStagesCommands checks the three upgrade paths and the
// prune command, without running anything.
func TestPrepareUpgradeStagesCommands(t *testing.T) {
	app := New()
	app.SetRunner(&fakeRunner{})
	tt := ui.NewTester(func() {
		ui.Button("tool").OnClick(func() { app.PrepareUpgrade("node", false) })
		ui.Button("bump").OnClick(func() { app.PrepareUpgrade("node", true) })
		ui.Button("all").OnClick(func() { app.PrepareUpgrade("", false) })
		ui.Button("prune").OnClick(func() { app.PreparePrune() })
	}, 400, 300)

	cases := []struct{ button, command string }{
		{"tool", "mise upgrade node --inactive"},
		{"bump", "mise upgrade node --inactive --bump"},
		{"all", "mise upgrade --inactive"},
		{"prune", "mise prune --tools"},
	}
	for _, c := range cases {
		if err := tt.Click(c.button); err != nil {
			t.Fatalf("click %s: %v", c.button, err)
		}
		if got := app.Command.Peek(); got != c.command {
			t.Errorf("%s: command = %q, want %q", c.button, got, c.command)
		}
	}
}

// TestLoadPrunableFillsThePanel checks the prune preview, including the empty
// case, which mise answers with no output at all.
func TestLoadPrunableFillsThePanel(t *testing.T) {
	app := New()
	fake := &fakeRunner{prunable: []string{"node@20.11.1", "python@3.11.0"}}
	app.SetRunner(fake)

	tt := ui.NewTester(func() {
		ui.Button("load").OnClick(func() { app.LoadPrunable() })
	}, 400, 300)
	if err := tt.Click("load"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool {
		got := app.PruneList.Peek()
		return got != "" && got != "正在预览…" && got != app.T("tools.previewing")
	})
	if got := app.PruneList.Peek(); !strings.Contains(got, "node@20.11.1") {
		t.Errorf("prunable list = %q", got)
	}

	// Nothing to prune: mise prints nothing, so the panel says so.
	empty := New()
	empty.SetRunner(&fakeRunner{})
	tt2 := ui.NewTester(func() {
		ui.Button("load").OnClick(func() { empty.LoadPrunable() })
	}, 400, 300)
	if err := tt2.Click("load"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt2, func() bool { return empty.PruneList.Peek() == empty.T("notice.pruneNone") })
}

// waitFor runs frames until cond holds, so a test never sleeps on a goroutine.
func waitFor(t *testing.T, tt *ui.Tester, cond func() bool) {
	t.Helper()
	// Real-mise acceptance tests run beside other packages; a loaded machine
	// can take longer than the old 3 s without meaning failure.
	waitForWithin(t, tt, 10*time.Second, cond)
}

// waitForWithin is waitFor with an explicit limit. The real-mise tests use a
// longer one: on macOS each mise call may do a version check before answering.
func waitForWithin(t *testing.T, tt *ui.Tester, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	t.Fatal("condition not reached in time")
}

func TestLoadRemoteAndPreviewInstall(t *testing.T) {
	app := New()
	fake := &fakeRunner{remote: []mise.RemoteVersion{{Version: "22.24.0"}, {Version: "20.11.1"}}}
	app.SetRunner(fake)

	tt := ui.NewTester(func() {
		ui.Button("load").OnClick(func() { app.LoadRemote("node") })
		ui.Button("preview").OnClick(func() { app.PreviewInstall("node", "22.24.0") })
	}, 400, 300)

	if err := tt.Click("load"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return len(app.Remote()) == 2 })
	if got := app.RemoteTools.Peek(); got != "node" {
		t.Errorf("remote tool = %q, want node", got)
	}

	if err := tt.Click("preview"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Preview.Peek() != "" && app.Preview.Peek() != "正在预览…" })
	if app.Previewing.Peek() {
		t.Error("preview still marked as running after it finished")
	}
	if got := app.Command.Peek(); got != "mise install node@22.24.0" {
		t.Errorf("command = %q", got)
	}
	if !strings.Contains(app.Preview.Peek(), "would be installed") {
		t.Errorf("preview = %q", app.Preview.Peek())
	}
	// The dry-run is what mise was asked for, not a bare install.
	last := fake.calls[len(fake.calls)-1]
	if want := []string{"install", "node@22.24.0", "--dry-run"}; !sameArgs(last, want) {
		t.Errorf("args = %v, want %v", last, want)
	}
}

func TestClearActionDropsPickedVersion(t *testing.T) {
	app := New()
	app.SetRunner(&fakeRunner{})
	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() { app.PreviewInstall("node", "22.24.0") })
		ui.Button("clear").OnClick(func() { app.ClearAction() })
	}, 400, 300)
	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if got := app.Pick.Peek(); got != "22.24.0" {
		t.Fatalf("Pick = %q, want 22.24.0", got)
	}
	if err := tt.Click("clear"); err != nil {
		t.Fatal(err)
	}
	if app.Pick.Peek() != "" || app.ActionLabel.Peek() != "" {
		t.Fatalf("ClearAction left Pick=%q label=%q", app.Pick.Peek(), app.ActionLabel.Peek())
	}
}

func TestRunInstallStreamsAndReloads(t *testing.T) {
	app := newTestApp(t)
	fake := &fakeRunner{
		stream: []string{"downloading node", "extracting", "done"},
		lsResult: map[string][]mise.ToolVersion{
			"node": {{Version: "22.24.0", Installed: true}},
		},
	}
	app.SetRunner(fake)

	tt := ui.NewTester(func() {
		ui.Button("install").OnClick(func() {
			app.PreviewInstall("node", "22.24.0")
			app.RunPrepared()
		})
	}, 400, 300)

	if err := tt.Click("install"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && len(app.Log()) == 3 && len(app.Tools()) == 1 })

	lines := app.Log()
	if lines[2] != "done" {
		t.Errorf("log = %v", lines)
	}
	if got := app.Notice.Peek(); !strings.Contains(got, "已安装") {
		t.Errorf("notice = %q", got)
	}
	// A real install ran, not only the preview.
	want := []string{"install", "node@22.24.0"}
	if !sawCall(fake.calls, want) {
		t.Errorf("no install call in %v", fake.calls)
	}
	// A finished install refreshes the listing.
	if tool, ok := app.Tool("node"); !ok || tool.InstalledCount() != 1 {
		t.Errorf("tools after install = %+v", app.Tools())
	}
	// The history entry keeps the command and output for the detail dialog.
	entries := app.History()
	if len(entries) != 1 {
		t.Fatalf("history = %d entries, want 1", len(entries))
	}
	if entries[0].Command != "mise install node@22.24.0" {
		t.Errorf("history command = %q", entries[0].Command)
	}
	if !strings.Contains(entries[0].Stdout, "would be installed") {
		t.Errorf("history stdout = %q", entries[0].Stdout)
	}
	if !entries[0].OK {
		t.Error("history marked a successful install as failed")
	}
	if entries[0].Level != "success" {
		t.Errorf("history level = %q", entries[0].Level)
	}
	if entries[0].ExitCode == nil || *entries[0].ExitCode != 0 {
		t.Errorf("history exit code = %v", entries[0].ExitCode)
	}
	if entries[0].DurationMs < 0 {
		t.Errorf("history duration = %d", entries[0].DurationMs)
	}
	if entries[0].StdoutSnippet == "" {
		t.Error("history stdout snippet is empty")
	}
}

func TestRunInstallReportsFailure(t *testing.T) {
	app := newTestApp(t)
	app.SetRunner(&fakeRunner{err: &mise.MiseError{Args: []string{"install"}, Stderr: "network unreachable", ExitCode: 1}})

	tt := ui.NewTester(func() {
		ui.Button("install").OnClick(func() {
			app.PreviewInstall("node", "22.24.0")
			app.RunPrepared()
		})
	}, 400, 300)

	if err := tt.Click("install"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && app.ActionError.Peek() != "" })
	if got := app.ActionError.Peek(); !strings.Contains(got, "network unreachable") {
		t.Errorf("error = %q, want mise's stderr", got)
	}
}

// blockingRunner stalls a real install until the context is canceled, so the
// cancel path can be tested without a download.
type blockingRunner struct {
	fakeRunner
	started chan struct{}
	once    sync.Once
}

func (b *blockingRunner) Run(ctx context.Context, opts mise.RunOptions, args ...string) (*mise.Result, error) {
	if len(args) > 0 && args[len(args)-1] == "--dry-run" {
		return &mise.Result{Stdout: []string{"dry run"}}, nil
	}
	b.once.Do(func() { close(b.started) })
	<-ctx.Done()
	return &mise.Result{}, ctx.Err()
}

func TestCancelStopsRunningAction(t *testing.T) {
	app := newTestApp(t)
	runner := &blockingRunner{started: make(chan struct{})}
	app.SetRunner(runner)

	tt := ui.NewTester(func() {
		ui.Button("install").OnClick(func() {
			app.PreviewInstall("node", "22.24.0")
			app.RunPrepared()
		})
		ui.Button("stop").OnClick(func() { app.Cancel() })
	}, 400, 300)

	if err := tt.Click("install"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() != "" })
	<-runner.started

	if err := tt.Click("stop"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" })
	if got := app.ActionError.Peek(); !strings.Contains(got, "cancel") {
		t.Errorf("error = %q, want a canceled message", got)
	}
}

func TestPrepareTrustStagesAndRescans(t *testing.T) {
	app := newTestApp(t)
	fake := &fakeRunner{}
	app.SetRunner(fake)
	app.WithProjects([]ProjectCoverage{{
		Project: project.Project{Dir: `C:\work\proj`, Name: "proj", ConfigFiles: []string{"mise.toml"}},
	}})

	tt := ui.NewTester(func() {
		ui.Button("trust").OnClick(func() {
			app.PrepareTrust(`C:\work\proj`, `C:\work\proj\mise.toml`)
		})
		ui.Button("run").OnClick(func() { app.RunPrepared() })
	}, 400, 300)

	if err := tt.Click("trust"); err != nil {
		t.Fatal(err)
	}
	if got := app.Command.Peek(); !strings.Contains(got, "mise trust -y") {
		t.Errorf("command = %q, want a trust command", got)
	}
	if err := tt.Click("run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && fake.calls != nil })
	if !sawCall(fake.calls, []string{"trust", "-y", `C:\work\proj\mise.toml`}) {
		t.Errorf("calls = %v, want a trust call", fake.calls)
	}
}

func TestHistoryLabelsCoverUpgradeAndPrune(t *testing.T) {
	app := New()
	if got := app.HistoryLabel(HistoryEntry{Kind: "upgrade", Spec: "node"}); !strings.Contains(got, "升级") {
		t.Errorf("upgrade label = %q", got)
	}
	if got := app.HistoryLabel(HistoryEntry{Kind: "upgrade"}); !strings.Contains(got, "全部升级") {
		t.Errorf("upgrade-all label = %q", got)
	}
	if got := app.HistoryLabel(HistoryEntry{Kind: "prune"}); !strings.Contains(got, "清理") {
		t.Errorf("prune label = %q", got)
	}
}

func TestPrepareMiseUpdateStagesSelfUpdate(t *testing.T) {
	app := New()
	app.SetRunner(&fakeRunner{})
	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() { app.PrepareMiseUpdate() })
	}, 400, 300)
	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if got := app.Command.Peek(); got != "mise self-update --yes" {
		t.Errorf("command = %q", got)
	}
}

func TestPrepareUninstallToolStagesAllAndConfigRemoval(t *testing.T) {
	app := newTestApp(t)
	fake := &fakeRunner{}
	app.SetRunner(fake)
	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() { app.PrepareUninstallTool("node") })
		ui.Button("run").OnClick(func() { app.RunPrepared() })
	}, 400, 300)
	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if got := app.Command.Peek(); got != "mise uninstall --all -y node" {
		t.Errorf("command = %q", got)
	}
	if after := app.StagedAfter.Peek(); after != "mise use --global --remove node" {
		t.Errorf("after = %q", after)
	}
	if err := tt.Click("run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && fake.calls != nil })
	if !sawCall(fake.calls, []string{"uninstall", "--all", "-y", "node"}) {
		t.Errorf("calls = %v", fake.calls)
	}
	if !sawCall(fake.calls, []string{"use", "--global", "--remove", "node"}) {
		t.Errorf("calls = %v", fake.calls)
	}
}

func TestAppUpdateDisabledIsReported(t *testing.T) {
	app := New()
	if app.AppUpdatesEnabled() {
		t.Skip("test build has updates enabled")
	}
	tt := ui.NewTester(func() {
		ui.Button("check").OnClick(func() { app.CheckAppUpdate() })
	}, 400, 300)
	if err := tt.Click("check"); err != nil {
		t.Fatal(err)
	}
	if app.AppUpdateError.Peek() == "" {
		t.Fatal("disabled updater did not report an error")
	}
}

func TestRunFailureHintsBuildTools(t *testing.T) {
	app := newTestApp(t)
	fake := &fakeRunner{
		result: &mise.Result{Stderr: []string{"Failed to compile Redis. `cc` not found on PATH"}},
		err:    &mise.MiseError{Args: []string{"install", "redis@8.6.2"}, Stderr: "build failed", ExitCode: 1},
	}
	app.SetRunner(fake)
	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() { app.PreviewInstall("redis", "8.6.2") })
		ui.Button("run").OnClick(func() { app.RunPrepared() })
	}, 400, 300)
	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return !app.Previewing.Peek() })
	if err := tt.Click("run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && app.ActionError.Peek() != "" })
	if !strings.Contains(app.ActionError.Peek(), "C 编译器") {
		t.Errorf("error lacks build-tools hint: %q", app.ActionError.Peek())
	}
}

func TestPrepareUseGlobalStagesCommand(t *testing.T) {
	app := New()
	fake := &fakeRunner{}
	app.SetRunner(fake)

	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() { app.PrepareUseGlobal("node", "22.24.0") })
		ui.Button("clear").OnClick(func() { app.ClearAction() })
	}, 400, 300)

	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if got := app.Command.Peek(); got != "mise use --global node@22.24.0" {
		t.Errorf("command = %q", got)
	}
	if got := app.ActionLabel.Peek(); !strings.Contains(got, "设为全局") {
		t.Errorf("label = %q", got)
	}
	// ClearAction drops it without running anything.
	if err := tt.Click("clear"); err != nil {
		t.Fatal(err)
	}
	if app.Command.Peek() != "" || app.ActionLabel.Peek() != "" {
		t.Error("ClearAction left the action staged")
	}
}

func TestRunPreparedUninstallAlsoUnuses(t *testing.T) {
	app := newTestApp(t)
	fake := &fakeRunner{}
	app.SetRunner(fake)

	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() {
			app.PrepareUninstall("node", "22.24.0", "22", `C:\work\proj\mise.toml`, true)
		})
		ui.Button("run").OnClick(func() { app.RunPrepared() })
	}, 400, 300)

	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && len(app.Log()) == 0 && fake.calls != nil })
	if !sawCall(fake.calls, []string{"uninstall", "-y", "node@22.24.0"}) {
		t.Errorf("calls = %v, want an uninstall", fake.calls)
	}
	if !sawCall(fake.calls, []string{"unuse", "-y", "--no-prune", "--path", `C:\work\proj\mise.toml`, "node@22"}) {
		t.Errorf("calls = %v, want the config removal too", fake.calls)
	}
	if got := app.Notice.Peek(); !strings.Contains(got, "从配置移除") {
		t.Errorf("notice = %q", got)
	}
}

// slowRemote lets one tool's version list arrive after another has already
// replaced it, which is the race a request id must lose.
type slowRemote struct {
	fakeRunner
	release map[string]chan struct{}
}

func (s *slowRemote) RemoteVersions(_ context.Context, tool string, _ bool) ([]mise.RemoteVersion, error) {
	if ch := s.release[tool]; ch != nil {
		<-ch
	}
	return []mise.RemoteVersion{{Version: tool + "-1.0.0"}}, nil
}

func TestStaleRemoteResultDoesNotReplaceCurrentTool(t *testing.T) {
	app := New()
	runner := &slowRemote{
		release: map[string]chan struct{}{
			"node":   make(chan struct{}),
			"python": make(chan struct{}),
		},
	}
	app.SetRunner(runner)

	tt := ui.NewTester(func() {
		ui.Button("node").OnClick(func() { app.LoadRemote("node") })
		ui.Button("python").OnClick(func() { app.LoadRemote("python") })
	}, 400, 300)

	if err := tt.Click("node"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("python"); err != nil {
		t.Fatal(err)
	}
	// The newer request answers first; the older node answer arrives after.
	close(runner.release["python"])
	waitFor(t, tt, func() bool { return len(app.Remote()) == 1 && app.Remote()[0].Version == "python-1.0.0" })
	close(runner.release["node"])
	time.Sleep(100 * time.Millisecond)
	tt.Frame()
	if got := app.Remote(); len(got) != 1 || got[0].Version != "python-1.0.0" {
		t.Fatalf("stale node result replaced the python list: %+v", got)
	}
}

func sameArgs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// sawCall reports whether args ran at all.
func sawCall(calls [][]string, args []string) bool {
	for _, c := range calls {
		if sameArgs(c, args) {
			return true
		}
	}
	return false
}

// TestActionErrorSurvivesARefresh pins why action failures have a signal of
// their own: the dashboard's background reads must not wipe what a failed
// install said after five seconds.
func TestActionErrorSurvivesARefresh(t *testing.T) {
	app := newTestApp(t)
	app.SetRunner(&failingRunner{})
	app.Page.Set(PageDashboard)

	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() { app.PrepareUseGlobal("node", "99") })
		ui.Button("run").OnClick(func() { app.RunPrepared() })
		// What the five-second ticker does, from a handler's context.
		ui.Button("tick").OnClick(func() { app.AutoRefresh() })
	}, 400, 300)
	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && app.ActionError.Peek() != "" })

	// What the five-second poll does: read again, successfully.
	if err := tt.Click("tick"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.CheckedAt.Peek() != "" })
	if got := app.ActionError.Peek(); got == "" {
		t.Fatal("a successful read wiped the failed action's error")
	}
	if got := app.Error.Peek(); got != "" {
		t.Errorf("a successful read set a read error: %q", got)
	}
}

// slowVersion stalls the read briefly, so the quiet poll can be caught in
// flight.
type slowVersion struct{ fakeRunner }

func (s *slowVersion) Version(ctx context.Context) (string, error) {
	select {
	case <-time.After(80 * time.Millisecond):
	case <-ctx.Done():
	}
	return "2026.12.6", nil
}

// TestQuietRefreshDoesNotFlashLoading keeps the background poll from lighting
// the header's 刷新中 state every five seconds.
func TestQuietRefreshDoesNotFlashLoading(t *testing.T) {
	app := newTestApp(t)
	app.SetRunner(&slowVersion{})
	app.Page.Set(PageDashboard)
	tt := ui.NewTester(func() {
		ui.Button("tick").OnClick(func() { app.AutoRefresh() })
	}, 400, 300)

	if err := tt.Click("tick"); err != nil {
		t.Fatal(err)
	}
	if app.Loading.Peek() {
		t.Error("a background poll lit the header's refreshing state")
	}
	waitFor(t, tt, func() bool { return app.CheckedAt.Peek() != "" })
	if app.Loading.Peek() {
		t.Error("the loading state stuck after a background poll")
	}
}

// TestActionErrorShowsMiseErrorLine pins what the banner reports for a real
// mise failure: the WARN lines it prints before the error (a locked cache dir,
// a failed purgatory cleanup) must not be the thing the user reads.
func TestActionErrorShowsMiseErrorLine(t *testing.T) {
	app := newTestApp(t)
	app.SetRunner(&fakeRunner{err: &mise.MiseError{
		Args: []string{"install", "golang@1.27.3"},
		Stderr: strings.Join([]string{
			"mise WARN tool purgatory cleanup failed: Access is denied. (os error 5)",
			"mise WARN failed to write cache file: C:/Users/x/AppData/Local/Temp/mise/go/remote_versions.msgpack.z",
			"mise ERROR Failed to install go@1.27.3: download failed: connection reset",
			"mise ERROR Version: 2026.12.6 windows-x64 (2026-12-09)",
		}, "\n"),
		ExitCode: 1,
	}})

	tt := ui.NewTester(func() {
		ui.Button("install").OnClick(func() {
			app.PreviewInstall("golang", "1.27.3")
			app.RunPrepared()
		})
	}, 400, 300)
	if err := tt.Click("install"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && app.ActionError.Peek() != "" })

	got := app.ActionError.Peek()
	if !strings.Contains(got, "download failed: connection reset") {
		t.Errorf("error = %q, want mise's own reason", got)
	}
	if strings.Contains(got, "purgatory") || strings.Contains(got, "cache file") {
		t.Errorf("error = %q, it should not lead with a warning", got)
	}
}
