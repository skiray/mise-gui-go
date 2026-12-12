package store

// Theme choices, as the settings page names them.
const (
	ThemeSystem = "system"
	ThemeDark   = "dark"
	ThemeLight  = "light"
)

// SetTheme records the chosen appearance and asks the platform to apply it.
//
// The platform call goes through ApplyTheme because only a running app has a
// backend for it; a view test leaves ApplyTheme nil.
func (a *App) SetTheme(theme string) {
	switch theme {
	case ThemeSystem, ThemeDark, ThemeLight:
	default:
		return
	}
	a.Theme.Set(theme)
	if a.ApplyTheme != nil {
		a.ApplyTheme(theme)
	}
}
