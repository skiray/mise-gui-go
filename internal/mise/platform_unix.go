//go:build !windows

package mise

import (
	"os"
	"path/filepath"
)

// locateCandidates lists where mise may sit when it is not on PATH.
//
// A GUI app launched from Finder does not inherit the shell's PATH, so the
// usual install locations have to be checked explicitly. The official
// installer puts mise in ~/.local/bin; Homebrew uses /opt/homebrew/bin on
// Apple Silicon and /usr/local/bin on Intel.
func locateCandidates() []string {
	var out []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		out = append(out, filepath.Join(home, ".local", "bin", "mise"))
	}
	out = append(out,
		"/opt/homebrew/bin/mise",
		"/usr/local/bin/mise",
	)
	return out
}

// InstallCommand is the command the first-run guidance page copies.
func InstallCommand() string { return "curl https://mise.run | sh" }

// ExamplePath is the placeholder the settings page shows for a manual path.
func ExamplePath() string { return "~/.local/bin/mise" }
