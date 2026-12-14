package store

import (
	"errors"
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// IsGlobalConfig reports whether the config page has the global file open.
func (a *App) IsGlobalConfig() bool {
	path := a.ConfigPath.Peek()
	return path != "" && path == GlobalConfigPath()
}

// OpenStructuredSettings loads the controlled sections and opens the dialog.
func (a *App) OpenStructuredSettings() {
	if a.Editor() == nil || !a.IsGlobalConfig() {
		if err := a.OpenConfig(GlobalConfigPath()); err != nil {
			a.StructuredError.Set(err.Error())
			return
		}
	}
	a.loadStructured(a.EditorText())
	a.StructuredError.Set("")
	a.StructuredOpen.Set(true)
}

// CloseStructuredSettings dismisses the dialog without changing the editor.
func (a *App) CloseStructuredSettings() {
	a.StructuredOpen.Set(false)
	a.StructuredError.Set("")
}

// ResetStructuredAliases fills the Java aliases with the reference defaults.
func (a *App) ResetStructuredAliases() {
	a.StructuredJavaEnabled.Set(true)
	a.StructuredAliases.Set(FormatJavaAliases(DefaultJavaAliases()))
}

// ApplyStructuredSettings validates the fields, rewrites only the controlled
// sections in the editor buffer, and stages the normal save diff.
func (a *App) ApplyStructuredSettings() error {
	if !a.IsGlobalConfig() {
		err := errors.New(a.T("config.structuredGlobalOnly"))
		a.StructuredError.Set(err.Error())
		return err
	}
	rt := RuntimeSettings{
		HTTPTimeout:      strings.TrimSpace(a.StructuredHTTPTimeout.Peek()),
		FetchTimeout:     strings.TrimSpace(a.StructuredFetchTimeout.Peek()),
		HTTPRetries:      strings.TrimSpace(a.StructuredHTTPRetries.Peek()),
		Offline:          a.StructuredOffline.Peek(),
		TerminalProgress: a.StructuredTerminalProgress.Peek(),
	}
	px := ProxySettings{
		HTTP:  strings.TrimSpace(a.StructuredProxyHTTP.Peek()),
		HTTPS: strings.TrimSpace(a.StructuredProxyHTTPS.Peek()),
		All:   strings.TrimSpace(a.StructuredProxyAll.Peek()),
		No:    strings.TrimSpace(a.StructuredProxyNo.Peek()),
	}
	aliases := ParseAliasText(a.StructuredAliases.Peek())
	if err := ValidateStructured(rt, px, a.StructuredJavaEnabled.Peek(), aliases, a.Lang.Peek()); err != nil {
		a.StructuredError.Set(err.Error())
		return err
	}
	next, err := ApplyStructuredConfig(a.EditorText(), rt, px, a.StructuredJavaEnabled.Peek(), aliases)
	if err != nil {
		a.StructuredError.Set(err.Error())
		return err
	}
	st := a.Editor()
	if st == nil {
		err := errors.New(a.T("config.structuredNoEditor"))
		a.StructuredError.Set(err.Error())
		return err
	}
	old := st.Buffer.String()
	st.Buffer.Edit(editor.Edit{Start: 0, End: len(old), Text: next})
	if err := a.PreviewSave(); err != nil {
		a.StructuredError.Set(err.Error())
		return err
	}
	a.StructuredOpen.Set(false)
	a.StructuredError.Set("")
	return nil
}

func (a *App) loadStructured(content string) {
	rt := ParseRuntimeSettings(content)
	px := ParseProxySettings(content)
	enabled, aliases := ParseJavaAliases(content)
	a.StructuredHTTPTimeout.Set(rt.HTTPTimeout)
	a.StructuredFetchTimeout.Set(rt.FetchTimeout)
	a.StructuredHTTPRetries.Set(rt.HTTPRetries)
	a.StructuredOffline.Set(rt.Offline)
	a.StructuredTerminalProgress.Set(rt.TerminalProgress)
	a.StructuredProxyHTTP.Set(px.HTTP)
	a.StructuredProxyHTTPS.Set(px.HTTPS)
	a.StructuredProxyAll.Set(px.All)
	a.StructuredProxyNo.Set(px.No)
	a.StructuredJavaEnabled.Set(enabled)
	a.StructuredAliases.Set(FormatJavaAliases(aliases))
}
