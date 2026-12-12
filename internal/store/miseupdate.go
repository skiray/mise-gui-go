package store

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
)

// CheckMiseUpdate asks GitHub for the newest mise release. It is safe to call
// from the page body: a running or finished check is not repeated.
func (a *App) CheckMiseUpdate() {
	if a.MiseUpdateBusy.Peek() || a.MiseUpdateChecked.Peek() {
		return
	}
	c := ui.Current()
	a.MiseUpdateBusy.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		latest, err := mise.LatestMiseVersion(ctx)
		c.Post(func() {
			a.MiseUpdateBusy.Set(false)
			if err != nil {
				a.MiseUpdateChecked.Set(false)
				return
			}
			a.MiseUpdateChecked.Set(true)
			a.MiseLatest.Set(latest)
			a.MiseUpdateAvailable.Set(mise.CompareVersions(latest, a.MiseVersion.Peek()) > 0)
		})
	}()
}

// PrepareMiseUpdate stages `mise self-update --yes`.
func (a *App) PrepareMiseUpdate() {
	a.PrepareThen(
		a.T("notice.miseUpdate"),
		a.T("notice.miseUpdated"),
		nil,
		"self-update", "--yes",
	)
}
