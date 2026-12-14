package store

import (
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/sysinfo"
)

// ViewState holds the signals the shell and the dashboard read: navigation,
// the first read's result, appearance and the machine's system card.
type ViewState struct {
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

	// Theme is the chosen appearance: "system", "dark" or "light".
	Theme *ui.Signal[string]
	// Lang is the UI language: "zh" or "en".
	Lang *ui.Signal[string]
	// ApplyTheme hands the choice to the platform. main sets it while the app
	// runs; tests leave it nil, so the view stays testable without a backend.
	ApplyTheme func(string)
}

func newViewState() ViewState {
	return ViewState{
		Page:              ui.NewSignal(PageDashboard),
		Selected:          ui.NewSignal(""),
		ToolsSplit:        ui.NewSignal[float32](320),
		MiseVersion:       ui.NewSignal(""),
		MiseVersionDetail: ui.NewSignal(""),
		MisePath:          ui.NewSignal(""),
		ToolCount:         ui.NewSignal(0),
		VersionCount:      ui.NewSignal(0),
		OutdatedCount:     ui.NewSignal(0),
		Loading:           ui.NewSignal(false),
		Loaded:            ui.NewSignal(false),
		Error:             ui.NewSignal(""),
		ActionError:       ui.NewSignal(""),
		CheckedAt:         ui.NewSignal(""),
		Notice:            ui.NewSignal(""),
		MiseMissing:       ui.NewSignal(false),
		Copied:            ui.NewSignal(false),
		MisePathInput:     ui.NewSignal(""),
		DiskUsage:         ui.NewSignal[int64](0),
		DiskBusy:          ui.NewSignal(false),
		System:            ui.NewSignal(sysinfo.Info{}),
		Theme:             ui.NewSignal(ThemeSystem),
		Lang:              ui.NewSignal("zh"),
	}
}
