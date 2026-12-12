package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/icons"
	"mise-gui-go/internal/view/theme"
)

var (
	historyDetailTitle = s.Of(s.FontSize(theme.SizeH2), s.FontWeight(s.Bold), s.TextColor(theme.Text))
	historyDetailLabel = s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted))
	historyDetailValue = s.Of(s.FontSize(theme.SizeBody), s.TextColor(theme.Text))
	historyOutput      = s.Of(
		s.Width(s.Fill), s.MaxHeight(180), s.Padding(theme.Space2),
		s.Radius(theme.RadiusInput), s.Background(theme.PanelMuted),
	)
)

// HistoryDetailDialog shows one finished write: status, time, command, error
// and the stdout/stderr captured while it ran. DialogFor keeps it open while
// the user reads and closes it by the button or a press outside.
func HistoryDetailDialog(app *store.App) {
	ui.DialogFor(app.HistoryDetail, func(e *store.HistoryEntry, panel ui.Element) {
		if e == nil {
			return
		}
		panel.Style(s.Width(640), s.MaxWidth(760), s.Gap(theme.Space3))

		ui.Text(app.T("history.detailTitle")).Style(historyDetailTitle)
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.AlignSelf(s.Center)).Children(func() {
			d := dot
			status := app.T("dash.success")
			if !e.OK {
				d = dotFail
				status = app.T("dash.failed")
			}
			if e.Canceled {
				status = app.T("history.canceled")
			}
			ui.Box().Style(d)
			ui.Text(status + " · " + e.At.Format("2006-01-02 15:04:05")).Style(metricNote)
			if e.ExitCode != nil {
				ui.Text(app.T("history.exit", *e.ExitCode)).Style(metricNote)
			}
			if e.DurationMs > 0 {
				ui.Text(app.T("history.duration", e.DurationMs)).Style(metricNote)
			}
		})
		ui.Text(app.HistoryLabel(*e)).Style(historyDetailValue)
		if e.Dir != "" {
			ui.Text(app.T("history.project") + ": " + e.Dir).Style(metricNote)
		}

		if e.Command != "" {
			ui.Text(app.T("history.command")).Style(historyDetailLabel)
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.AlignSelf(s.Center)).Children(func() {
				ui.Text(e.Command).Style(s.Of(mono, s.TextColor(theme.Info), s.Grow(1)))
				ui.Button(app.T("history.copyCommand")).Style(rowButton).OnClick(func() {
					ui.Current().Clipboard().SetText(e.Command)
				})
			})
		}

		if e.Err != "" {
			ui.Text(app.T("history.error")).Style(historyDetailLabel)
			ui.Text(e.Err).Style(s.Of(mono, s.TextColor(theme.Danger), s.MaxLines(4)))
		}

		outputSection(app.T("history.stdout"), e.Stdout)
		outputSection(app.T("history.stderr"), e.Stderr)
		if e.Stdout == "" && e.Stderr == "" {
			ui.Text(app.T("history.noOutput")).Style(metricNote)
		}

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			ui.Button(app.T("history.close")).Style(actionButton).OnClick(func() {
				app.CloseHistoryDetail()
			})
		})
	})
}

// outputSection shows one captured stream. It is a scroll view so a long
// install log stays readable instead of growing the dialog past the window.
func outputSection(label, text string) {
	if text == "" {
		return
	}
	ui.Text(label).Style(historyDetailLabel)
	ui.ScrollView().Style(historyOutput).Children(func() {
		ui.Text(text).Style(s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted)))
	})
}

// HistoryRow draws one clickable history entry, shared by the dashboard's
// recent activity and the settings page's full list.
func HistoryRow(app *store.App, e store.HistoryEntry) {
	entry := e
	ui.Row().Style(activityRow).OnClick(func() { app.OpenHistoryDetail(entry) }).Children(func() {
		d := dot
		status := app.T("dash.success")
		if !entry.OK {
			d = dotFail
			status = app.T("dash.failed")
		}
		if entry.Canceled {
			status = app.T("history.canceled")
		}
		ui.Column().Style(s.Gap(theme.Space1), s.Grow(1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Justify(s.Start)).Children(func() {
				ui.Box().Style(d)
				ui.Text(status + " · " + entry.At.Format("15:04")).Style(metricNote)
			})
			ui.Text(app.HistoryLabel(entry)).Style(monoLog)
			if !entry.OK && entry.Err != "" {
				ui.Text(entry.Err).Style(s.Of(monoLog, s.TextColor(theme.Danger), s.MaxLines(1)))
			} else if entry.Command != "" {
				ui.Text(entry.Command).Style(s.Of(monoLog, s.TextColor(theme.TextMuted), s.MaxLines(1)))
			}
		})
		icons.Icon("chevron-right").Style(s.Width(16), s.Height(16), s.TextColor(theme.TextMuted))
	})
}
