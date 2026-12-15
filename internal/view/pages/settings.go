package pages

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/theme"
)

var (
	settingsCard = s.Of(
		s.Width(s.Fill), s.Padding(theme.Space5), s.Gap(theme.Space3),
		s.Radius(theme.RadiusPanel), s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
	)
	settingRow = s.Of(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center))
	segment    = s.Of(
		s.Height(32), s.Padding(theme.Space1, theme.Space4),
		s.Radius(theme.RadiusButton),
		s.Background(theme.PanelMuted),
		s.TextColor(theme.TextMuted),
		s.Hover(s.Background(theme.PanelRaised)),
	)
	segmentOn = s.Of(segment, s.Background(theme.PanelRaised), s.TextColor(theme.Accent))
)

// Settings draws the settings page.
func Settings(app *store.App) {
	// Dynamic, not the shell's body: the page redraws itself when the
	// language changes, wherever it is mounted.
	ui.Dynamic(func() { settingsView(app) })
}

// settingsView is the page body: appearance, language, mise path and history.
func settingsView(app *store.App) {
	// The page outgrew a small window: scroll rather than clip the last card.
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
			ui.Column().Style(settingsCard).Children(func() {
				ui.Text(app.T("settings.theme")).Style(sectionHi)
				ui.Text(app.T("settings.themeNote")).
					Style(s.Of(body, s.FontSize(theme.SizeCaption)))
				ui.Row().Style(settingRow).Children(func() {
					themeChoice(app, app.T("settings.system"), store.ThemeSystem)
					themeChoice(app, app.T("settings.dark"), store.ThemeDark)
					themeChoice(app, app.T("settings.light"), store.ThemeLight)
				})
			})

			ui.Column().Style(settingsCard).Children(func() {
				ui.Text(app.T("settings.language")).Style(sectionHi)
				ui.Text(app.T("settings.languageNote")).
					Style(s.Of(body, s.FontSize(theme.SizeCaption)))
				ui.Row().Style(settingRow).Children(func() {
					for _, lang := range store.Langs() {
						value := lang
						ui.Dynamic(func() {
							style := segment
							if app.Lang.Get() == value {
								style = segmentOn
							}
							ui.Button(store.LangLabel(value)).Style(style).OnClick(func() { app.SetLang(value) })
						})
					}
				})
			})

			ui.Column().Style(settingsCard).Children(func() {
				ui.Text(app.T("settings.mise")).Style(sectionHi)
				ui.Dynamic(func() {
					if pinned := app.MisePathSetting(); pinned != "" {
						ui.Text(app.T("settings.misePathPinned") + ": " + pinned).
							Style(s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.Text)))
						return
					}
					ui.Text(func() string {
						if p := app.MisePath.Get(); p != "" {
							return app.T("settings.misePathAuto", p)
						}
						return app.T("settings.miseNone")
					}).Style(s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted)))
				})
				ui.Text(func() string {
					if v := app.MiseVersion.Get(); v != "" {
						return app.T("settings.version", v)
					}
					return app.T("settings.versionUnknown")
				}).Style(body)

				ui.Text(app.T("settings.misePath")).Style(paneTitle)
				// The buttons keep their size and wrap onto a second line
				// where the window is narrow; the field takes what is left.
				ui.Row().Style(s.Of(settingRow, s.Wrap(true))).Children(func() {
					ui.TextInput(app.MisePathInput).
						Placeholder(mise.ExamplePath()).
						Style(s.Grow(1), s.MinWidth(160))
					ui.Button(app.T("settings.misePathBrowse")).Style(actionButton).OnClick(func() {
						browseMisePath(app)
					})
					ui.Button(app.T("settings.misePathApply")).Style(actionButton).OnClick(func() {
						_ = app.SetMisePath(app.MisePathInput.Peek())
					})
					ui.Button(app.T("settings.misePathClear")).Style(actionButton).OnClick(func() {
						_ = app.ClearMisePath()
					})
				})

				ui.Row().Style(s.AlignSelf(s.Start)).Children(func() {
					ui.Button(app.T("settings.recheck")).Style(actionButton).OnClick(func() { app.Load() })
				})
			})

			ui.Column().Style(settingsCard).Children(func() {
				ui.Text(app.T("settings.about")).Style(sectionHi)
				ui.Text(app.T("settings.aboutLine", app.Version)).Style(body)
				ui.Text(func() string {
					if dir := app.DataDir(); dir != "" {
						return app.T("settings.dataDir", dir)
					}
					return app.T("settings.dataDirUnknown")
				}).Style(s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted)))
				ui.Row().Style(s.AlignSelf(s.Start)).Children(func() {
					ui.Button(app.T("settings.openDataDir")).Style(actionButton).OnClick(func() {
						if dir := app.DataDir(); dir != "" {
							mygo.Shell.ShowItemInFolder(dir)
						}
					})
				})
			})

			ui.Column().Style(settingsCard).Children(func() {
				ui.Text(app.T("settings.diagnostics")).Style(sectionHi)
				ui.Text(app.T("settings.diagnosticsHint")).
					Style(s.Of(body, s.FontSize(theme.SizeCaption)))
				ui.Row().Style(settingRow).Children(func() {
					ui.TextInput(app.DiagTool).Placeholder(app.T("diag.tool")).Style(s.Grow(1))
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Wrap(true)).Children(func() {
					ui.Button(app.T("diag.current")).Style(rowButton).OnClick(func() { app.RunDiagnostic("current") })
					ui.Button(app.T("diag.which")).Style(rowButton).OnClick(func() { app.RunDiagnostic("which") })
					ui.Button(app.T("diag.env")).Style(rowButton).OnClick(func() { app.RunDiagnostic("env") })
					ui.Button(app.T("diag.settings")).Style(rowButton).OnClick(func() { app.RunDiagnostic("settings") })
				})
				ui.Dynamic(func() {
					if app.DiagBusy.Get() {
						ui.Text(app.T("diag.running")).Style(metricNote)
					}
					if cmd := app.DiagCommand.Get(); cmd != "" {
						ui.Text(cmd).Style(s.Of(mono, s.TextColor(theme.Info)))
					}
					if out := app.DiagOutput.Get(); out != "" {
						ui.Text(app.T("diag.output")).Style(paneTitle)
						ui.ScrollView().Style(
							s.Width(s.Fill), s.MaxHeight(240), s.Padding(theme.Space2),
							s.Radius(theme.RadiusInput), s.Background(theme.PanelMuted),
						).Children(func() {
							ui.Text(out).Style(s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted)))
						})
					}
				})
			})

			ui.Column().Style(settingsCard).Children(func() {
				ui.Text(app.T("settings.history")).Style(sectionHi)
				ui.Text(func() string {
					n := len(app.History())
					if n == 0 {
						return app.T("settings.historyNone")
					}
					return app.T("settings.historyCount", n)
				}).Style(body)
				ui.Dynamic(func() {
					entries := app.History()
					if len(entries) == 0 {
						return
					}
					ui.Text(app.T("history.clickHint")).
						Style(s.Of(body, s.FontSize(theme.SizeCaption)))
					for _, e := range entries {
						HistoryRow(app, e)
					}
				})
				ui.Row().Style(s.AlignSelf(s.Start)).Children(func() {
					ui.Button(app.T("settings.clearHistory")).Style(actionButton).OnClick(func() { app.AskClearHistory() })
				})
			})
		})
	})
}

// themeChoice draws one appearance button, highlighted when it is chosen.
func themeChoice(app *store.App, label, value string) {
	ui.Dynamic(func() {
		style := segment
		if app.Theme.Get() == value {
			style = segmentOn
		}
		ui.Button(label).Style(style).OnClick(func() { app.SetTheme(value) })
	})
}

// ClearHistoryDialog asks before the operation record is emptied: one click
// should not be able to erase it outright.
func ClearHistoryDialog(app *store.App) {
	ui.Dialog(app.ClearHistoryPending, func(panel ui.Element) {
		panel.Style(s.Width(420), s.Gap(theme.Space3))
		ui.Text(app.T("settings.clearHistoryAsk")).
			Style(s.Of(sectionHi, s.FontSize(theme.SizeBodyLg)))
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Justify(s.End)).Children(func() {
			ui.Button(app.T("tools.cancel")).Style(actionButton).OnClick(func() { app.CancelClearHistory() })
			ui.Button(app.T("settings.clearHistoryConfirm")).Style(actionButton).OnClick(func() { app.ClearHistory() })
		})
	})
}

// browseMisePath opens the system picker for an executable and fills the path
// field with what the user chose. The dialog blocks, so it runs off the main
// thread and posts the result back; the title is translated before the
// goroutine, as signals are not for it.
func browseMisePath(app *store.App) {
	title := app.T("settings.misePathDialog")
	c := ui.Current()
	go func() {
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   title,
			Filters: []mygo.FileFilter{{Name: "mise", Extensions: []string{"exe", "*"}}},
		})
		if err != nil || len(files) == 0 {
			return
		}
		path := files[0]
		c.Post(func() { app.MisePathInput.Set(path) })
	}()
}
