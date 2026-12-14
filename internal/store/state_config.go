package store

import "github.com/egoist/mygo/ui"

// ConfigState holds the config page: the open file, its staged diff, and the
// structured settings dialog for the global config.
type ConfigState struct {
	// ConfigPath is the file the config page has open, ConfigDiff its staged
	// preview, and ConfigPending whether a write waits for confirmation.
	ConfigPath    *ui.Signal[string]
	ConfigDiff    *ui.Signal[string]
	ConfigPending *ui.Signal[bool]

	// Structured settings dialog (global config only).
	StructuredOpen             *ui.Signal[bool]
	StructuredHTTPTimeout      *ui.Signal[string]
	StructuredFetchTimeout     *ui.Signal[string]
	StructuredHTTPRetries      *ui.Signal[string]
	StructuredOffline          *ui.Signal[string]
	StructuredTerminalProgress *ui.Signal[string]
	StructuredProxyHTTP        *ui.Signal[string]
	StructuredProxyHTTPS       *ui.Signal[string]
	StructuredProxyAll         *ui.Signal[string]
	StructuredProxyNo          *ui.Signal[string]
	StructuredJavaEnabled      *ui.Signal[bool]
	StructuredAliases          *ui.Signal[string]
	StructuredError            *ui.Signal[string]
}

func newConfigState() ConfigState {
	return ConfigState{
		ConfigPath:                 ui.NewSignal(""),
		ConfigDiff:                 ui.NewSignal(""),
		ConfigPending:              ui.NewSignal(false),
		StructuredOpen:             ui.NewSignal(false),
		StructuredHTTPTimeout:      ui.NewSignal(""),
		StructuredFetchTimeout:     ui.NewSignal(""),
		StructuredHTTPRetries:      ui.NewSignal(""),
		StructuredOffline:          ui.NewSignal(""),
		StructuredTerminalProgress: ui.NewSignal(""),
		StructuredProxyHTTP:        ui.NewSignal(""),
		StructuredProxyHTTPS:       ui.NewSignal(""),
		StructuredProxyAll:         ui.NewSignal(""),
		StructuredProxyNo:          ui.NewSignal(""),
		StructuredJavaEnabled:      ui.NewSignal(false),
		StructuredAliases:          ui.NewSignal(""),
		StructuredError:            ui.NewSignal(""),
	}
}
