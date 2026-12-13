package pages

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain points the whole test binary's config directory at a temporary
// folder, so a test that forgets SetSettingsPath cannot write the user's real
// %APPDATA%\mise-gui files. Individual tests still pin their own paths; this
// is the safety net behind them.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "mise-gui-pages-tests")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	os.Setenv("APPDATA", dir)                           // os.UserConfigDir on Windows
	os.Setenv("XDG_CONFIG_HOME", filepath.ToSlash(dir)) // os.UserConfigDir elsewhere
	code := m.Run()
	os.Exit(code)
}
