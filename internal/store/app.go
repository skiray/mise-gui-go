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

	"mise-gui-go/internal/sysinfo"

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
type App struct {
	// Page is the selected page of the shell.
	Page *ui.Signal[string]
	// Version is the app version, shown at the bottom of the sidebar.
	Version string

	// Selected names the tool whose versions the tools page shows.
	Selected *ui.Signal[string]
	// ToolsSplit holds the width of the tools page's list column.
	ToolsSplit *ui.Signal[float32]

	// MiseVersion is the version number mise printed ("2026.12.6");
	// MiseVersionDetail is the rest of that line ("windows-x64 (2026-12-09)").
	MiseVersion       *ui.Signal[string]
	MiseVersionDetail *ui.Signal[string]
	// MiseLatest/ MiseUpdateAvailable describe the GitHub release check.
	MiseLatest          *ui.Signal[string]
	MiseUpdateAvailable *ui.Signal[bool]
	MiseUpdateBusy      *ui.Signal[bool]
	MiseUpdateChecked   *ui.Signal[bool]
	// AppUpdate* follow mygo.Updater for builds that configured updates.
	AppUpdateAvailable *ui.Signal[bool]
	AppUpdateVersion   *ui.Signal[string]
	AppUpdateNotes     *ui.Signal[string]
	AppUpdateBusy      *ui.Signal[bool]
	AppUpdateChecked   *ui.Signal[bool]
	AppUpdateError     *ui.Signal[string]
	// MisePath is the executable the app found.
	MisePath *ui.Signal[string]
	// ToolCount counts tools mise knows about, VersionCount their versions.
	ToolCount    *ui.Signal[int]
	VersionCount *ui.Signal[int]
	// OutdatedCount counts tools with a newer version available.
	OutdatedCount *ui.Signal[int]

	// Loading is true while the first or a refreshed read runs.
	Loading *ui.Signal[bool]
	// Loaded is true once a read finished, so the empty state is not shown
	// while the window is still filling.
	Loaded *ui.Signal[bool]
	// Error is the message of the last failed read; "" when it succeeded.
	// ActionError is the message of the last failed write action, kept apart
	// so a background read cannot wipe what a failed install said.
	Error       *ui.Signal[string]
	ActionError *ui.Signal[string]
	// CheckedAt is when the last read finished.
	CheckedAt *ui.Signal[string]
	// Notice is a short message for the user, such as a placeholder action.
	Notice *ui.Signal[string]

	// Remote holds the versions of the tool being installed from; pick one
	// with Pick to show its command.
	RemoteTools      *ui.Signal[string]
	RemotePrerelease *ui.Signal[bool]
	Pick             *ui.Signal[string]
	// Command is the command the buttons would run, as shown to the user.
	Command *ui.Signal[string]
	// Preview is the dry-run output for Command.
	Preview *ui.Signal[string]
	// Previewing is true while the staged dry run is still running.
	Previewing *ui.Signal[bool]
	// PruneList is what `mise prune` would remove.
	PruneList *ui.Signal[string]
	// ProjectPanel names the project whose version picker is open, "" for none.
	ProjectPanel *ui.Signal[string]
	// MiseMissing is true when no mise executable was found.
	MiseMissing *ui.Signal[bool]
	// Copied is true just after the setup page copied its command.
	Copied *ui.Signal[bool]
	// MisePathInput is the path the user is typing in settings.
	MisePathInput *ui.Signal[string]
	// DiskUsage is the size of mise's installs folder in bytes; DiskBusy is
	// true while it is being measured.
	DiskUsage *ui.Signal[int64]
	DiskBusy  *ui.Signal[bool]
	// System is this machine's OS, CPU, memory and disk, for the dashboard.
	System *ui.Signal[sysinfo.Info]
	// Busy is the command running now; "" when idle.
	Busy *ui.Signal[string]
	// ActionLabel names the staged action, such as "卸载 java@21".
	ActionLabel *ui.Signal[string]
	// StagedTool and StagedVersion say what the staged action is about, so a
	// follow-up button (removing it from the config too) needs no parsing.
	StagedTool    *ui.Signal[string]
	StagedVersion *ui.Signal[string]
	// StagedRequest is the version as written in the config (for example "22"
	// when the installed version is "22.24.0"), and StagedConfigPath is the
	// config file that requested it. "Uninstall and remove from config" needs
	// both: mise's unuse matches the request literally and must edit the same
	// file, not whichever config happens to be loaded from the working dir.
	StagedRequest    *ui.Signal[string]
	StagedConfigPath *ui.Signal[string]
	// StagedAfter is the follow-up command of a staged action, and StagedImpact
	// names the file or directory the action writes.
	StagedAfter  *ui.Signal[string]
	StagedImpact *ui.Signal[string]
	// StagedKind is the mise subcommand of the staged action, so the UI can
	// vary by kind without parsing a translated label.
	StagedKind *ui.Signal[string]
	// Search filters the version list of the install panel.
	Search *ui.Signal[string]
	// HideInstalled hides versions that are already on disk from that list.
	HideInstalled *ui.Signal[bool]
	// ProjectSearch filters the project cards by name or path.
	ProjectSearch *ui.Signal[string]
	// PendingScanDir holds a risky scan root waiting for confirmation.
	PendingScanDir *ui.Signal[string]
	// Diagnostics: the tool name for which, the command, busy state and output.
	DiagTool    *ui.Signal[string]
	DiagBusy    *ui.Signal[bool]
	DiagCommand *ui.Signal[string]
	DiagOutput  *ui.Signal[string]
	// NewTool dialog: a tool name/version the user wants to install from
	// scratch, plus its remote version lookup.
	NewToolOpen         *ui.Signal[bool]
	NewToolName         *ui.Signal[string]
	NewToolVersion      *ui.Signal[string]
	NewToolBusy         *ui.Signal[bool]
	NewToolError        *ui.Signal[string]
	NewToolShowVersions *ui.Signal[bool]

	// ConfigPath is the file the config page has open, ConfigDiff its staged
	// preview, and ConfigPending whether a write waits for confirmation.
	ConfigPath    *ui.Signal[string]
	ConfigDiff    *ui.Signal[string]
	ConfigPending *ui.Signal[bool]
	// ClearHistoryPending asks the settings page's dialog to confirm before
	// the operation record is emptied.
	ClearHistoryPending *ui.Signal[bool]

	// Structured settings dialog (global config only).
	StructuredOpen             *ui.Signal[bool]
	StructuredHTTPTimeout      *ui.Signal[string]
	StructuredFetchTimeout     *ui.Signal[string]
	StructuredHTTPRetries      *ui.Signal[string]
	StructuredOffline          *ui.Signal[string]
	StructuredTerminalProgress *ui.Signal[string]
	StructuredProxyHTTP        *ui.Signal[string]
	StructuredProxyHTTPS       *ui.Signal[string]
	StructuredProxyAll         *ui.Signal[string]
	StructuredProxyNo          *ui.Signal[string]
	StructuredJavaEnabled      *ui.Signal[bool]
	StructuredAliases          *ui.Signal[string]
	StructuredError            *ui.Signal[string]

	// Theme is the chosen appearance: "system", "dark" or "light".
	Theme *ui.Signal[string]
	// Lang is the UI language: "zh" or "en".
	Lang *ui.Signal[string]
	// Scanning reports that a project scan runs; ScanDone/ScanTotal show its
	// progress.
	Scanning  *ui.Signal[bool]
	ScanDone  *ui.Signal[int]
	ScanTotal *ui.Signal[int]
	// ApplyTheme hands the choice to the platform. main sets it while the app
	// runs; tests leave it nil, so the view stays testable without a backend.
	ApplyTheme func(string)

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

	history       []HistoryEntry
	historyRev    *ui.Signal[int]
	HistoryDetail *ui.Signal[*HistoryEntry]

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
		Page:                       ui.NewSignal(PageDashboard),
		Selected:                   ui.NewSignal(""),
		ToolsSplit:                 ui.NewSignal[float32](320),
		MiseVersion:                ui.NewSignal(""),
		MiseVersionDetail:          ui.NewSignal(""),
		MiseLatest:                 ui.NewSignal(""),
		MiseUpdateAvailable:        ui.NewSignal(false),
		MiseUpdateBusy:             ui.NewSignal(false),
		MiseUpdateChecked:          ui.NewSignal(false),
		AppUpdateAvailable:         ui.NewSignal(false),
		AppUpdateVersion:           ui.NewSignal(""),
		AppUpdateNotes:             ui.NewSignal(""),
		AppUpdateBusy:              ui.NewSignal(false),
		AppUpdateChecked:           ui.NewSignal(false),
		AppUpdateError:             ui.NewSignal(""),
		MisePath:                   ui.NewSignal(""),
		ToolCount:                  ui.NewSignal(0),
		VersionCount:               ui.NewSignal(0),
		OutdatedCount:              ui.NewSignal(0),
		Loading:                    ui.NewSignal(false),
		Loaded:                     ui.NewSignal(false),
		Error:                      ui.NewSignal(""),
		ActionError:                ui.NewSignal(""),
		CheckedAt:                  ui.NewSignal(""),
		Notice:                     ui.NewSignal(""),
		RemoteTools:                ui.NewSignal(""),
		RemotePrerelease:           ui.NewSignal(false),
		Pick:                       ui.NewSignal(""),
		Command:                    ui.NewSignal(""),
		Preview:                    ui.NewSignal(""),
		Previewing:                 ui.NewSignal(false),
		PruneList:                  ui.NewSignal(""),
		ProjectPanel:               ui.NewSignal(""),
		MiseMissing:                ui.NewSignal(false),
		Copied:                     ui.NewSignal(false),
		MisePathInput:              ui.NewSignal(""),
		DiskUsage:                  ui.NewSignal[int64](0),
		DiskBusy:                   ui.NewSignal(false),
		System:                     ui.NewSignal(sysinfo.Info{}),
		misePathRev:                ui.NewSignal(0),
		Busy:                       ui.NewSignal(""),
		ActionLabel:                ui.NewSignal(""),
		StagedTool:                 ui.NewSignal(""),
		StagedVersion:              ui.NewSignal(""),
		StagedRequest:              ui.NewSignal(""),
		StagedConfigPath:           ui.NewSignal(""),
		StagedAfter:                ui.NewSignal(""),
		StagedImpact:               ui.NewSignal(""),
		StagedKind:                 ui.NewSignal(""),
		Search:                     ui.NewSignal(""),
		HideInstalled:              ui.NewSignal(false),
		ProjectSearch:              ui.NewSignal(""),
		PendingScanDir:             ui.NewSignal(""),
		NewToolOpen:                ui.NewSignal(false),
		NewToolName:                ui.NewSignal(""),
		NewToolVersion:             ui.NewSignal(""),
		NewToolBusy:                ui.NewSignal(false),
		NewToolError:               ui.NewSignal(""),
		NewToolShowVersions:        ui.NewSignal(false),
		DiagTool:                   ui.NewSignal(""),
		DiagBusy:                   ui.NewSignal(false),
		DiagCommand:                ui.NewSignal(""),
		DiagOutput:                 ui.NewSignal(""),
		ConfigPath:                 ui.NewSignal(""),
		ConfigDiff:                 ui.NewSignal(""),
		ConfigPending:              ui.NewSignal(false),
		ClearHistoryPending:        ui.NewSignal(false),
		StructuredOpen:             ui.NewSignal(false),
		StructuredHTTPTimeout:      ui.NewSignal(""),
		StructuredFetchTimeout:     ui.NewSignal(""),
		StructuredHTTPRetries:      ui.NewSignal(""),
		StructuredOffline:          ui.NewSignal(""),
		StructuredTerminalProgress: ui.NewSignal(""),
		StructuredProxyHTTP:        ui.NewSignal(""),
		StructuredProxyHTTPS:       ui.NewSignal(""),
		StructuredProxyAll:         ui.NewSignal(""),
		StructuredProxyNo:          ui.NewSignal(""),
		StructuredJavaEnabled:      ui.NewSignal(false),
		StructuredAliases:          ui.NewSignal(""),
		StructuredError:            ui.NewSignal(""),
		configRev:                  ui.NewSignal(0),
		configTargetsRev:           ui.NewSignal(0),
		Theme:                      ui.NewSignal(ThemeSystem),
		Lang:                       ui.NewSignal("zh"),
		Scanning:                   ui.NewSignal(false),
		ScanDone:                   ui.NewSignal(0),
		ScanTotal:                  ui.NewSignal(0),
		rev:                        ui.NewSignal(0),
		remoteRev:                  ui.NewSignal(0),
		logRev:                     ui.NewSignal(0),
		projectsRev:                ui.NewSignal(0),
		scanDirsRev:                ui.NewSignal(0),
		historyRev:                 ui.NewSignal(0),
		newToolRev:                 ui.NewSignal(0),
		HistoryDetail:              ui.NewSignal[*HistoryEntry](nil),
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
