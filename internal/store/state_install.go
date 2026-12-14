package store

import "github.com/egoist/mygo/ui"

// InstallState holds the tools page: choosing a tool version, staging and
// confirming an action, and the dialog that installs a brand-new tool.
type InstallState struct {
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

	// NewTool dialog: a tool name/version the user wants to install from
	// scratch, plus its remote version lookup.
	NewToolOpen         *ui.Signal[bool]
	NewToolName         *ui.Signal[string]
	NewToolVersion      *ui.Signal[string]
	NewToolBusy         *ui.Signal[bool]
	NewToolError        *ui.Signal[string]
	NewToolShowVersions *ui.Signal[bool]
}

func newInstallState() InstallState {
	return InstallState{
		RemoteTools:         ui.NewSignal(""),
		RemotePrerelease:    ui.NewSignal(false),
		Pick:                ui.NewSignal(""),
		Command:             ui.NewSignal(""),
		Preview:             ui.NewSignal(""),
		Previewing:          ui.NewSignal(false),
		PruneList:           ui.NewSignal(""),
		Busy:                ui.NewSignal(""),
		ActionLabel:         ui.NewSignal(""),
		StagedTool:          ui.NewSignal(""),
		StagedVersion:       ui.NewSignal(""),
		StagedRequest:       ui.NewSignal(""),
		StagedConfigPath:    ui.NewSignal(""),
		StagedAfter:         ui.NewSignal(""),
		StagedImpact:        ui.NewSignal(""),
		StagedKind:          ui.NewSignal(""),
		Search:              ui.NewSignal(""),
		HideInstalled:       ui.NewSignal(false),
		NewToolOpen:         ui.NewSignal(false),
		NewToolName:         ui.NewSignal(""),
		NewToolVersion:      ui.NewSignal(""),
		NewToolBusy:         ui.NewSignal(false),
		NewToolError:        ui.NewSignal(""),
		NewToolShowVersions: ui.NewSignal(false),
	}
}
