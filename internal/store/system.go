package store

import (
	"mise-gui-go/internal/sysinfo"

	"github.com/egoist/mygo/ui"
)

// LoadSystem fills the dashboard's system card. It reads the registry and the
// performance counters, which is quick, but it still runs off the frame.
func (a *App) LoadSystem() {
	if a.System.Peek().OSName != "" {
		return // read once per run: the machine does not change
	}
	c := ui.Current()
	go func() {
		info := sysinfo.Load()
		c.Post(func() { a.System.Set(info) })
	}()
}

// HumanGB renders a byte count the way the reference app does: whole gigabytes.
func HumanGB(n int64) string {
	return uiBytes(n, 1024*1024*1024, "GB")
}

// uiBytes is a tiny helper so this file needs no fmt import for one format.
func uiBytes(n, unit int64, suffix string) string {
	if n <= 0 {
		return "—"
	}
	whole := n / unit
	frac := (n % unit) * 10 / unit
	if frac == 0 {
		return itoa(whole) + " " + suffix
	}
	return itoa(whole) + "." + itoa(frac) + " " + suffix
}

// itoa is strconv.Itoa without the import.
func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
