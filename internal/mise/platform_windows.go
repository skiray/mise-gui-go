//go:build windows

package mise

import (
	"os"
	"path/filepath"
)

// locateCandidates lists where mise may sit when it is not on PATH.
func locateCandidates() []string {
	local := os.Getenv("LOCALAPPDATA")
	profile := os.Getenv("USERPROFILE")
	return []string{
		// winget shims its packages' commands here.
		filepath.Join(local, "Microsoft", "WinGet", "Links", "mise.exe"),
		// the install script's default.
		filepath.Join(profile, ".local", "bin", "mise.exe"),
		// a manual "Programs" install.
		filepath.Join(local, "Programs", "mise", "mise.exe"),
	}
}

// InstallCommand is the command the first-run guidance page copies.
func InstallCommand() string { return "winget install --id jdx.mise --exact" }

// ExamplePath is the placeholder the settings page shows for a manual path.
func ExamplePath() string { return `C:\Users\you\.local\bin\mise.exe` }
