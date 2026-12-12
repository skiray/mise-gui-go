package store

import (
	"context"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// AppUpdatesEnabled reports whether this build can install its own updates.
func (a *App) AppUpdatesEnabled() bool { return mygo.Updater.Enabled() }

// CheckAppUpdate asks the MyGo update feed. Release builds get the feed from
// mygo.json's updates section; development builds report that it is disabled.
func (a *App) CheckAppUpdate() {
	if a.AppUpdateBusy.Peek() || a.AppUpdateChecked.Peek() {
		return
	}
	c := ui.Current()
	if !a.AppUpdatesEnabled() {
		a.AppUpdateChecked.Set(true)
		a.AppUpdateError.Set(a.T("notice.appUpdateDisabled"))
		return
	}
	a.AppUpdateBusy.Set(true)
	a.AppUpdateError.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		up, err := mygo.Updater.Check(ctx)
		c.Post(func() {
			a.AppUpdateBusy.Set(false)
			a.AppUpdateChecked.Set(true)
			if err != nil {
				a.AppUpdateError.Set(a.T("notice.appUpdateFailed", err.Error()))
				return
			}
			a.mu.Lock()
			a.appUpdate = up
			a.mu.Unlock()
			if up != nil {
				a.AppUpdateAvailable.Set(true)
				a.AppUpdateVersion.Set(up.Version)
				a.AppUpdateNotes.Set(up.Notes)
			}
		})
	}()
}

// InstallAppUpdate downloads, verifies and installs the update, then relaunches.
func (a *App) InstallAppUpdate() {
	a.mu.Lock()
	up := a.appUpdate
	a.mu.Unlock()
	if up == nil || a.AppUpdateBusy.Peek() {
		return
	}
	c := ui.Current()
	a.AppUpdateBusy.Set(true)
	a.AppUpdateError.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		err := up.Install(ctx, nil)
		c.Post(func() {
			a.AppUpdateBusy.Set(false)
			if err != nil {
				a.AppUpdateError.Set(a.T("notice.appUpdateFailed", err.Error()))
				return
			}
			a.Notice.Set(a.T("notice.appUpdateInstalled"))
			mygo.App.Relaunch()
		})
	}()
}
