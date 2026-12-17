package pages

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/theme"
)

var (
	configRow  = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(s.Fill), s.Gap(theme.Space4), s.Align(s.Start))
	configList = s.Of(
		s.Width(260), s.Height(s.Fill), s.Padding(theme.Space3), s.Gap(theme.Space1),
		s.Radius(theme.RadiusPanel), s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
	)
	configPane = s.Of(
		s.Grow(1), s.Height(s.Fill), s.Padding(theme.Space4), s.Gap(theme.Space3),
		s.Radius(theme.RadiusPanel), s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
	)
	diffPane = s.Of(
		s.Width(s.Fill), s.Padding(theme.Space3), s.Gap(0),
		s.Radius(theme.RadiusInput), s.Background(theme.PanelMuted),
	)
)

// Config is the config page of spec §6.6: pick a mise.toml, edit it, and see
// the diff before anything is written.
func Config(app *store.App) {
	// Dynamic, not the shell's body: the page redraws itself when the
	// language changes, wherever it is mounted.
	ui.Dynamic(func() { configView(app) })
}

func configView(app *store.App) {
	// The page fills the room it is given: the file list and the editor
	// keep the height of the window, and each scrolls on its own.
	ui.Row().Style(configRow).Children(func() {
		ui.Column().Style(configList).Children(func() {
			ui.Text(app.T("config.files")).Style(paneTitle)
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Dynamic(func() {
					targets := app.ConfigTargets()
					if len(targets) == 0 {
						ui.Text(app.T("config.none")).Style(body)
						return
					}
					for _, target := range targets {
						path := target.Path
						label := target.Label
						exists := target.Exists
						ui.Dynamic(func() {
							style := toolRow
							if app.ConfigPath.Get() == path {
								style = toolRowSelected
							}
							ui.Row().Style(style).OnClick(func() { openConfig(app, path) }).Children(func() {
								ui.Text(label).Style(s.Of(toolName, s.Grow(1)))
								if !exists {
									ui.Text(app.T("config.notCreated")).Style(badgeWarn)
								}
							})
						})
					}
				})
			})
		})

		ui.Column().Style(configPane).Children(func() {
			ui.Dynamic(func() {
				st := app.Editor()
				if st == nil {
					ui.Text(app.T("config.empty")).Style(body)
					return
				}
				ui.Row().Style(
					s.Width(s.Fill), s.Gap(theme.Space3),
					s.Wrap(true), s.AlignSelf(s.Center),
				).Children(func() {
					ui.Text(func() string { return app.ConfigPath.Get() }).
						Style(s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted), s.Grow(1)))
					ui.Button(app.T("config.structured")).Style(actionButton).OnClick(func() {
						app.OpenStructuredSettings()
					})
					ui.Button(app.T("config.save")).Style(actionButton).OnClick(func() {
						if err := app.PreviewSave(); err != nil {
							app.Error.Set(err.Error())
						}
					})
				})

				// The editor takes the room the pane has. No fixed floor:
				// when the diff is open the confirmation bar has to fit
				// below it even in the shortest window.
				editor.View(st).Style(s.Width(s.Fill), s.Grow(1))

				if app.ConfigPending.Get() {
					confirmSaveBar(app)
				}
			})
		})
	})
}

// confirmSaveBar shows the diff and the two buttons that decide.
func confirmSaveBar(app *store.App) {
	ui.Column().Style(diffPane).Children(func() {
		ui.Text(app.T("config.confirm")).Style(s.Of(sectionHi, s.FontSize(theme.SizeBodyLg)))
		ui.Dynamic(func() {
			lines := strings.Split(strings.TrimRight(app.ConfigDiff.Get(), "\n"), "\n")
			// A long file would make thousands of text elements; the panel
			// scrolls, and this bounds what it builds — but it says what it
			// cut instead of ending silently.
			if len(lines) > 500 {
				rest := len(lines) - 500
				lines = append(lines[:500], app.T("config.diffTruncated", rest))
			}
			ui.ScrollView().Style(
				s.Width(s.Fill), s.MaxHeight(200),
			).Children(func() {
				for _, line := range lines {
					style := s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted))
					switch {
					case strings.HasPrefix(line, "+ "):
						style = s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.Accent))
					case strings.HasPrefix(line, "- "):
						style = s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.Danger))
					}
					ui.Text(line).Style(style)
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center)).Children(func() {
			ui.Button(app.T("config.write")).Style(actionButton).OnClick(func() {
				if err := app.ConfirmSave(); err != nil {
					app.Error.Set(err.Error())
					return
				}
				// The config now asks for something else: refresh the lists.
				app.Load()
			})
			ui.Button(app.T("config.cancel")).Style(actionButton).OnClick(func() { app.CancelSave() })
		})
	})
}

// openConfig loads a file, reporting a read failure instead of blanking the
// editor.
func openConfig(app *store.App, path string) {
	if err := app.OpenConfig(path); err != nil {
		app.Error.Set(err.Error())
		return
	}
	app.Error.Set("")
}
