package pages

import (
	"runtime"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/theme"
)

// setupCommand is what the guidance page tells the user to run.
func setupCommand() string { return mise.InstallCommand() }

// setupManualKey names the platform-specific paragraph under the command.
func setupManualKey(goos string) string {
	switch goos {
	case "windows":
		return "setup.manualWindows"
	case "darwin":
		return "setup.manualMac"
	default:
		return "setup.manualUnix"
	}
}

const (
	docsURL     = "https://mise.jdx.dev/installing-mise.html"
	downloadURL = "https://github.com/jdx/mise/releases"
)

var (
	setupCard = s.Of(
		s.Width(560), s.Padding(theme.Space6), s.Gap(theme.Space4),
		s.Radius(theme.RadiusCard), s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
	)
	setupTitle = s.Of(s.FontSize(theme.SizeH1), s.FontWeight(s.Bold), s.TextColor(theme.Text))
	codeBlock  = s.Of(
		s.Width(s.Fill), s.Padding(theme.Space3),
		s.Radius(theme.RadiusInput), s.Background(theme.PanelMuted),
	)
)

// Setup is the first-run screen of spec §6.1: mise is not installed, here is
// how to install it, and here is the button that checks again.
func Setup(app *store.App) {
	ui.Dynamic(func() { setupView(app) })
}

func setupView(app *store.App) {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.Padding(theme.Space6),
	).Children(func() {
		ui.Column().Style(setupCard).Children(func() {
			ui.Text(app.T("setup.title")).Style(setupTitle)
			ui.Text(app.T("setup.intro")).Style(body)

			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center)).Children(func() {
				ui.Text(setupCommand()).Style(s.Of(mono, s.TextColor(theme.Info), s.Grow(1)))
				ui.Button(func() string {
					if app.Copied.Get() {
						return app.T("setup.copied")
					}
					return app.T("setup.copy")
				}).Style(actionButton).OnClick(func() {
					ui.Current().Clipboard().SetText(setupCommand())
					app.Copied.Set(true)
				})
			})

			ui.Text(app.T(setupManualKey(runtime.GOOS))).
				Style(s.Of(body, s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted)))

			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
				ui.Button(app.T("setup.recheck")).Style(actionButton).OnClick(func() { app.Load() })
				ui.Button(app.T("setup.docs")).Style(actionButton).OnClick(func() {
					mygo.Shell.OpenExternal(docsURL)
				})
				ui.Button(app.T("setup.download")).Style(actionButton).OnClick(func() {
					mygo.Shell.OpenExternal(downloadURL)
				})
			})
		})
	})
}
