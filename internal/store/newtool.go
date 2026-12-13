package store

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
)

// OpenNewToolDialog opens the "install a tool not yet managed" dialog.
func (a *App) OpenNewToolDialog() {
	a.NewToolError.Set("")
	a.NewToolShowVersions.Set(false)
	a.NewToolOpen.Set(true)
}

// CloseNewToolDialog dismisses the new-tool dialog.
func (a *App) CloseNewToolDialog() {
	a.NewToolOpen.Set(false)
	a.NewToolError.Set("")
	a.NewToolShowVersions.Set(false)
}

// NewToolVersions returns the remote versions fetched for the new tool.
func (a *App) NewToolVersions() []mise.RemoteVersion {
	_ = a.newToolRev.Get()
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]mise.RemoteVersion(nil), a.newToolRemote...)
}

// LookupNewToolVersions fetches `mise ls-remote <tool>` for the typed tool.
func (a *App) LookupNewToolVersions() {
	tool := strings.TrimSpace(a.NewToolName.Peek())
	if tool == "" {
		a.NewToolError.Set(a.T("tools.toolRequired"))
		return
	}
	if strings.ContainsAny(tool, " \t\r\n") {
		a.NewToolError.Set(a.T("tools.toolWhitespace"))
		return
	}
	if a.NewToolBusy.Peek() {
		return
	}
	runner, err := a.run()
	if err != nil {
		a.NewToolError.Set(a.T("notice.notFound"))
		return
	}
	c := ui.Current()
	id := a.newToolID.Add(1)
	a.NewToolShowVersions.Set(true)
	a.NewToolBusy.Set(true)
	a.NewToolError.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		versions, err := runner.RemoteVersions(ctx, tool, false)
		c.Post(func() {
			if a.newToolID.Load() != id {
				return
			}
			a.NewToolBusy.Set(false)
			if err != nil {
				a.NewToolError.Set(errText(err))
				return
			}
			a.mu.Lock()
			a.newToolRemote = versions
			a.mu.Unlock()
			a.newToolRev.Set(a.newToolRev.Peek() + 1)
		})
	}()
}

// ToggleNewToolVersions opens the remote list, or collapses it when open.
func (a *App) ToggleNewToolVersions() {
	if a.NewToolShowVersions.Peek() {
		a.NewToolShowVersions.Set(false)
		return
	}
	a.LookupNewToolVersions()
}

// SelectNewToolVersion fills the version field and collapses the list.
func (a *App) SelectNewToolVersion(version string) {
	a.NewToolVersion.Set(version)
	a.NewToolShowVersions.Set(false)
}

// PrepareNewToolInstall stages `mise install tool@version` followed by
// `mise use --global`, matching the reference's "install and set global" flow.
func (a *App) PrepareNewToolInstall(tool, version string) {
	tool = strings.TrimSpace(tool)
	version = strings.TrimSpace(version)
	if tool == "" {
		a.NewToolError.Set(a.T("tools.toolRequired"))
		return
	}
	if version == "" {
		a.NewToolError.Set(a.T("tools.versionRequired"))
		return
	}
	if strings.ContainsAny(tool, " \t\r\n") || strings.ContainsAny(version, " \t\r\n") {
		a.NewToolError.Set(a.T("tools.toolWhitespace"))
		return
	}
	spec := tool + "@" + version
	a.NewToolOpen.Set(false)
	a.NewToolError.Set("")
	a.NewToolShowVersions.Set(false)
	a.StagedTool.Set(tool)
	a.StagedVersion.Set(version)
	a.StagedRequest.Set(version)
	a.StagedConfigPath.Set(GlobalConfigPath())
	a.PrepareThen(
		a.T("notice.installNewTool", spec),
		a.T("notice.installedNewTool", spec),
		[]string{"use", "--global", spec},
		"install", spec,
	)
	a.StagedImpact.Set(GlobalConfigPath())
}
