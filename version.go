package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/egoist/mygo"
)

// version is the app version; keep it equal to mygo.json's "version".
const version = "0.2.0"

// buildInfo is what `--version` prints, for bug reports.
func buildInfo() string {
	return fmt.Sprintf("mise gui go %s · MyGo %s · %s/%s",
		version, mygo.Version, runtime.GOOS, runtime.GOARCH)
}

// handleVersionFlag prints the version and reports whether it did, so main can
// stop before opening a window.
func handleVersionFlag(args []string) bool {
	for _, a := range args {
		if a == "--version" || a == "-v" || a == "version" {
			fmt.Fprintln(os.Stdout, buildInfo())
			return true
		}
	}
	return false
}
