package pages

import (
	"sort"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/theme"
)

var (
	projectCard = s.Of(
		s.Padding(theme.Space5), s.Gap(theme.Space2),
		s.Radius(theme.RadiusCard),
		s.Background(theme.Panel),
		s.BorderWidth(1), s.BorderColor(theme.Border),
	)
	// The cards lay out as a grid that fits as many as the room holds: a
	// narrow window gets one card on a line, a wide one two.
	projectRow  = s.Of(s.Width(s.Fill), s.Columns(s.RepeatAutoFit(s.Fr(1).Min(320))), s.Gap(theme.Space4))
	projectName = s.Of(s.FontSize(theme.SizeH3), s.FontWeight(s.Bold), s.TextColor(theme.Text))
	projectPath = s.Of(
		s.FontSize(theme.SizeCaption),
		s.TextColor(theme.TextMuted),
		s.SingleLine(true),
	)
	chipRow = s.Of(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Start))
	chip    = s.Of(s.Padding(2, 8), s.Radius(999), s.Background(theme.PanelMuted), s.TextColor(theme.TextMuted), s.FontSize(theme.SizeCaption))
	chipAcc = s.Of(chip, s.TextColor(theme.Accent))
	dirChip = s.Of(
		s.Height(28), s.Padding(theme.Space1, theme.Space3), s.Radius(999),
		s.Background(theme.PanelMuted), s.TextColor(theme.Text),
		s.FontSize(theme.SizeCaption), s.MaxWidth(220), s.SingleLine(true),
	)
	cardFoot = s.Of(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center))
)

// Projects is the projects page of spec §6.5: the scan roots, then one card
// per project with the versions it asks for.
func Projects(app *store.App) {
	// Dynamic, not the shell's body: the page redraws itself when the
	// language changes, wherever it is mounted.
	ui.Dynamic(func() { projectsView(app) })
}

func projectsView(app *store.App) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		// An action staged here (a version picked for a project) confirms in
		// the same bar the tools page uses. It comes first, so the bar is in
		// sight when the action is staged.
		actionBar(app)

		ui.Column().Style(settingsCard).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center)).Children(func() {
				ui.Text(app.T("projects.scanDirs")).Style(s.Of(sectionHi, s.Grow(1)))
				ui.Button(app.T("projects.addDir")).Style(actionButton).OnClick(func() { addScanDir(app) })
				ui.Button(app.T("projects.scan")).Style(actionButton).OnClick(func() { app.ScanProjects() })
			})

			ui.Dynamic(func() {
				dirs := app.ScanDirs()
				if len(dirs) == 0 {
					ui.Text(app.T("projects.noDirs")).Style(body)
					return
				}
				// The roots wrap: several of them would run past the
				// card's edge.
				ui.Row().Style(s.Of(chipRow, s.Wrap(true))).Children(func() {
					for _, dir := range dirs {
						remove := dir
						enabled := app.ScanDirEnabled(dir)
						ui.Row().Style(s.Gap(theme.Space1), s.AlignSelf(s.Center)).Children(func() {
							ui.Text(dir).Style(dirChip)
							label := app.T("projects.pause")
							if !enabled {
								label = app.T("projects.enable")
							}
							ui.Button(label).Style(rowButton).OnClick(func() {
								app.SetScanDirEnabled(remove, !enabled)
							})
							ui.Button("×").Style(rowButton).OnClick(func() { app.RemoveScanDir(remove) })
						})
					}
				})
			})

			ui.Dynamic(func() {
				if !app.Scanning.Get() {
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center)).Children(func() {
					ui.Text(func() string {
						done, total := app.ScanDone.Get(), app.ScanTotal.Get()
						if total == 0 {
							return app.T("projects.scanning", done)
						}
						return app.T("projects.reading", done, total)
					}).Style(s.Of(body, s.Grow(1)))
					ui.Button(app.T("tools.cancel")).Style(actionButton).OnClick(func() { app.CancelScan() })
				})
			})
		})

		if len(app.Projects()) > 0 {
			ui.TextInput(app.ProjectSearch).Placeholder(app.T("projects.search")).
				Style(s.Width(320))
		}

		ui.Dynamic(func() {
			projects := filterProjects(app)
			if len(projects) == 0 {
				if !app.Scanning.Get() && !app.Loaded.Get() {
					return
				}
				if strings.TrimSpace(app.ProjectSearch.Get()) != "" {
					ui.Text(app.T("projects.noMatch")).Style(body)
					return
				}
				ui.Text(app.T("projects.empty")).Style(body)
				return
			}
			// One grid holds every card: it fits as many on a line as the
			// room allows, rather than pairs that overflow a narrow window.
			ui.Box().Style(projectRow).Children(func() {
				for _, p := range projects {
					projectCardAt(app, p)
				}
			})
		})
	})
}

// projectCardAt draws one project card.
// filterProjects narrows the cards by the search box, matching the project
// name or its path.
func filterProjects(app *store.App) []store.ProjectCoverage {
	all := app.Projects()
	q := strings.ToLower(strings.TrimSpace(app.ProjectSearch.Get()))
	out := make([]store.ProjectCoverage, 0, len(all))
	for _, p := range all {
		if q != "" &&
			!strings.Contains(strings.ToLower(p.Project.Name), q) &&
			!strings.Contains(strings.ToLower(p.Project.Dir), q) {
			continue
		}
		out = append(out, p)
	}
	// The projects worth looking at first are the ones overriding the most;
	// name breaks ties so the order does not jump between scans.
	sort.SliceStable(out, func(i, j int) bool {
		if a, b := out[i].OverrideCount(), out[j].OverrideCount(); a != b {
			return a > b
		}
		return out[i].Project.Name < out[j].Project.Name
	})
	return out
}

func projectCardAt(app *store.App, p store.ProjectCoverage) {
	dir := p.Project.Dir
	ui.Column().Style(projectCard).Children(func() {
		ui.Text(p.Project.Name).Style(projectName)
		ui.Text(dir).Style(projectPath)

		if p.Err != "" {
			ui.Text(p.Err).Style(s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.Danger), s.MaxLines(2)))
			ui.Row().Style(s.AlignSelf(s.Start)).Children(func() {
				if looksUntrusted(p.Err) {
					ui.Button(app.T("projects.trust")).Style(rowButton).OnClick(func() {
						app.PrepareTrust(dir, p.ConfigPath())
					})
				}
				ui.Button(app.T("projects.retry")).Style(rowButton).OnClick(func() { app.RescanProject(dir) })
			})
		} else if len(p.Tools) == 0 {
			ui.Text(app.T("projects.noTools")).Style(s.Of(body, s.FontSize(theme.SizeCaption)))
		} else {
			// The chips wrap: a project asking for many tools would run
			// them past the card's edge.
			ui.Row().Style(s.Of(chipRow, s.Wrap(true))).Children(func() {
				for _, t := range p.Tools {
					style := chip
					if t.Overrides {
						style = chipAcc
					}
					ui.Text(t.Name + "@" + t.Requested).Style(style)
				}
			})
		}

		ui.Row().Style(cardFoot).Children(func() {
			ui.Text(app.T("projects.overrides", p.OverrideCount())).Style(s.Of(body, s.Grow(1)))
			ui.Button(app.T("projects.adjust")).Style(rowButton).OnClick(func() {
				if app.ProjectPanel.Get() == dir {
					app.CloseProjectPanel()
					return
				}
				app.OpenProjectPanel(dir)
			})
			ui.Button(app.T("projects.open")).Style(actionButton).OnClick(func() {
				mygo.Shell.ShowItemInFolder(dir)
			})
		})

		ui.Dynamic(func() {
			if app.ProjectPanel.Get() == dir {
				versionPicker(app, p)
			}
		})
	})
}

// versionPicker lists the installed versions of the project's tools; picking
// one stages `use --path`, which the confirm bar below the cards shows.
func versionPicker(app *store.App, p store.ProjectCoverage) {
	dir := p.Project.Dir
	ui.Column().Style(
		s.Width(s.Fill), s.Gap(theme.Space2), s.Padding(theme.Space3),
		s.Radius(theme.RadiusInput), s.Background(theme.PanelMuted),
	).Children(func() {
		ui.Text(app.T("projects.pickVersion")).
			Style(s.Of(body, s.FontSize(theme.SizeCaption)))
		if len(p.Tools) == 0 {
			ui.Text(app.T("projects.noTools")).Style(body)
			return
		}
		for _, tool := range p.Tools {
			name := tool.Name
			// The versions wrap: a tool with many of them would run past
			// the panel's edge.
			ui.Row().Style(
				s.Width(s.Fill), s.Gap(theme.Space2),
				s.Wrap(true), s.AlignSelf(s.Center),
			).Children(func() {
				ui.Text(name).Style(s.Of(chip, s.MinWidth(90)))
				installed := app.InstalledVersions(name)
				if len(installed) == 0 {
					ui.Text(app.T("projects.noInstalled")).
						Style(s.Of(body, s.FontSize(theme.SizeCaption)))
					return
				}
				for _, v := range installed {
					version := v.Version
					ui.Button(version).Style(rowButton).OnClick(func() {
						app.PrepareUseProject(dir, name, version)
					})
				}
			})
		}
	})
}

// looksUntrusted keeps the trust button tied to mise's own diagnosis.
func looksUntrusted(msg string) bool {
	return strings.Contains(strings.ToLower(msg), "trust")
}

// ScanDirRiskDialog asks before walking a drive root or another huge tree.
func ScanDirRiskDialog(app *store.App) {
	ui.DialogFor(app.PendingScanDir, func(path string, panel ui.Element) {
		if path == "" {
			return
		}
		panel.Style(s.Width(560), s.Gap(theme.Space3))
		ui.Text(app.T("scan.riskTitle")).Style(sectionHi)
		ui.Text(path).Style(s.Of(mono, s.TextColor(theme.Warning)))
		ui.Text(app.T("scan.riskMessage")).Style(body)
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Justify(s.End)).Children(func() {
			ui.Button(app.T("tools.cancel")).Style(actionButton).OnClick(func() { app.CancelPendingScanDir() })
			ui.Button(app.T("scan.addAnyway")).Style(actionButton).OnClick(func() { app.ConfirmPendingScanDir() })
		})
	})
}

// addScanDir asks for a folder and adds it to the scan roots. The dialog
// blocks, so it runs off the main thread and posts its result back; the title
// is translated before the goroutine, as signals are not for it.
func addScanDir(app *store.App) {
	title := app.T("projects.addDirDialog")
	c := ui.Current()
	go func() {
		dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:     title,
			Directory: true,
		})
		if err != nil || len(dirs) == 0 {
			return
		}
		dir := dirs[0]
		c.Post(func() { app.AskAddScanDir(dir) })
	}()
}
