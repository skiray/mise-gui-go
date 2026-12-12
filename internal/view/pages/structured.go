package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/theme"
)

// StructuredConfigDialog edits the common global-config sections without
// forcing the user to hand-write TOML. It writes into the normal editor buffer
// and then uses the existing diff/confirm flow.
func StructuredConfigDialog(app *store.App) {
	ui.Dialog(app.StructuredOpen, func(panel ui.Element) {
		panel.Style(s.Width(720), s.MaxWidth(780), s.Gap(theme.Space3))
		ui.Text(app.T("config.structured")).Style(historyDetailTitle)
		ui.Text(app.T("config.structuredHint")).Style(metricNote)
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(560)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
				ui.Text(app.T("config.runtime")).Style(sectionHi)
				structuredField(app, app.T("config.httpTimeout"), app.StructuredHTTPTimeout, "30s")
				structuredField(app, app.T("config.fetchTimeout"), app.StructuredFetchTimeout, "20s")
				structuredField(app, app.T("config.httpRetries"), app.StructuredHTTPRetries, "3")
				structuredBool(app, app.T("config.offline"), app.StructuredOffline)
				structuredBool(app, app.T("config.terminalProgress"), app.StructuredTerminalProgress)

				ui.Text(app.T("config.proxy")).Style(sectionHi)
				structuredField(app, app.T("config.proxyHTTP"), app.StructuredProxyHTTP, "http://127.0.0.1:7890")
				structuredField(app, app.T("config.proxyHTTPS"), app.StructuredProxyHTTPS, "http://127.0.0.1:7890")
				structuredField(app, app.T("config.proxyAll"), app.StructuredProxyAll, "socks5://127.0.0.1:7890")
				structuredField(app, app.T("config.proxyNo"), app.StructuredProxyNo, "localhost,127.0.0.1,*.local")

				ui.Text(app.T("config.javaAliases")).Style(sectionHi)
				ui.Toggle(app.StructuredJavaEnabled, app.T("config.javaAliasesOn"))
				ui.Text(app.T("config.javaAliasesHint")).Style(metricNote)
				ui.TextArea(app.StructuredAliases).Style(
					s.Width(s.Fill), s.Height(100), s.Radius(theme.RadiusInput),
					s.Background(theme.PanelMuted), s.Padding(theme.Space2),
				)
				ui.Row().Style(s.AlignSelf(s.Start)).Children(func() {
					ui.Button(app.T("config.resetAliases")).Style(rowButton).OnClick(func() { app.ResetStructuredAliases() })
				})
			})
		})
		ui.Dynamic(func() {
			if msg := app.StructuredError.Get(); msg != "" {
				ui.Text(msg).Style(s.Of(mono, s.TextColor(theme.Danger), s.MaxLines(3)))
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Justify(s.End)).Children(func() {
			ui.Button(app.T("tools.cancel")).Style(actionButton).OnClick(func() { app.CloseStructuredSettings() })
			ui.Button(app.T("config.previewChanges")).Style(actionButton).OnClick(func() {
				_ = app.ApplyStructuredSettings()
			})
		})
	})
}

func structuredField(app *store.App, label string, sig *ui.Signal[string], placeholder string) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
		ui.Text(label).Style(historyDetailLabel)
		ui.TextInput(sig).Placeholder(placeholder).Style(s.Width(s.Fill))
	})
}

func structuredBool(app *store.App, label string, sig *ui.Signal[string]) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
		ui.Text(label).Style(historyDetailLabel)
		ui.SelectNamed(sig, []string{"", "true", "false"}, func(v string) string {
			switch v {
			case "true":
				return "true"
			case "false":
				return "false"
			default:
				return app.T("config.unset")
			}
		}).Style(s.Width(s.Fill))
	})
}
