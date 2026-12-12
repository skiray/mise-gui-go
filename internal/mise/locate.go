package mise

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Locate finds the mise executable. The order is the documented one: PATH
// first, then the places the usual installers put it on Windows.
func Locate() (string, error) {
	if p, err := exec.LookPath("mise"); err == nil {
		return p, nil
	}
	for _, c := range locateCandidates() {
		if c == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c, nil
		}
	}
	return "", ErrNotLocated
}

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

// Client runs mise. Build one with New; the zero value is not usable.
type Client struct {
	// Path is the mise executable.
	Path string
	// Dir is the working directory reads and writes default to.
	Dir string
}

// New locates mise and returns a client for it.
//
// The client's working directory is the user's home, not wherever the exe was
// launched. mise reads the nearest config above the working directory, so
// starting the app inside a project used to mix that project's tools into the
// global overview.
func New() (*Client, error) {
	p, err := Locate()
	if err != nil {
		return nil, err
	}
	return &Client{Path: p, Dir: DefaultDir()}, nil
}

// DefaultDir is the neutral directory commands run in when no explicit
// project directory is passed: the user's home, or the process directory when
// the home cannot be read.
func DefaultDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return home
	}
	cwd, _ := os.Getwd()
	return cwd
}

// NewWithPath returns a client for an explicitly chosen executable, as the
// settings page's manual path does.
func NewWithPath(path, dir string) *Client {
	return &Client{Path: path, Dir: dir}
}
