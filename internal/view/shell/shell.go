// Package shell draws the window's frame: the floating sidebar and the page
// area, laid out like the reference app (likaia/mise_gui).
package shell

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/icons"
	"mise-gui-go/internal/view/pages"
	"mise-gui-go/internal/view/theme"
)

var (
	root = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(theme.BG),
	)
	sidebar = s.Of(
		s.Width(292),
		s.Height(s.Fill),
		s.Padding(theme.Space6, theme.Space5),
		s.Gap(theme.Space4),
		s.Radius(28),
		s.Background(theme.BGSoft),
		s.BorderWidth(1),
		s.BorderColor(theme.Border),
	)
	sidebarSlot = s.Of(s.Padding(theme.Space4), s.Height(s.Fill))

	logo        = s.Of(s.Width(56), s.Height(56), s.Radius(18), s.Background(theme.BGDeep), s.Align(s.Center), s.Justify(s.Center))
	brand       = s.Of(s.FontSize(24), s.FontWeight(s.Bold), s.TextColor(theme.Text))
	brandTag    = s.Of(s.FontSize(theme.SizeBody), s.TextColor(theme.TextMuted))
	brandNote   = s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted), s.MaxLines(2))
	runtimePill = s.Of(
		s.Padding(4, 10), s.Radius(999),
		s.Background(theme.PanelMuted),
		s.TextColor(theme.TextMuted),
		s.FontSize(theme.SizeCaption),
	)

	navItem = s.Of(
		s.Width(s.Fill),
		s.Padding(theme.Space3),
		s.Gap(theme.Space3),
		s.Radius(18),
		s.TextColor(theme.Text),
		s.Hover(s.Background(theme.PanelMuted)),
	)
	navItemSelected = s.Of(navItem, s.Background(theme.PanelRaised))
	navIcon         = s.Of(
		s.Width(36), s.Height(36), s.Radius(12),
		s.Background(theme.PanelMuted),
		s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(theme.TextMuted),
	)
	navIconSelected = s.Of(navIcon, s.Background(theme.Accent), s.TextColor(theme.BGSoft))
	navLabel        = s.Of(s.FontSize(theme.SizeBodyLg), s.FontWeight(s.Semibold))
	navLabelOn      = s.Of(navLabel, s.TextColor(theme.Accent))
	navDesc         = s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted))

	footnote = s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted))
	content  = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(theme.Space6, theme.Space6, theme.Space6, 0),
		s.Gap(theme.Space4),
	)
	contentHeader = s.Of(s.Width(s.Fill), s.Gap(theme.Space2))
	h1            = s.Of(s.FontSize(30), s.FontWeight(s.Bold), s.TextColor(theme.Text), s.NoShrink(true), s.NoWrap(true))
	subtitle      = s.Of(s.FontSize(theme.SizeBody), s.TextColor(theme.TextMuted))
	refreshButton = s.Of(
		s.Height(34),
		s.Padding(theme.Space1, theme.Space3),
		s.Gap(theme.Space1),
		s.Radius(12),
		s.Background(theme.Panel),
		s.TextColor(theme.Text),
		s.BorderWidth(1),
		s.BorderColor(theme.Border),
		s.Hover(s.Background(theme.PanelRaised)),
	)
	themeSwitch = s.Of(
		s.Height(34),
		s.Padding(3),
		s.Gap(2),
		s.Radius(12),
		s.Background(theme.Panel),
		s.BorderWidth(1),
		s.BorderColor(theme.Border),
	)
	themeChoice = s.Of(
		s.Height(26),
		s.Padding(0, 10),
		s.Gap(theme.Space1),
		s.Radius(9),
		s.TextColor(theme.TextMuted),
		s.FontSize(theme.SizeCaption),
		s.Hover(s.Background(theme.PanelMuted)),
	)
	themeChoiceOn = s.Of(themeChoice, s.Background(theme.PanelRaised), s.TextColor(theme.Text))
)

// navItems is the sidebar's order: spec §6.0.
var navItems = []struct {
	id    string
	key   string
	icon  string
	descK string
}{
	{store.PageDashboard, "nav.dashboard", "layout-dashboard", "nav.dashboardDesc"},
	{store.PageTools, "nav.tools", "wrench", "nav.toolsDesc"},
	{store.PageProjects, "nav.projects", "folders", "nav.projectsDesc"},
	{store.PageConfig, "nav.config", "sliders-horizontal", "nav.configDesc"},
	{store.PageSettings, "nav.settings", "monitor", "nav.settingsDesc"},
}

// runtimes are the decorative pills under the brand, as the reference has.
var runtimes = []string{"Java", "Python", "Go", "Node"}

// View draws the frame. The caller starts app.Load once the view is mounted:
// reading mise here would make every test launch a process.
func View(app *store.App) {
	// Dynamic so the frame follows the language, which is read while drawing.
	ui.Dynamic(func() { view(app) })
	// The history dialog is mounted once over the whole frame; DialogFor
	// follows app.HistoryDetail itself.
	pages.HistoryDetailDialog(app)
	pages.ScanDirRiskDialog(app)
	pages.StructuredConfigDialog(app)
	pages.NewToolDialog(app)
	pages.ClearHistoryDialog(app)
}

func view(app *store.App) {
	// The gradient backdrop goes under everything and is cached: it never
	// changes, except with the theme.
	ui.ZStack().Style(root).Children(func() {
		backdrop()
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
			ui.Column().Style(sidebarSlot).Children(func() {
				sidePanel(app)
			})
			pageArea(app)
		})
	})
}

// backdrop paints the window's gradient, grid and glow, once.
func backdrop() {
	ui.Box().Style(root).Cache().Draw(func(p *ui.Painter, r ui.Rect) {
		p.FillGradient(r, ui.LinearGradient{
			Stops: []ui.GradientStop{
				{Color: theme.BackdropTop, At: 0},
				{Color: theme.BackdropMiddle, At: 0.55},
				{Color: theme.BackdropEnd, At: 1},
			},
			Angle: 135,
		}, 0)
		// A 40 DIP grid, barely there.
		grid := theme.BackdropGrid.Alpha(0.13)
		for x := float32(0); x < r.W; x += 40 {
			p.Line(r.X+x, r.Y, r.X+x, r.Y+r.H, 1, grid)
		}
		for y := float32(0); y < r.H; y += 40 {
			p.Line(r.X, r.Y+y, r.X+r.W, r.Y+y, 1, grid)
		}
	})
}

func sidePanel(app *store.App) {
	ui.Column().Style(sidebar).Children(func() {
		// Brand block.
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center)).Children(func() {
			ui.Row().Style(logo).Children(func() {
				icons.Icon("mgg-mark").Style(s.Width(34), s.Height(34), s.TextColor(theme.Accent))
			})
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("mise gui go").Style(brand)
				ui.Text(app.T("nav.brandSub")).Style(brandTag)
			})
		})
		ui.Text(app.T("nav.brandNote")).Style(brandNote)

		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space1), s.Wrap(true)).Children(func() {
			for _, name := range runtimes {
				ui.Text(name).Style(runtimePill)
			}
			ui.Text(app.T("nav.moreRuntimes")).Style(runtimePill)
		})

		// Navigation.
		ui.Column().Style(s.Gap(4)).Children(func() {
			for _, item := range navItems {
				id, key, icon, descK := item.id, item.key, item.icon, item.descK
				ui.Dynamic(func() {
					on := app.Page.Get() == id
					style := navItem
					iconStyle := navIcon
					labelStyle := navLabel
					if on {
						style = navItemSelected
						iconStyle = navIconSelected
						labelStyle = navLabelOn
					}
					ui.Row().Style(style).OnClick(func() { app.Page.Set(id) }).Children(func() {
						ui.Row().Style(iconStyle).Children(func() {
							icons.Icon(icon).Style(s.Width(18), s.Height(18))
						})
						ui.Column().Style(s.Gap(1), s.Grow(1)).Children(func() {
							ui.Text(app.T(key)).Style(labelStyle)
							ui.Text(app.T(descK)).Style(navDesc)
						})
					})
				})
			}
		})

		// Spacer, then the version, as the reference puts it at the bottom.
		ui.Box().Style(s.Grow(1))
		ui.Text(func() string {
			if v := app.Version; v != "" {
				return app.T("shell.version", v)
			}
			return app.T("shell.versionUnknown")
		}).Style(footnote)
	})
}

func pageArea(app *store.App) {
	ui.Column().Style(content).Children(func() {
		// The header wraps: where the window is narrow, the appearance
		// switch moves below the title rather than squeezing it into one
		// character per line.
		ui.Row().Style(
			s.Width(s.Fill), s.Gap(theme.Space3),
			s.Wrap(true), s.AlignSelf(s.Center),
		).Children(func() {
			ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(180)).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill), s.Gap(theme.Space3),
					s.Wrap(true), s.AlignSelf(s.Center),
				).Children(func() {
					ui.Text(func() string { return titleText(app) }).Style(h1)
					refreshPill(app)
				})
				ui.Text(func() string { return subtitleOf(app) }).Style(subtitle)
			})
			themeControl(app)
		})
		statusBanner(app)
		ui.Dynamic(func() {
			if app.MiseMissing.Get() {
				pages.Setup(app)
				return
			}
			switch app.Page.Get() {
			case store.PageTools:
				// The tools page splits the window in two: it fills the
				// room and its panes scroll on their own, so the split
				// keeps the height of the window rather than the height
				// of the listing.
				pages.Tools(app)
				return
			case store.PageConfig:
				// The config page is a file list beside an editor: it
				// fills the room too, and each part scrolls on its own.
				pages.Config(app)
				return
			}
			// The page itself scrolls: windows shrink, and the dashboard is
			// tall.
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				// Dynamic directly around the read: the scroll view's
				// children builder runs once, so the page switch has to
				// follow Page itself.
				ui.Dynamic(func() {
					switch app.Page.Get() {
					case store.PageDashboard:
						pages.Dashboard(app)
					case store.PageProjects:
						pages.Projects(app)
					case store.PageConfig:
						pages.Config(app)
					case store.PageSettings:
						pages.Settings(app)
					default:
						pages.Placeholder(app, app.Page.Get())
					}
				})
			})
		})
	})
}

// refreshPill is the small pill next to the page title.
func refreshPill(app *store.App) {
	ui.Row().Style(refreshButton).OnClick(func() {
		if !app.Loading.Get() {
			app.Load()
		}
	}).Children(func() {
		icons.Icon("refresh-cw").Style(s.Width(14), s.Height(14), s.TextColor(theme.TextMuted))
		ui.Text(func() string {
			if app.Loading.Get() {
				return app.T("shell.refreshing")
			}
			return app.T("shell.refresh")
		}).Style(s.FontSize(theme.SizeCaption), s.TextColor(theme.Text))
	})
}

// themeControl is the segmented appearance switch of the reference app.
func themeControl(app *store.App) {
	choices := []struct {
		value string
		key   string
		icon  string
	}{
		{store.ThemeSystem, "settings.system", "monitor"},
		{store.ThemeLight, "settings.light", "sun"},
		{store.ThemeDark, "settings.dark", "moon"},
	}
	ui.Dynamic(func() {
		ui.Row().Style(themeSwitch).Children(func() {
			for _, c := range choices {
				value := c.value
				icon, key := c.icon, c.key
				ui.Dynamic(func() {
					style := themeChoice
					if app.Theme.Get() == value {
						style = themeChoiceOn
					}
					ui.Row().Style(style).OnClick(func() { app.SetTheme(value) }).Children(func() {
						icons.Icon(icon).Style(s.Width(13), s.Height(13))
						ui.Text(app.T(key)).Style(s.FontSize(theme.SizeCaption))
					})
				})
			}
		})
	})
}

// statusBanner shows a failed read, a failed action, or how fresh the numbers
// are.
func statusBanner(app *store.App) {
	ui.Dynamic(func() {
		if app.MiseMissing.Get() {
			return
		}
		if msg := app.Error.Get(); msg != "" {
			ui.Row().Style(
				s.Width(s.Fill), s.Padding(theme.Space3), s.Radius(theme.RadiusButton),
				s.Background(theme.Panel), s.BorderWidth(1), s.BorderColor(theme.Danger),
			).Children(func() {
				ui.Text(msg).Style(s.TextColor(theme.Danger), s.FontSize(theme.SizeBody))
			})
			return
		}
		// A write action's failure lives in its own signal, so the dashboard's
		// background reads cannot wipe it after five seconds.
		if msg := app.ActionError.Get(); msg != "" {
			ui.Row().Style(
				s.Width(s.Fill), s.Padding(theme.Space3), s.Radius(theme.RadiusButton),
				s.Background(theme.Panel), s.BorderWidth(1), s.BorderColor(theme.Danger),
			).Children(func() {
				ui.Text(msg).Style(s.TextColor(theme.Danger), s.FontSize(theme.SizeBody))
			})
			return
		}
		if msg := app.Notice.Get(); msg != "" {
			ui.Row().Style(
				s.Width(s.Fill), s.Padding(theme.Space3), s.Radius(theme.RadiusButton),
				s.Background(theme.Panel), s.BorderWidth(1), s.BorderColor(theme.Info),
			).Children(func() {
				ui.Text(msg).Style(s.TextColor(theme.Info), s.FontSize(theme.SizeBody))
			})
			return
		}
		if at := app.CheckedAt.Get(); at != "" && !app.Loading.Get() {
			ui.Text(app.T("shell.checkedAt", at)).Style(footnote)
		}
	})
}

// titleOf maps a page to its title key.
func titleOf(page string) string { return "title." + page }

func subtitleOf(app *store.App) string {
	if app.MiseMissing.Get() {
		return app.T("sub.setup")
	}
	page := app.Page.Get()
	key := "sub." + page
	if t := app.T(key); t != key {
		return t
	}
	return app.T("sub.dashboard")
}

// titleText is the page title in the current language.
func titleText(app *store.App) string {
	if app.MiseMissing.Get() {
		return app.T("title.setup")
	}
	page := app.Page.Get()
	key := titleOf(page)
	if t := app.T(key); t != key {
		return t
	}
	return app.T("title.dashboard")
}
