package pages

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/theme"
)

var (
	toolsSplit = s.Of(s.Width(s.Fill), s.Grow(1))

	// paneBody is the panel's look; pane adds the size to it.
	paneBody = s.Of(
		s.Padding(theme.Space4),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusPanel),
		s.Background(theme.Panel),
		s.BorderWidth(1),
		s.BorderColor(theme.Border),
	)
	pane = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		paneBody,
	)
	paneTitle = s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted))

	toolRow = s.Of(
		s.Width(s.Fill),
		s.Padding(theme.Space3),
		s.Radius(theme.RadiusButton),
		s.TextColor(theme.Text),
		s.Hover(s.Background(theme.PanelRaised)),
	)
	toolRowSelected = s.Of(toolRow,
		s.Background(theme.PanelRaised),
		s.TextColor(theme.Accent),
	)
	toolName  = s.Of(s.FontSize(theme.SizeBodyLg), s.FontWeight(s.Semibold))
	toolMeta  = s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted))
	detailH2  = s.Of(s.FontSize(theme.SizeH2), s.FontWeight(s.Bold), s.TextColor(theme.Text))
	detailSub = s.Of(s.FontSize(theme.SizeBody), s.TextColor(theme.TextMuted))
	// kept is for a short label that must not be squeezed: a Chinese word
	// would break into one character per line if the row were too narrow.
	kept = s.Of(s.NoShrink(true), s.NoWrap(true))

	versionRow = s.Of(
		s.Width(s.Fill),
		s.Padding(theme.Space3),
		s.Gap(theme.Space3),
		s.Wrap(true),
		s.Radius(theme.RadiusInput),
		s.Background(theme.PanelRaised),
	)
	versionNum  = s.Of(s.FontSize(theme.SizeBodyLg), s.FontWeight(s.Semibold), s.TextColor(theme.Text))
	badgeActive = s.Of(
		s.Padding(2, 8), s.Radius(999),
		s.Background(theme.PanelMuted),
		s.TextColor(theme.Accent),
		s.FontSize(theme.SizeCaption),
		s.NoShrink(true), s.NoWrap(true),
	)
	badgeMuted = s.Of(badgeActive, s.TextColor(theme.TextMuted))
	badgeWarn  = s.Of(badgeActive, s.TextColor(theme.Warning))
)

// Tools is the tools page of spec §6.3: a list of tool names on the left, the
// versions of the selected one on the right.
func Tools(app *store.App) {
	// Dynamic, not the shell's body: the page redraws itself when the
	// language changes, wherever it is mounted.
	ui.Dynamic(func() { toolsView(app) })
}

func toolsView(app *store.App) {
	// Grow, not Fill: the page takes the room the shell leaves it, and the
	// split below it takes what is left.
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Gap(theme.Space3)).Children(func() {
		actionBar(app)
		ui.Split(app.ToolsSplit,
			func() { toolList(app) },
			func() { toolDetail(app) },
		).
			// The list column may be dragged, but it keeps a width that
			// shows the tool names and leaves the detail pane room.
			Limits(ui.SplitLimits{FirstMin: 180, FirstMax: 460}).
			Style(toolsSplit)
	})
}

func toolList(app *store.App) {
	ui.Column().Style(pane).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.AlignSelf(s.Center)).Children(func() {
			ui.Text(app.T("tools.title")).Style(s.Of(paneTitle, s.Grow(1)))
			ui.Button(app.T("tools.installTool")).Style(rowButton).OnClick(func() { app.OpenNewToolDialog() })
		})
		// The list scrolls on its own: a long listing does not push the
		// detail pane off the window.
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Dynamic(func() {
				tools := app.Tools()
				if len(tools) == 0 {
					ui.Text(func() string {
						if app.Loading.Get() {
							return app.T("tools.loading")
						}
						return app.T("tools.empty")
					}).Style(toolMeta)
					return
				}
				ui.For(app.Tools, func(t store.Tool) string { return t.Name }, func(t store.Tool) {
					name := t.Name
					ui.Dynamic(func() {
						style := toolRow
						if app.Selected.Get() == name {
							style = toolRowSelected
						}
						ui.Row().Style(style).OnClick(func() { app.Select(name) }).Children(func() {
							ui.Text(name).Style(s.Of(toolName, s.Grow(1)))
							ui.Text(versionCountLabel(app, t)).Style(s.Of(toolMeta, kept))
						})
					})
				})
			})
		})
	})
}

// versionCountLabel is the small right-hand note of a tool row.
func versionCountLabel(app *store.App, t store.Tool) string {
	if n := t.InstalledCount(); n > 0 {
		return app.T("tools.installedN", n)
	}
	return app.T("tools.notInstalled")
}

func toolDetail(app *store.App) {
	ui.Column().Style(pane).Children(func() {
		ui.Dynamic(func() {
			name := app.Selected.Get()
			tool, ok := app.Tool(name)
			if !ok {
				ui.Text(app.T("tools.pickTool")).Style(detailSub)
				return
			}

			// The name and the actions are two lines: the actions wrap
			// onto more where the pane is narrow, rather than running past
			// its edge.
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center)).Children(func() {
					ui.Column().Style(s.Gap(theme.Space1), s.Grow(1)).Children(func() {
						ui.Text(tool.Name).Style(detailH2)
						ui.Text(activeLabel(app, tool)).Style(detailSub)
					})
				})
				ui.Row().Style(
					s.Width(s.Fill), s.Gap(theme.Space2),
					s.Wrap(true), s.AlignSelf(s.Start),
				).Children(func() {
					ui.Button(app.T("tools.installNew")).Style(actionButton).OnClick(func() {
						app.Notice.Set("")
						app.LoadRemote(tool.Name)
					})
					ui.Button(app.T("tools.upgrade")).Style(actionButton).OnClick(func() {
						app.PrepareUpgrade(tool.Name, false)
					})
					ui.Button(app.T("tools.upgradeBump")).Style(actionButton).OnClick(func() {
						app.PrepareUpgrade(tool.Name, true)
					})
					ui.Button(app.T("tools.prune")).Style(actionButton).OnClick(func() {
						app.LoadPrunable()
						app.PreparePrune()
					})
					if tool.InstalledCount() > 0 {
						ui.Button(app.T("tools.uninstallTool")).Style(actionButton).OnClick(func() {
							app.PrepareUninstallTool(tool.Name)
						})
					}
				})
			})

			ui.Show(func() bool { return app.PruneList.Get() != "" }, func() {
				ui.Column().Style(
					s.Width(s.Fill), s.Gap(theme.Space1), s.Padding(theme.Space3),
					s.Radius(theme.RadiusInput), s.Background(theme.PanelMuted),
				).Children(func() {
					ui.Text(app.T("tools.prunePreview")).Style(paneTitle)
					ui.Text(func() string { return app.PruneList.Get() }).
						Style(s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted)))
				})
			})

			// The versions scroll on their own: a long list does not push
			// the pane's head out of sight.
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Show(func() bool { return app.RemoteTools.Get() == tool.Name }, func() {
					installPanel(app, tool.Name)
				})

				ui.Text(app.T("tools.versions")).Style(paneTitle)
				if len(tool.Versions) == 0 {
					ui.Text(app.T("tools.noVersions")).Style(toolMeta)
					return
				}
				for _, v := range tool.Versions {
					versionLine(app, tool.Name, v)
				}
			})
		})
	})
}

// versionLine draws one version of the selected tool.
func versionLine(app *store.App, tool string, v mise.ToolVersion) {
	version := v.Version
	// Two records of one version come from two backends: mise only tells them
	// apart by install path.
	hint := ""
	if t, ok := app.Tool(tool); ok {
		hint = t.BackendHint(v)
	}
	// One line that wraps: the version, its badges and its actions share a
	// row where there is room, and the actions move to the next line where
	// there is not, instead of running past the pane's edge.
	ui.Row().Style(versionRow).Children(func() {
		ui.Text(v.Version).Style(versionNum)
		if hint != "" {
			ui.Text(hint).Style(badgeMuted)
		}
		if v.Active {
			ui.Text(app.T("tools.active")).Style(badgeActive)
		}
		if !v.Installed {
			ui.Text(app.T("tools.notInstalled")).Style(badgeWarn)
		}
		if v.RequestedVersion != "" {
			ui.Text(app.T("tools.requested", v.RequestedVersion)).Style(s.Of(toolMeta, kept))
		}
		if src := v.Source["type"]; src != "" {
			ui.Text(src).Style(badgeMuted)
		}
		if v.Installed {
			ui.Button(app.T("tools.setGlobal")).Style(rowButton).OnClick(func() { app.PrepareUseGlobal(tool, version) })
			ui.Button(app.T("tools.uninstall")).Style(rowButton).OnClick(func() {
				app.PrepareUninstall(tool, version, v.RequestedVersion, v.Source["path"], false)
			})
		}
		ui.Button(app.T("tools.setProject")).Style(rowButton).OnClick(func() { pickProjectDirectory(app, tool, version) })
	})
}

// pickProjectDirectory asks for a project folder, then stages `use --path`.
// The dialog blocks, so it runs off the main thread and posts its result back;
// the title is translated before the goroutine, as signals are not for it.
func pickProjectDirectory(app *store.App, tool, version string) {
	title := app.T("tools.projectDialog")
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
		c.Post(func() { app.PrepareUseProject(dir, tool, version) })
	}()
}

// activeLabel is the line under the tool name.
func activeLabel(app *store.App, t store.Tool) string {
	if v, ok := t.Active(); ok {
		return app.T("tools.activeVersion", v.Version)
	}
	if n := t.InstalledCount(); n > 0 {
		return app.T("tools.installedIdle", n)
	}
	return app.T("tools.noneInstalled")
}

// actionBar shows the staged action: what would run, what mise said about it,
// and the buttons that decide.
func actionBar(app *store.App) {
	ui.Dynamic(func() {
		label := app.ActionLabel.Get()
		if label == "" {
			return
		}
		uninstall := app.StagedKind.Get() == "uninstall"
		requested := app.StagedRequest.Get()
		configPath := app.StagedConfigPath.Get()
		ui.Column().Style(
			s.Width(s.Fill), s.Gap(theme.Space2), s.Padding(theme.Space4),
			s.Radius(theme.RadiusInput), s.Background(theme.PanelMuted),
		).Children(func() {
			ui.Text(label).Style(s.Of(detailH2, s.Grow(1)))
			ui.Show(func() bool { return app.Command.Get() != "" }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.AlignSelf(s.Center)).Children(func() {
					ui.Text(func() string { return app.Command.Get() }).
						Style(s.Of(mono, s.TextColor(theme.Info), s.Grow(1)))
					ui.Button(app.T("history.copyCommand")).Style(rowButton).OnClick(func() {
						ui.Current().Clipboard().SetText(app.Command.Get())
					})
				})
			})
			ui.Dynamic(func() {
				if after := app.StagedAfter.Get(); after != "" {
					ui.Text(app.T("action.after")).Style(s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted)))
					ui.Text(after).Style(s.Of(mono, s.TextColor(theme.TextMuted)))
				}
				if impact := app.StagedImpact.Get(); impact != "" {
					ui.Text(app.T("action.impact")).Style(s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted)))
					ui.Text(impact).Style(s.Of(mono, s.TextColor(theme.TextMuted)))
				}
			})
			if uninstall {
				ui.Text(app.T("tools.uninstallWarning")).
					Style(s.Of(s.FontSize(theme.SizeCaption), s.TextColor(theme.Warning)))
			}
			ui.Show(func() bool { return app.Preview.Get() != "" }, func() {
				ui.Text(func() string { return app.Preview.Get() }).Style(s.Of(mono, toolMeta))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center)).Children(func() {
				ui.Button(func() string {
					if app.Busy.Get() != "" {
						return app.T("tools.executing")
					}
					if app.Previewing.Get() {
						return app.T("tools.previewing")
					}
					return app.T("tools.confirmRun")
				}).Style(actionButton).OnClick(func() {
					if app.Previewing.Get() {
						return
					}
					app.RunPrepared()
				})
				if uninstall && requested != "" {
					ui.Button(app.T("tools.uninstallAndConfig")).Style(actionButton).OnClick(func() {
						app.PrepareUninstall(app.StagedTool.Get(), app.StagedVersion.Get(), requested, configPath, true)
					})
				}
				ui.Button(app.T("tools.cancel")).Style(actionButton).OnClick(func() { app.ClearAction() })
			})
		})
	})
}

// installPanel is the install flow of spec §6.4: pick a version, see the
// command and its dry-run, then run it with the output streaming below.
func installPanel(app *store.App, tool string) {
	ui.Column().Style(
		s.Width(s.Fill), s.Gap(theme.Space2), s.Padding(theme.Space4),
		s.Radius(theme.RadiusInput), s.Background(theme.PanelRaised),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.AlignSelf(s.Center)).Children(func() {
			ui.Text(app.T("tools.installTitle", tool)).Style(s.Of(detailH2, s.Grow(1)))
			ui.Button(app.T("tools.collapse")).Style(actionButton).OnClick(func() {
				app.RemoteTools.Set("")
				app.Pick.Set("")
				app.Command.Set("")
				app.Preview.Set("")
			})
		})
		// The search box takes the room the line has; the switch and the
		// button keep their size, and the line wraps where it is narrow.
		ui.Row().Style(
			s.Width(s.Fill), s.Gap(theme.Space3),
			s.Wrap(true), s.AlignSelf(s.Center),
		).Children(func() {
			ui.TextInput(app.Search).Placeholder(app.T("tools.searchHint")).Style(s.Grow(1), s.MinWidth(160))
			ui.Toggle(app.HideInstalled, app.T("tools.hideInstalled"))
			ui.Button(func() string {
				if app.RemotePrerelease.Get() {
					return app.T("tools.prereleaseOn")
				}
				return app.T("tools.prerelease")
			}).Style(rowButton).OnClick(func() {
				app.RemotePrerelease.Set(!app.RemotePrerelease.Get())
				app.LoadRemote(tool)
			})
		})

		// Dynamic, not the panel body: the search box must filter as it is
		// typed, and the body runs once.
		ui.Dynamic(func() {
			if strings.TrimSpace(app.Search.Get()) == "" {
				suggested := mise.SuggestedVersions(app.Remote(), 5)
				if len(suggested) > 0 {
					ui.Text(app.T("tools.suggested")).Style(paneTitle)
					for _, v := range suggested {
						remoteLine(app, tool, v)
					}
					ui.Text(app.T("tools.allVersions")).Style(paneTitle)
				}
			}
			versions := filteredRemote(app)
			if len(versions) == 0 {
				ui.Text(app.T("tools.noMatch")).Style(toolMeta)
				return
			}
			ui.Text(app.T("tools.matches", len(versions))).Style(toolMeta)
			for _, v := range versions {
				remoteLine(app, tool, v)
			}
		})

		ui.Dynamic(func() {
			if cmd := app.Command.Get(); cmd != "" {
				ui.Text(cmd).Style(s.Of(mono, s.TextColor(theme.Info)))
			}
			if preview := app.Preview.Get(); preview != "" {
				ui.Text(preview).Style(s.Of(mono, toolMeta))
			}
		})

		ui.Row().Style(
			s.Width(s.Fill), s.Gap(theme.Space3),
			s.Wrap(true), s.AlignSelf(s.Center),
		).Children(func() {
			ui.Button(func() string {
				if app.Busy.Get() != "" {
					return app.T("tools.running")
				}
				return app.T("tools.run")
			}).Style(actionButton).OnClick(func() {
				// Only a staged action may run: clicking Run after Cancel must
				// not launch an install the user never confirmed. Wait for the
				// dry run too, so two mise processes never share the cache.
				if app.Pick.Get() != "" && app.ActionLabel.Get() != "" && !app.Previewing.Get() {
					app.RunPrepared()
				}
			})
			ui.Show(func() bool { return app.Busy.Get() != "" }, func() {
				ui.Button(app.T("tools.stop")).Style(actionButton).OnClick(func() { app.Cancel() })
			})
			ui.Button(app.T("tools.clearLog")).Style(actionButton).OnClick(func() { app.ClearLog() })
		})

		ui.Dynamic(func() {
			lines := app.Log()
			if len(lines) == 0 {
				return
			}
			ui.Text(app.T("tools.log", len(lines))).Style(paneTitle)
			// The newest lines stay in view unless the user scrolls away, as
			// FollowEnd does: a long install keeps its live tail visible.
			start := 0
			if len(lines) > 200 {
				start = len(lines) - 200
			}
			ui.ScrollView().Style(
				s.Width(s.Fill), s.Height(180), s.Padding(theme.Space2),
				s.Radius(theme.RadiusInput), s.Background(theme.PanelMuted),
			).FollowEnd().Children(func() {
				for _, line := range lines[start:] {
					ui.Text(line).Style(s.Of(mono, s.FontSize(theme.SizeCaption), s.TextColor(theme.TextMuted)))
				}
			})
		})
	})
}

// filteredRemote lists the fetched versions that match the search box,
// newest first, stopping at the first twenty that pass the filters.
func filteredRemote(app *store.App) []mise.RemoteVersion {
	all := app.Remote()
	q := strings.TrimSpace(app.Search.Get())
	hide := app.HideInstalled.Get()
	out := make([]mise.RemoteVersion, 0, 20)
	for i := len(all) - 1; i >= 0 && len(out) < 20; i-- {
		v := all[i]
		if q != "" && !strings.Contains(v.Version, q) {
			continue
		}
		if hide && isInstalled(app, app.RemoteTools.Get(), v.Version) {
			continue
		}
		out = append(out, v)
	}
	return out
}

// remoteLine is one installable version in the panel.
func remoteLine(app *store.App, tool string, v mise.RemoteVersion) {
	version := v.Version
	installed := isInstalled(app, tool, version)
	ui.Dynamic(func() {
		style := toolRow
		if app.Pick.Get() == version {
			style = toolRowSelected
		}
		ui.Row().Style(style).OnClick(func() { app.PreviewInstall(tool, version) }).Children(func() {
			ui.Text(version).Style(toolName)
			if installed {
				ui.Text(app.T("tools.installed")).Style(badgeActive)
			}
			if v.IsPrerelease() {
				ui.Text(app.T("tools.prerelease")).Style(badgeWarn)
			}
			if v.Rolling {
				ui.Text(app.T("tools.rolling")).Style(badgeMuted)
			}
			ui.Box().Style(s.Grow(1))
			if v.CreatedAt != "" {
				ui.Text(shortDate(v.CreatedAt)).Style(toolMeta)
			}
		})
	})
}

// shortDate keeps the day of an ISO timestamp.
func shortDate(s string) string {
	if i := strings.IndexByte(s, 'T'); i > 0 {
		return s[:i]
	}
	return s
}

// isInstalled reports whether this remote version is already on disk, so the
// list does not offer to install what is already there.
func isInstalled(app *store.App, tool, version string) bool {
	t, ok := app.Tool(tool)
	if !ok {
		return false
	}
	for _, v := range t.Versions {
		if v.Installed && v.Version == version {
			return true
		}
	}
	return false
}
