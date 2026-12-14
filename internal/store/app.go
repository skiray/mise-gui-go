// Package store keeps the app's state and the reads that fill it.
//
// Pages read signals; only this package changes them. Reads run on a goroutine
// and post their result back to the main thread, as MyGo requires.
package store

import (
	"context"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"mise-gui-go/internal/mise"
)

// States of the first read.
const (
	PageDashboard = "dashboard"
	PageTools     = "tools"
	PageProjects  = "projects"
	PageConfig    = "config"
	PageSettings  = "settings"
)

// App is everything the window shows.
//
// The signals are grouped by the page or panel that owns them; the groups are
// embedded so app.Field selectors keep working across the store and the views.
type App struct {
	ViewState
	UpdatesState
	InstallState
	ConfigState
	ProjectState
	DiagnosticsState
	ActivityState

	// runner is what the store calls: mise.Client in the app, a fake in tests.
	runner Runner

	// tools is the listing behind Tools(). Signals cannot hold a slice, so a
	// revision counter tells bindings when to re-read it.
	mu    sync.Mutex
	tools []Tool
	rev   *ui.Signal[int]

	remote    []mise.RemoteVersion
	remoteRev *ui.Signal[int]
	log       []string
	logRev    *ui.Signal[int]

	pendingAction *pending
	// The command and the project scan are separate jobs: stopping one must
	// not clear the other's cancel function (they used to share one slot).
	cmdCancel  context.CancelFunc
	scanCancel context.CancelFunc
	cancelMu   sync.Mutex

	// Async answers (dry-run preview, remote version list, prunable list) are
	// tagged with a request id. A slower older request must not overwrite the
	// panel after the user has picked another tool or action.
	previewID atomic.Uint64
	remoteID  atomic.Uint64
	pruneID   atomic.Uint64
	newToolID atomic.Uint64
	diagID    atomic.Uint64

	// quietRefresh marks the background poll's read in flight, so two ticks
	// never read at once and a quiet read never overlaps itself.
	quietRefresh atomic.Bool

	newToolRemote []mise.RemoteVersion
	newToolRev    *ui.Signal[int]

	projects         []ProjectCoverage
	projectsRev      *ui.Signal[int]
	scanDirs         []string
	disabledScanDirs []string
	scanDirsRev      *ui.Signal[int]
	settingsPath     string
	miseOverride     string
	misePathRev      *ui.Signal[int]
	diskLoadedAt     time.Time

	history    []HistoryEntry
	historyRev *ui.Signal[int]

	editorState    *editor.State
	editorOriginal string
	editorPath     string
	editorMod      time.Time
	configRev      *ui.Signal[int]
	// configTargetsRev bumps when a write changes what exists on disk, so the
	// config page's file list re-checks its badges.
	configTargetsRev *ui.Signal[int]

	projectSig  string
	autoRefresh sync.Once
	appUpdate   *mygo.Update
}

// Runner is the part of mise the store needs, so a test can stand in for it.
type Runner interface {
	Version(ctx context.Context) (string, error)
	LS(ctx context.Context, q mise.LSQuery) (map[string][]mise.ToolVersion, error)
	Outdated(ctx context.Context, inactive, withBump bool) (map[string]mise.OutdatedInfo, error)
	RemoteVersions(ctx context.Context, tool string, prerelease bool) ([]mise.RemoteVersion, error)
	Run(ctx context.Context, opts mise.RunOptions, args ...string) (*mise.Result, error)
}

// SetRunner replaces the mise client, as tests do.
func (a *App) SetRunner(r Runner) { a.runner = r }

// Tool is one tool name with the versions mise listed for it.
type Tool struct {
	Name     string
	Versions []mise.ToolVersion
}

// InstalledCount counts the versions of the tool that are on disk.
func (t Tool) InstalledCount() int {
	n := 0
	for _, v := range t.Versions {
		if v.Installed {
			n++
		}
	}
	return n
}

// Active returns the version in effect, if any.
func (t Tool) Active() (mise.ToolVersion, bool) {
	for _, v := range t.Versions {
		if v.Active {
			return v, true
		}
	}
	return mise.ToolVersion{}, false
}

// BackendHint names what tells two records of the same version apart.
//
// `mise ls --json` has no backend field: when one tool name carries several
// installations of the same version (two backends providing it), the only
// distinguishing thing mise prints is the install directory, whose last
// segment is the backend's own name for it, as "temurin-21.0.5+11.0.LTS".
// It returns "" when a version is unique, so the UI shows nothing extra.
func (t Tool) BackendHint(v mise.ToolVersion) string {
	same := 0
	for _, other := range t.Versions {
		if other.Version == v.Version {
			same++
		}
	}
	if same < 2 {
		return ""
	}
	return lastPathSegment(v.InstallPath)
}

// lastPathSegment returns the last non-empty segment of a Windows or Unix path.
func lastPathSegment(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '\\' || p[i] == '/' {
			return p[i+1:]
		}
	}
	return p
}

// New returns an app in its first-run state.
func New() *App {
	return &App{
		ViewState:        newViewState(),
		UpdatesState:     newUpdatesState(),
		InstallState:     newInstallState(),
		ConfigState:      newConfigState(),
		ProjectState:     newProjectState(),
		DiagnosticsState: newDiagnosticsState(),
		ActivityState:    newActivityState(),

		misePathRev:      ui.NewSignal(0),
		configRev:        ui.NewSignal(0),
		configTargetsRev: ui.NewSignal(0),
		rev:              ui.NewSignal(0),
		remoteRev:        ui.NewSignal(0),
		logRev:           ui.NewSignal(0),
		projectsRev:      ui.NewSignal(0),
		scanDirsRev:      ui.NewSignal(0),
		historyRev:       ui.NewSignal(0),
		newToolRev:       ui.NewSignal(0),
	}
}

// WithTools returns an app already holding a listing, as a finished read
// leaves it. Tests and previews use it instead of running mise.
func WithTools(tools []Tool) *App {
	a := New()
	a.Loaded.Set(true)
	a.setTools(tools)
	count := 0
	total := 0
	for _, t := range tools {
		count++
		total += len(t.Versions)
	}
	a.ToolCount.Set(count)
	a.VersionCount.Set(total)
	return a
}

// SetTools replaces the listing on an existing app, as a read does. Tests use
// it when they need other state beside the tools.
func (a *App) SetTools(tools []Tool) {
	a.setTools(tools)
	count, total := 0, 0
	for _, t := range tools {
		count++
		total += len(t.Versions)
	}
	a.ToolCount.Set(count)
	a.VersionCount.Set(total)
	a.Loaded.Set(true)
}

// Tools returns the tools mise lists, sorted by name.
//
// It reads the revision signal, so a binding that calls it re-runs when a read
// replaces the listing.
func (a *App) Tools() []Tool {
	_ = a.rev.Get()
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]Tool(nil), a.tools...)
}

// Tool returns one tool by name.
func (a *App) Tool(name string) (Tool, bool) {
	for _, t := range a.Tools() {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

// Select changes the tool the detail pane shows, and returns it.
func (a *App) Select(name string) {
	a.Selected.Set(name)
}

// setTools replaces the listing. Main thread only, from apply.
func (a *App) setTools(tools []Tool) {
	a.mu.Lock()
	a.tools = tools
	a.mu.Unlock()
	a.rev.Set(a.rev.Peek() + 1)
	// Keep a valid selection: the first tool, or nothing when the list is empty.
	if cur := a.Selected.Peek(); cur != "" {
		if _, ok := a.Tool(cur); ok {
			return
		}
	}
	if len(tools) > 0 {
		a.Selected.Set(tools[0].Name)
	} else {
		a.Selected.Set("")
	}
}

// Load starts a read of mise's state. Call it from the main thread: the
// context is taken here and only posted to from the goroutine.
func (a *App) Load() { a.load(false) }

// load is Load, or the dashboard's background poll when quiet is set. A quiet
// read does not touch the loading state, so the header does not flash
// "刷新中…" every five seconds: the numbers simply move when they move.
func (a *App) load(quiet bool) {
	if a.Loading.Peek() {
		return
	}
	if quiet && !a.quietRefresh.CompareAndSwap(false, true) {
		return
	}
	c := ui.Current()
	runner, err := a.run()
	if err != nil {
		if quiet {
			a.quietRefresh.Store(false)
		}
		c.Post(func() {
			a.Error.Set(a.T("notice.notFound"))
			a.MiseMissing.Set(true)
			a.Loaded.Set(true)
		})
		return
	}
	c.Post(func() { a.MiseMissing.Set(false) })
	if !quiet {
		// Post rather than Set: the view may still be building when Load is
		// called from its body, and a signal write belongs after the frame.
		c.Post(func() {
			a.Loading.Set(true)
			a.Copied.Set(false)
		})
	}

	go func() {
		if quiet {
			defer a.quietRefresh.Store(false)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()

		snapshot := a.read(ctx, runner)
		c.Post(func() {
			a.apply(snapshot)
			if !quiet {
				a.Loading.Set(false)
			}
		})
	}()
}

// run returns the mise client, locating it on first use. Main thread only.
func (a *App) run() (Runner, error) {
	if a.runner != nil {
		return a.runner, nil
	}
	// A pinned path wins over detection: it is what the settings page shows.
	if c := a.pinnedClient(); c != nil {
		a.runner = c
		return c, nil
	}
	found, err := mise.New()
	if err != nil {
		return nil, err
	}
	a.runner = found
	return found, nil
}

// snapshot is what one read found, carried back to the main thread.
type snapshot struct {
	path      string
	version   string
	tools     []Tool
	toolCount int
	versions  int
	outdated  int
	err       string
	checkedAt string
}

// read runs the mise commands. It runs on a goroutine and touches no signal.
func (a *App) read(ctx context.Context, client Runner) snapshot {
	var snap snapshot
	snap.checkedAt = time.Now().Format("15:04:05")
	if c, ok := client.(*mise.Client); ok {
		snap.path = c.Path
	}

	version, err := client.Version(ctx)
	if err != nil {
		snap.err = errText(err)
		return snap
	}
	snap.version = version

	tools, err := client.LS(ctx, mise.LSQuery{})
	if err != nil {
		snap.err = errText(err)
		return snap
	}
	for _, versions := range tools {
		snap.toolCount++
		snap.versions += len(versions)
	}
	snap.tools = groupTools(tools)

	outdated, err := client.Outdated(ctx, true, false)
	if err != nil {
		// A tool list without the outdated count is still useful: keep going
		// and let the metric show zero rather than blanking the dashboard.
		snap.err = errText(err)
	} else {
		snap.outdated = len(outdated)
	}
	return snap
}

// groupTools turns the listing mise prints into sorted rows.
func groupTools(byName map[string][]mise.ToolVersion) []Tool {
	out := make([]Tool, 0, len(byName))
	for name, versions := range byName {
		if name == "" {
			continue // a single-tool listing is filed under ""
		}
		out = append(out, Tool{Name: name, Versions: versions})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// apply writes one read's result to the signals. Main thread only.
func (a *App) apply(snap snapshot) {
	if snap.path != "" {
		a.MisePath.Set(snap.path)
	}
	a.MiseVersion.Set(versionNumber(snap.version))
	a.MiseVersionDetail.Set(versionDetail(snap.version))
	a.ToolCount.Set(snap.toolCount)
	a.VersionCount.Set(snap.versions)
	a.OutdatedCount.Set(snap.outdated)
	a.Error.Set(snap.err)
	a.CheckedAt.Set(snap.checkedAt)
	a.setTools(snap.tools)
	a.Loaded.Set(true)
}

// errText flattens an error for the UI, preferring what mise said.
func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// versionNumber is the first field of `mise --version`'s output.
func versionNumber(line string) string {
	if i := strings.IndexAny(line, " \t"); i > 0 {
		return line[:i]
	}
	return line
}

// versionDetail is the rest of that output, for the card's note.
func versionDetail(line string) string {
	if i := strings.IndexAny(line, " \t"); i > 0 && i+1 < len(line) {
		return strings.TrimSpace(line[i+1:])
	}
	return ""
}
