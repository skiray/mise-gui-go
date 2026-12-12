package store

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
)

// LoadDiskUsage measures mise's installs folder in the background.
//
// It is not cached: the spec asks for a fresh number each time the dashboard
// is shown, since installing or removing a tool changes it.
func (a *App) LoadDiskUsage() {
	if a.DiskBusy.Peek() {
		return
	}
	// The dashboard redraws on many signal changes; a number 10 seconds old is
	// still the truth, and walking the folder each time would be wasteful.
	a.mu.Lock()
	recent := time.Since(a.diskLoadedAt) < 10*time.Second
	a.mu.Unlock()
	if recent {
		return
	}
	c := ui.Current()
	a.DiskBusy.Set(true)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		size, err := mise.DirSize(ctx, mise.InstallsDir())
		c.Post(func() {
			if err == nil {
				a.DiskUsage.Set(size)
			}
			a.mu.Lock()
			a.diskLoadedAt = time.Now()
			a.mu.Unlock()
			a.DiskBusy.Set(false)
		})
	}()
}

// HumanBytes renders a size the way a file manager does.
func HumanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	units := []string{"KB", "MB", "GB", "TB"}
	if exp >= len(units) {
		exp = len(units) - 1
	}
	return fmt.Sprintf("%.1f %s", float64(n)/float64(div), units[exp])
}
