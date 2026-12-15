package store

import (
	"fmt"

	"mise-gui-go/internal/i18n"
	"mise-gui-go/internal/mise"
)

// T translates a UI key in the current language.
//
// It reads the language signal, so a binding that calls it follows a language
// change.
func (a *App) T(key string, args ...any) string {
	lang := i18n.Lang(a.Lang.Get())
	return i18n.T(lang, key, args...)
}

// notFound is the message shown whenever mise cannot be located: it carries
// the install command for this platform.
func (a *App) notFound() string {
	return a.T("notice.notFound", mise.InstallCommand())
}

// SetLang records the chosen language and saves it.
func (a *App) SetLang(value string) {
	if !i18n.Valid(value) {
		return
	}
	a.Lang.Set(value)
	_ = a.SaveSettings()
}

// LangLabel is the language's own name, for its button.
func LangLabel(value string) string { return i18n.Lang(value).Label() }

// Langs lists the languages the settings page offers.
func Langs() []string {
	out := make([]string, 0, 2)
	for _, l := range i18n.Langs() {
		out = append(out, string(l))
	}
	return out
}

// HistoryLabel renders a finished action in the current language.
func (a *App) HistoryLabel(e HistoryEntry) string {
	name := baseName(e.Spec)
	switch e.Kind {
	case "install":
		return a.T("history.install", e.Spec)
	case "uninstall":
		return a.T("history.uninstall", e.Spec)
	case "use":
		if e.Dir != "" {
			return a.T("history.useProject", e.Spec)
		}
		return a.T("history.useGlobal", e.Spec)
	case "unuse":
		return a.T("history.unuse", e.Spec)
	case "config":
		return a.T("history.config", name)
	case "upgrade":
		if e.Spec == "" {
			return a.T("history.upgradeAll")
		}
		return a.T("history.upgrade", e.Spec)
	case "prune":
		return a.T("history.prune")
	case "self-update":
		return a.T("history.selfUpdate")
	case "trust":
		return a.T("history.trust", name)
	default:
		return fmt.Sprintf("%s %s", e.Kind, e.Spec)
	}
}

// baseName is the last path segment, for labels that show a file name.
func baseName(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '\\' || p[i] == '/' {
			return p[i+1:]
		}
	}
	return p
}
