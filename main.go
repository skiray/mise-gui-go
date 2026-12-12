package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/single"
	"mise-gui-go/internal/store"
	"mise-gui-go/internal/view/shell"
)

func main() {
	// A version query answers and exits: it must not open a window or fight
	// the single-instance lock.
	if handleVersionFlag(os.Args[1:]) {
		return
	}

	// A second launch hands its command line to this one and exits, so the
	// app never runs twice over the same mise state.
	if !single.Acquire() {
		return
	}

	app := store.New()
	app.Version = version
	var win *mygo.Window
	// Only a running app has a backend for the appearance; tests leave it nil.
	app.ApplyTheme = func(choice string) {
		switch choice {
		case store.ThemeDark:
			mygo.Theme.SetSource(mygo.ThemeDark)
		case store.ThemeLight:
			mygo.Theme.SetSource(mygo.ThemeLight)
		default:
			mygo.Theme.SetSource(mygo.ThemeSystem)
		}
		_ = app.SaveSettings()
	}

	mygo.App.WhenReady(func() {
		app.LoadSettings()
		app.LoadHistory()
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "mise gui go",
			Width:     1280,
			Height:    820,
			MinWidth:  960,
			MinHeight: 640,
			// Opens where the user left it last time.
			StateKey: "main",
			// The window shows the interface MyGo draws, not a web page.
			Content: ui.View(func() {
				shell.View(app)
				// Runs once, on the main thread: the read itself happens off it.
				app.Load()
			}),
		})
		// On Windows the named mutex refuses a second instance, but it cannot
		// carry a message. The event Watch listens on is how a second launch
		// asks this window to come back to the front.
		single.Watch(func() {
			if win == nil {
				return
			}
			win.Restore()
			win.Show()
			win.Focus()
		})
		app.StartAutoRefresh(func() {
			if win == nil || win.IsDestroyed() {
				return
			}
			win.Update(func() {
				if win.IsVisible() {
					app.AutoRefresh()
				}
			})
		})
	})

	// A second launch asked for the window: bring it back to the front.
	mygo.App.OnSecondInstance(func([]string, string) {
		if win == nil {
			return
		}
		win.Restore()
		win.Show()
		win.Focus()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
