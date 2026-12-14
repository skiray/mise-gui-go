package pages

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
	"mise-gui-go/internal/sysinfo"
	"mise-gui-go/internal/view/icons"
	"mise-gui-go/internal/view/theme"
)

var (
	dashColumn = s.Of(s.Width(s.Fill), s.Gap(theme.Space5))

	heroCard = s.Of(
		s.Width(s.Fill), s.Padding(theme.Space6), s.Gap(theme.Space4),
		s.Radius(theme.RadiusCard),
		s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
	)
	heroTitle  = s.Of(s.FontSize(theme.SizeH3), s.FontWeight(s.Semibold), s.TextColor(theme.Text))
	heroValue  = s.Of(s.FontSize(34), s.FontWeight(s.Bold), s.TextColor(theme.Info))
	heroChip   = s.Of(s.Padding(4, 10), s.Radius(999), s.Background(theme.PanelMuted), s.TextColor(theme.TextMuted), s.FontSize(theme.SizeCaption))
	heroBlock  = s.Of(s.Grow(1), s.Padding(theme.Space3, theme.Space4), s.Gap(2), s.Radius(theme.RadiusInput), s.Background(theme.PanelMuted))
	heroRow    = s.Of(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Start))
	blockLabel = s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted))
	blockValue = s.Of(s.FontSize(theme.SizeBody), s.FontWeight(s.Semibold), s.TextColor(theme.Text))

	// The metric cards lay out as a grid that fits as many of them as the
	// room holds: a narrow window gets two cards on a line, a wide one four.
	metricRow  = s.Of(s.Width(s.Fill), s.Columns(s.RepeatAutoFit(s.Fr(1).Min(220))), s.Gap(theme.Space4))
	metricCard = s.Of(
		s.Padding(theme.Space5), s.Gap(theme.Space2),
		s.Radius(theme.RadiusCard),
		s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
		s.Hover(s.Background(theme.PanelRaised)),
	)
	metricIcon     = s.Of(s.Width(34), s.Height(34), s.Radius(12), s.Background(theme.PanelMuted), s.Align(s.Center), s.Justify(s.Center), s.TextColor(theme.TextMuted))
	metricIconGood = s.Of(metricIcon, s.TextColor(theme.Accent))
	metricTitle    = s.Of(s.FontSize(theme.SizeBodyLg), s.FontWeight(s.Semibold), s.TextColor(theme.Text))
	metricValue    = s.Of(s.FontSize(32), s.FontWeight(s.Bold), s.TextColor(theme.Text))
	metricValueAcc = s.Of(metricValue, s.TextColor(theme.Accent))
	metricNote     = s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted))

	sectionTitle = s.Of(s.FontSize(theme.SizeH3), s.FontWeight(s.Semibold), s.TextColor(theme.Text))
	linkText     = s.Of(s.FontSize(theme.SizeBody), s.TextColor(theme.Info))

	activityRow = s.Of(
		s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space3),
		s.Radius(theme.RadiusInput), s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
	)
	dot     = s.Of(s.Width(8), s.Height(8), s.Radius(4), s.Background(theme.Accent))
	dotFail = s.Of(dot, s.Background(theme.Danger))
	monoLog = s.Of(s.Font("Consolas, JetBrains Mono, monospace"), s.FontSize(theme.SizeCaption), s.TextColor(theme.Text))
)

// Dashboard draws the environment overview, laid out like the reference app:
// a system card, metric cards and the recent activity feed.
func Dashboard(app *store.App) {
	ui.Dynamic(func() { dashboardView(app) })
}

func dashboardView(app *store.App) {
	app.LoadSystem()
	app.LoadDiskUsage()
	// Read the state here, inside the page's Dynamic, so a change re-runs the
	// page; the builders below take plain values.
	toolCount := app.ToolCount.Get()
	versionCount := app.VersionCount.Get()
	outdated := app.OutdatedCount.Get()
	disk := app.DiskUsage.Get()
	diskBusy := app.DiskBusy.Get()
	miseVersion := app.MiseVersion.Get()
	miseDetail := app.MiseVersionDetail.Get()
	info := app.System.Get()
	projects := app.Projects()

	ui.Column().Style(dashColumn).Children(func() {
		// The staged action comes first: the bar that confirms or drops it
		// must be in sight when the action is staged, not below the fold.
		// The metric cards stage actions ("全部升级", "升级 mise"), so the
		// bar must be on this page, not only where the tools and projects
		// pages mount it.
		actionBar(app)
		systemCard(app, info, disk, diskBusy)
		ui.Row().Style(metricRow).Children(func() {
			metricCardAt(app, "wrench", app.T("dash.tools"),
				fmt.Sprintf("%d", toolCount),
				app.T("dash.versions", versionCount), metricValue, func() {
					app.Page.Set(store.PageTools)
				})
			metricCardAt(app, "refresh-cw", app.T("dash.outdated"),
				fmt.Sprintf("%d", outdated),
				app.T("dash.outdatedNote"), metricValueAcc, func() {
					app.Page.Set(store.PageTools)
				}, func() {
					if outdated == 0 {
						return
					}
					ui.Row().Style(s.AlignSelf(s.Start)).Children(func() {
						ui.Button(app.T("tools.upgradeAll")).Style(rowButton).OnClick(func() {
							app.PrepareUpgrade("", false)
						})
					})
				})
			metricCardAt(app, "folders", app.T("dash.projects"),
				projectCountText(app, projects), projectNoteText(app, projects), metricValue, func() {
					app.Page.Set(store.PageProjects)
				})
			metricCardAt(app, "monitor", app.T("dash.miseVersion"),
				miseVersion, miscDetailText(app, miseDetail), metricValue, nil)
		})
		ui.Dynamic(func() {
			miseBusy := app.MiseUpdateBusy.Get()
			miseAvailable := app.MiseUpdateAvailable.Get()
			miseLatest := app.MiseLatest.Get()
			miseUpdateCard(app, miseBusy, miseAvailable, miseLatest)
			if app.AppUpdatesEnabled() {
				appBusy := app.AppUpdateBusy.Get()
				appAvailable := app.AppUpdateAvailable.Get()
				appChecked := app.AppUpdateChecked.Get()
				appVersion := app.AppUpdateVersion.Get()
				appErr := app.AppUpdateError.Get()
				appUpdateCard(app, appBusy, appAvailable, appChecked, appVersion, appErr)
			}
		})
		nextStep(app, toolCount, len(projects))
		recentActivities(app)
	})
}

// miseUpdateCard checks the GitHub release and offers the one-click self
// update. The check is manual so opening the dashboard never waits on network.
func miseUpdateCard(app *store.App, busy, available bool, latest string) {
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(theme.Space4), s.Gap(theme.Space2),
		s.Radius(theme.RadiusPanel), s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.AlignSelf(s.Center)).Children(func() {
			ui.Text(app.T("dash.miseUpdate")).Style(s.Of(sectionTitle, s.Grow(1)))
			switch {
			case busy:
				ui.Text(app.T("dash.miseUpdateBusy")).Style(metricNote)
			case available:
				ui.Button(app.T("dash.miseUpdateUpgrade")).Style(rowButton).OnClick(func() { app.PrepareMiseUpdate() })
			case latest != "":
				ui.Text(app.T("dash.miseUpdateLatest", latest)).Style(metricNote)
			default:
				ui.Button(app.T("dash.miseUpdateCheck")).Style(rowButton).OnClick(func() { app.CheckMiseUpdate() })
			}
		})
		if available {
			ui.Text(app.T("dash.miseUpdateReady", latest)).
				Style(s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.Accent)))
		}
	})
}

func appUpdateCard(app *store.App, busy, available, checked bool, version, errText string) {
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(theme.Space4), s.Gap(theme.Space2),
		s.Radius(theme.RadiusPanel), s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.AlignSelf(s.Center)).Children(func() {
			ui.Text(app.T("dash.appUpdate")).Style(s.Of(sectionTitle, s.Grow(1)))
			switch {
			case busy:
				ui.Text(app.T("dash.appUpdateBusy")).Style(metricNote)
			case available:
				ui.Button(app.T("dash.appUpdateInstall")).Style(rowButton).OnClick(func() { app.InstallAppUpdate() })
			case checked:
				ui.Text(app.T("dash.appUpdateLatest")).Style(metricNote)
			default:
				ui.Button(app.T("dash.appUpdateCheck")).Style(rowButton).OnClick(func() { app.CheckAppUpdate() })
			}
		})
		if available {
			ui.Text(app.T("dash.appUpdateReady", version)).
				Style(s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.Accent)))
		}
		if errText != "" {
			ui.Text(errText).Style(s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.Danger), s.MaxLines(2)))
		}
	})
}

// miscDetailText is the note under the mise version: where it runs and when it
// was built, as `mise --version` prints them.
func miscDetailText(app *store.App, detail string) string {
	if detail == "" {
		return app.T("dash.engine")
	}
	return detail
}

// systemCard is the "当前系统" card of the reference dashboard.
func systemCard(app *store.App, info sysinfo.Info, disk int64, busy bool) {
	ui.Column().Style(heroCard).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.AlignSelf(s.Center)).Children(func() {
			ui.Row().Style(metricIcon).Children(func() {
				icons.Icon("laptop").Style(s.Width(18), s.Height(18))
			})
			ui.Text(app.T("dash.system")).Style(heroTitle)
		})
		ui.Text(func() string {
			if info.OSName == "" {
				return app.T("dash.systemBusy")
			}
			return info.OSName
		}).Style(heroValue)
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Wrap(true)).Children(func() {
			if info.Build != "" {
				ui.Text(app.T("dash.build", info.Build)).Style(heroChip)
			}
			if info.Arch != "" {
				ui.Text(app.T("dash.arch", info.Arch)).Style(heroChip)
			}
			ui.Text(func() string {
				if busy && disk == 0 {
					return app.T("dash.spaceBusy")
				}
				return app.T("dash.miseDisk", store.HumanBytes(disk))
			}).Style(heroChip)
		})
		ui.Column().Style(heroBlock).Children(func() {
			ui.Text(app.T("dash.cpu")).Style(blockLabel)
			ui.Text(nonEmpty(info.CPU, "—")).Style(blockValue)
		})
		ui.Row().Style(heroRow).Children(func() {
			ui.Column().Style(heroBlock).Children(func() {
				ui.Text(app.T("dash.memory")).Style(blockLabel)
				ui.Text(app.T("dash.memValue", store.HumanGB(info.MemoryAvailable), store.HumanGB(info.MemoryTotal))).Style(blockValue)
			})
			ui.Column().Style(heroBlock).Children(func() {
				ui.Text(app.T("dash.disk")).Style(blockLabel)
				ui.Text(app.T("dash.diskValue", store.HumanGB(info.DiskFree), store.HumanGB(info.DiskTotal))).Style(blockValue)
			})
		})
	})
}

// metricCardAt draws one metric card; onOpen nil means the card does not go
// anywhere and gets no arrow.
func metricCardAt(app *store.App, icon, title, value, note string, valueStyle s.Attr, onOpen func(), extra ...func()) {
	col := ui.Column().Style(metricCard).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.AlignSelf(s.Center)).Children(func() {
			ui.Row().Style(metricIcon).Children(func() {
				icons.Icon(icon).Style(s.Width(16), s.Height(16))
			})
			ui.Text(title).Style(s.Of(metricTitle, s.Grow(1)))
			if onOpen != nil {
				icons.Icon("arrow-right").Style(s.Width(16), s.Height(16), s.TextColor(theme.TextMuted))
			}
		})
		ui.Text(value).Style(valueStyle)
		ui.Text(note).Style(metricNote)
		for _, fn := range extra {
			fn()
		}
	})
	if onOpen != nil {
		col.OnClick(onOpen)
	}
}

// projectCountText is the 项目覆盖 value: a number, or "无覆盖" when nothing
// overrides.
func projectCountText(app *store.App, projects []store.ProjectCoverage) string {
	if len(projects) == 0 {
		return "—"
	}
	n := 0
	for _, p := range projects {
		if p.OverrideCount() > 0 {
			n++
		}
	}
	if n == 0 {
		return app.T("dash.noOverride")
	}
	return app.T("dash.overrideCount", n)
}

// projectNoteText says how many projects the last scan looked at.
func projectNoteText(app *store.App, projects []store.ProjectCoverage) string {
	if len(projects) == 0 {
		return app.T("dash.noScan")
	}
	return app.T("dash.scanned", len(projects))
}

// nextStep keeps the guidance the earlier design had, in a plainer card.
func nextStep(app *store.App, toolCount, projectCount int) {
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(theme.Space5), s.Gap(theme.Space2),
		s.Radius(theme.RadiusCard), s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
	).Children(func() {
		ui.Text(app.T("dash.next")).Style(sectionTitle)
		ui.Text(func() string {
			if app.Error.Get() != "" || app.ActionError.Get() != "" {
				return app.T("dash.nextError")
			}
			if app.Loaded.Get() && toolCount == 0 {
				return app.T("dash.nextEmpty")
			}
			if projectCount > 0 {
				return app.T("dash.nextProjectsHave")
			}
			return app.T("dash.nextProjects")
		}).Style(metricNote)
	})
}

// recentActivities is the "最近活动" feed with its "查看全部" link.
func recentActivities(app *store.App) {
	ui.Column().Style(s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center)).Children(func() {
			ui.Text(app.T("dash.recent")).Style(s.Of(sectionTitle, s.Grow(1)))
			ui.Row().Style(s.Gap(4), s.AlignSelf(s.Center)).OnClick(func() {
				app.Page.Set(store.PageSettings)
			}).Children(func() {
				icons.Icon("chevron-right").Style(s.Width(14), s.Height(14), s.TextColor(theme.Info))
				ui.Text(app.T("dash.viewAll")).Style(linkText)
			})
		})
		ui.Dynamic(func() {
			entries := app.History()
			if len(entries) == 0 {
				ui.Text(app.T("dash.noRecent")).Style(metricNote)
				return
			}
			if len(entries) > 5 {
				entries = entries[:5]
			}
			for _, e := range entries {
				HistoryRow(app, e)
			}
		})
	})
}

// nonEmpty is a small fallback helper.
func nonEmpty(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
