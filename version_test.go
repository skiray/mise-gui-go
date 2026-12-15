package main

import (
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestBuildInfoNamesBothVersions(t *testing.T) {
	got := buildInfo()
	for _, want := range []string{"mise gui go " + version, "MyGo", runtime.GOOS} {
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

// TestVersionMatchesMygoConfig keeps `--version` and the build's version in
// step: a release tag, the app's about line and the update manifests all read
// one of the two.
func TestVersionMatchesMygoConfig(t *testing.T) {
	b, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Version != version {
		t.Errorf("mygo.json version = %q, version.go = %q", cfg.Version, version)
	}
}
