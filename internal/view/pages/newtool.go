package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/theme"
)

// NewToolDialog installs a tool that is not yet managed by mise: the user
// types the tool and version, optionally fetches remote versions, then goes
// through the normal command preview and confirmation.
func NewToolDialog(app *store.App) {
	ui.Dialog(app.NewToolOpen, func(panel ui.Element) {
		panel.Style(s.Width(560), s.MaxWidth(620), s.Gap(theme.Space3))
		ui.Text(app.T("tools.installTool")).Style(historyDetailTitle)
		ui.Text(app.T("tools.newToolHint")).Style(metricNote)
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
			ui.Text(app.T("tools.toolLabel")).Style(historyDetailLabel)
			ui.TextInput(app.NewToolName).Placeholder(app.T("tools.toolHint")).Style(s.Width(s.Fill))
			ui.Text(app.T("tools.versionLabel")).Style(historyDetailLabel)
			ui.TextInput(app.NewToolVersion).Placeholder(app.T("tools.versionHint")).Style(s.Width(s.Fill))
		})
		ui.Dynamic(func() {
			if app.NewToolBusy.Get() {
				ui.Text(app.T("tools.previewing")).Style(metricNote)
			}
			if msg := app.NewToolError.Get(); msg != "" {
				ui.Text(msg).Style(s.Of(mono, s.TextColor(theme.Danger), s.MaxLines(3)))
			}
			versions := app.NewToolVersions()
			if len(versions) == 0 {
				return
			}
			ui.Text(app.T("tools.remoteVersions")).Style(paneTitle)
			start := 0
			if len(versions) > 10 {
				start = len(versions) - 10
			}
			for i := len(versions) - 1; i >= start; i-- {
				v := versions[i]
				version := v.Version
				ui.Row().Style(toolRow).OnClick(func() { app.NewToolVersion.Set(version) }).Children(func() {
					ui.Text(version).Style(toolName)
					ui.Box().Style(s.Grow(1))
					if v.CreatedAt != "" {
						ui.Text(shortDate(v.CreatedAt)).Style(toolMeta)
					}
				})
			}
		})
		ui.Text(app.T("tools.installNewToolHint")).Style(metricNote)
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Justify(s.End)).Children(func() {
			ui.Button(app.T("tools.cancel")).Style(actionButton).OnClick(func() { app.CloseNewToolDialog() })
			ui.Button(app.T("tools.lookupVersions")).Style(actionButton).OnClick(func() { app.LookupNewToolVersions() })
			ui.Button(app.T("tools.continuePreview")).Style(actionButton).OnClick(func() {
				app.PrepareNewToolInstall(app.NewToolName.Peek(), app.NewToolVersion.Peek())
			})
		})
	})
}
