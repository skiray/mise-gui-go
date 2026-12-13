package store

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain points the whole test binary's config directory at a temporary
// folder, so a test that forgets SetSettingsPath cannot write the user's real
// %APPDATA%\mise-gui files. Individual tests still pin their own paths; this
// is the safety net behind them.
//
// The acceptance tests here run the real mise, so MISE_STATE_DIR is moved too:
// reading a config makes mise track it, and without this every run would
// leave a dangling entry in the user's ~/.local/state/mise/tracked-configs.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "mise-gui-store-tests")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	os.Setenv("APPDATA", dir)                           // os.UserConfigDir on Windows
	os.Setenv("XDG_CONFIG_HOME", filepath.ToSlash(dir)) // os.UserConfigDir elsewhere
	os.Setenv("MISE_STATE_DIR", filepath.Join(dir, "mise-state"))
	code := m.Run()
	os.Exit(code)
}
