package main

import (
	"strings"
	"testing"
)

func TestBuildInfoNamesBothVersions(t *testing.T) {
	got := buildInfo()
	for _, want := range []string{"mise gui go " + version, "MyGo", "windows"} {
		if !strings.Contains(got, want) {
			t.Errorf("buildInfo() = %q, missing %q", got, want)
		}
	}
}

// TestVersionFlagIsRecognised keeps support requests cheap: the flag must not
// fall through to opening a window.
func TestVersionFlagIsRecognised(t *testing.T) {
	for _, args := range [][]string{{"--version"}, {"-v"}, {"version"}, {"--help", "--version"}} {
		if !handleVersionFlag(args) {
			t.Errorf("%v did not trigger the version output", args)
		}
	}
	for _, args := range [][]string{nil, {"--install"}, {"-x"}} {
		if handleVersionFlag(args) {
			t.Errorf("%v triggered the version output", args)
		}
	}
}
