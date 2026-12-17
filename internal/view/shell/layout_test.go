package shell

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
	"mise-gui-go/internal/project"
	"mise-gui-go/internal/store"
)

// layoutApp is an app holding something on every page, so the layout checks
// see the shapes a loaded app shows.
func layoutApp() *store.App {
	var versions []mise.ToolVersion
	for i := 0; i < 6; i++ {
		versions = append(versions, mise.ToolVersion{
			Version:   "1." + string(rune('0'+i)) + ".0",
			Installed: true, Active: i == 0,
			RequestedVersion: "1",
			Source:           map[string]string{"type": "mise.toml"},
		})
	}
	app := store.WithTools([]store.Tool{
		{Name: "node", Versions: versions},
		{Name: "go"},
	})
	app.WithProjects([]store.ProjectCoverage{
		{Project: project.Project{Dir: `D:\a`, Name: "alpha"}, Tools: []store.ToolCoverage{
			{Name: "node", Version: "20.11.1", Requested: "20", Overrides: true},
		}},
		{Project: project.Project{Dir: `D:\b`, Name: "beta"}},
	})
	app.Loaded.Set(true)
	return app
}

// layoutPages is every page of the shell.
var layoutPages = []string{
	store.PageTools, store.PageDashboard, store.PageProjects,
	store.PageConfig, store.PageSettings,
}

// checkLayout measures the texts of what tt shows and reports the ones that
// run past the window's edge or are squeezed into a column.
func checkLayout(t *testing.T, what string, tt *ui.Tester, width float32) {
	t.Helper()
	seen := map[string]bool{}
	for _, s := range tt.Texts() {
		if seen[s] {
			continue
		}
		seen[s] = true
		r, ok := tt.Find(s)
		if !ok {
			continue
		}
		if r.X+r.W > width+1 {
			t.Errorf("%s at width %.0f: %q runs past the window's edge (right %.0f)",
				what, width, s, r.X+r.W)
		}
		// Taller than wide: the text broke into a column, one character
		// on a line. A Chinese word has no spaces to break at.
		if r.W > 8 && r.H > r.W && r.H > 40 {
			t.Errorf("%s at width %.0f: %q is squeezed to %.0f×%.0f",
				what, width, s, r.W, r.H)
		}
	}
}

// TestLayoutFitsTheWindow checks that no page draws past the window's edge at
// the sizes the window takes: a row of buttons that does not fit would run
// off the edge, where the user cannot reach it.
func TestLayoutFitsTheWindow(t *testing.T) {
	for _, width := range []float32{960, 1100, 1280, 1600} {
		app := layoutApp()
		tt := ui.NewTester(func() { View(app) }, width, 800)
		for _, page := range layoutPages {
			app.Page.Set(page)
			tt.Frame()
			checkLayout(t, page, tt, width)
		}
	}
}

// TestLayoutKeepsLabelsWhole checks that no label is squeezed so narrow that
// it breaks into one character per line: a Chinese word has no spaces to
// break at, so a narrow box turns it into a column.
func TestLayoutKeepsLabelsWhole(t *testing.T) {
	for _, width := range []float32{960, 1280} {
		app := layoutApp()
		tt := ui.NewTester(func() { View(app) }, width, 800)
		for _, page := range layoutPages {
			app.Page.Set(page)
			tt.Frame()
			checkLayout(t, page, tt, width)
		}
	}
}

// TestLayoutDialogsFitTheWindow checks the dialogs too: they are panels of
// their own width, and one wider than the window would be cut off.
func TestLayoutDialogsFitTheWindow(t *testing.T) {
	for _, width := range []float32{960, 1280} {
		for _, d := range []string{"history", "newtool", "structured", "clearhistory"} {
			app := layoutApp()
			tt := ui.NewTester(func() { View(app) }, width, 800)
			switch d {
			case "history":
				app.OpenHistoryDetail(store.HistoryEntry{
					Kind: "install", Spec: "node@22.24.0", OK: true,
					Command: "mise install node@22.24.0",
					Stdout:  "downloading node 22.24.0\ndone",
				})
			case "newtool":
				app.OpenNewToolDialog()
				app.NewToolName.Set("bun")
			case "structured":
				app.OpenStructuredSettings()
			case "clearhistory":
				app.AskClearHistory()
			}
			tt.Frame()
			checkLayout(t, "dialog "+d, tt, width)
		}
	}
}

// TestLayoutConfigEditorFits checks the config page with a file open: the
// editor's own row of buttons must not run past the pane's edge.
func TestLayoutConfigEditorFits(t *testing.T) {
	for _, width := range []float32{960, 1280} {
		app := layoutApp()
		tt := ui.NewTester(func() { View(app) }, width, 800)
		app.Page.Set(store.PageConfig)
		tt.Frame()
		checkLayout(t, "config", tt, width)
	}
}

// TestActionBarIsInSight checks that the bar that confirms a staged action
// is above the fold: the button that stages the action is in the metric
// cards, and a bar below them would leave the user with nothing to confirm.
func TestActionBarIsInSight(t *testing.T) {
	for _, size := range []struct{ w, h float32 }{{960, 800}, {1280, 820}} {
		for _, page := range []string{store.PageDashboard, store.PageProjects, store.PageTools} {
			app := layoutApp()
			app.Page.Set(page)
			tt := ui.NewTester(func() { View(app) }, size.w, size.h)
			app.ActionLabel.Set("将 node@1.24.0 设为全局")
			app.Command.Set("mise use --global node@1.24.0")
			tt.Frame()
			r, ok := tt.Find("将 node@1.24.0 设为全局")
			if !ok {
				t.Errorf("%s: the action bar did not show; texts: %v", page, tt.Texts())
				continue
			}
			// The bar comes before the cards that stage the action, so it
			// is on the screen when the action is staged.
			if page == store.PageDashboard {
				if card, ok := tt.Find("已装工具"); ok && card.Y < r.Y {
					t.Errorf("%s: the action bar is at y=%.0f, below the metric cards at y=%.0f",
						page, r.Y, card.Y)
				}
			}
			if r.Y > size.h-120 {
				t.Errorf("%s: the action bar is at y=%.0f, below the fold of a %.0f-tall window",
					page, r.Y, size.h)
			}
		}
	}
}

// checkChromeInSight reports anchors that are missing or drawn outside the
// window. The tools and config pages render outside the shell's scroll view —
// their lists scroll on their own — so content past an edge there is
// unreachable, and the right-edge checks above cannot see it.
func checkChromeInSight(t *testing.T, tt *ui.Tester, what string, w, h float32, anchors []string) {
	t.Helper()
	for _, s := range anchors {
		r, ok := tt.Find(s)
		if !ok {
			t.Errorf("%s: %q is not on the page; texts: %v", what, s, tt.Texts())
			continue
		}
		if r.X < -1 || r.Y < -1 || r.X+r.W > w+1 || r.Y+r.H > h+1 {
			t.Errorf("%s: %q is outside the %.0f×%.0f window: x=%.1f y=%.1f w=%.1f h=%.1f",
				what, s, w, h, r.X, r.Y, r.W, r.H)
		}
	}
}

// TestLayoutPanesKeepChromeInSight checks the tools and config pages at
// short heights. Their chrome (toolbar buttons, section headings, the
// editor's button row) has to stay inside the window. The anchors are
// unique to the pane: the page title and sidebar share words with pane
// titles, and Find would return whichever comes first in the tree.
func TestLayoutPanesKeepChromeInSight(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("[tools]\nnode = \"22\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", path)

	for _, size := range []struct {
		name string
		w, h float32
	}{
		{"960x640", 960, 640}, {"960x700", 960, 700},
		{"1280x640", 1280, 640}, {"1280x820", 1280, 820},
	} {
		for _, page := range []string{store.PageTools, store.PageConfig} {
			app := layoutApp()
			app.SetSettingsPath(filepath.Join(dir, "settings.json"))
			if err := app.OpenConfig(path); err != nil {
				t.Fatal(err)
			}
			var anchors []string
			switch page {
			case store.PageTools:
				// With a tool selected the right pane's action row shows
				// too; it is the only way to install, upgrade or uninstall.
				app.Selected.Set("node")
				anchors = []string{
					app.T("tools.installTool"),
					app.T("tools.installNew"), app.T("tools.upgrade"),
					app.T("tools.upgradeBump"), app.T("tools.prune"),
					app.T("tools.uninstallTool"), app.T("tools.versions"),
				}
			case store.PageConfig:
				// With a file open the editor's button row shows; it is the
				// only way to save.
				anchors = []string{
					app.T("config.files"), app.T("config.structured"), app.T("config.save"),
				}
			}
			app.Page.Set(page)
			tt := ui.NewTester(func() { View(app) }, size.w, size.h)
			tt.Frame()
			checkChromeInSight(t, tt, page+" at "+size.name, size.w, size.h, anchors)

			if page == store.PageConfig {
				// Confirming a change adds the diff and the real
				// Write/Cancel buttons below the editor. Saving is only
				// possible while that bar stays inside the window too.
				app.Editor().Buffer.Set("[tools]\nnode = \"20\"\n")
				tt.Frame()
				if err := tt.Click(app.T("config.save")); err != nil {
					t.Errorf("config at %s: click %q: %v", size.name, app.T("config.save"), err)
				} else {
					tt.Frame()
					pendingAnchors := append(append([]string{}, anchors...), app.T("config.confirm"), app.T("config.write"), app.T("config.cancel"))
					checkChromeInSight(t, tt, "config pending at "+size.name, size.w, size.h, pendingAnchors)
				}
			}
			tt.Close()
		}
	}
}
