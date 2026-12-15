package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
)

// These tests run the real mise CLI. They skip when it is missing, and they
// only touch temporary folders or already-installed versions: the acceptance
// checklist of the spec must not break the machine it runs on.

// acceptanceClient returns a client or skips the test.
func acceptanceClient(t *testing.T) *mise.Client {
	t.Helper()
	c, err := mise.New()
	if err != nil {
		t.Skipf("mise not installed: %v", err)
	}
	return c
}

// acceptanceWrites skips a test that runs a real mise install or use. Those
// commands write into the machine's mise data directory; they must be asked
// for explicitly, like the destructive upgrade test.
func acceptanceWrites(t *testing.T) {
	t.Helper()
	if os.Getenv("MISE_GUI_ACCEPTANCE") != "1" {
		t.Skip("set MISE_GUI_ACCEPTANCE=1 to run tests that install or change mise versions")
	}
}

// TestAcceptanceLSMatchesMise checks the listing the app shows against the JSON
// mise printed: same tools, same version counts.
func TestAcceptanceLSMatchesMise(t *testing.T) {
	c := acceptanceClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	res, err := c.Run(ctx, mise.RunOptions{Timeout: 30 * time.Second}, "ls", "--json")
	if err != nil {
		t.Fatalf("mise ls: %v", err)
	}
	raw := res.StdoutText()

	var direct map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &direct); err != nil {
		t.Fatalf("mise printed something unexpected: %v", err)
	}
	decoded, err := mise.DecodeLS([]byte(raw))
	if err != nil {
		t.Fatalf("DecodeLS: %v", err)
	}
	if len(decoded) != len(direct) {
		t.Fatalf("decoded %d tools, mise listed %d", len(decoded), len(direct))
	}

	app := New()
	app.SetRunner(c)
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))
	tt := ui.NewTester(func() {
		ui.Button("load").OnClick(func() { app.Load() })
	}, 400, 300)
	if err := tt.Click("load"); err != nil {
		t.Fatal(err)
	}
	waitForWithin(t, tt, 60*time.Second, func() bool { return !app.Loading.Peek() && app.Loaded.Peek() })

	if got, want := app.ToolCount.Peek(), len(direct); got != want {
		t.Errorf("dashboard tool count = %d, mise lists %d", got, want)
	}
	total := 0
	for _, versions := range decoded {
		total += len(versions)
	}
	if got := app.VersionCount.Peek(); got != total {
		t.Errorf("dashboard version count = %d, mise lists %d", got, total)
	}
}

// TestAcceptanceInstallIsIdempotent installs a version that is already there:
// mise must say so without failing.
func TestAcceptanceInstallIsIdempotent(t *testing.T) {
	acceptanceWrites(t)
	c := acceptanceClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// Pick a version that is installed already, so nothing is downloaded.
	tools, err := c.LS(ctx, mise.LSQuery{Installed: true})
	if err != nil {
		t.Fatalf("ls: %v", err)
	}
	var spec string
	for name, versions := range tools {
		for _, v := range versions {
			if v.Installed {
				spec = name + "@" + v.Version
				break
			}
		}
		if spec != "" {
			break
		}
	}
	if spec == "" {
		t.Skip("no installed tool to reinstall")
	}

	res, err := c.Install(ctx, spec, mise.RunOptions{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("reinstalling %s failed: %v", spec, err)
	}
	t.Logf("%s: %.200s", spec, res.StdoutText()+res.StderrText())
}

// TestAcceptanceInstallUnknownVersionFails checks the error path: a version
// that cannot exist must fail with mise's own words.
func TestAcceptanceInstallUnknownVersionFails(t *testing.T) {
	acceptanceWrites(t)
	c := acceptanceClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	// A dry run only says "would install": mise resolves the version during
	// the real run, so the error path has to be checked by running it.
	res, err := c.Install(ctx, "node@0.0.0-does-not-exist", mise.RunOptions{Timeout: 60 * time.Second})
	if err == nil {
		t.Fatalf("mise installed a version that cannot exist: %.200s", res.StdoutText()+res.StderrText())
	}
	var miseErr *mise.MiseError
	if !errors.As(err, &miseErr) {
		t.Fatalf("err = %T (%v), want *MiseError", err, err)
	}
	if miseErr.Stderr == "" {
		t.Error("the failure carried no stderr for the UI to show")
	}
	t.Logf("stderr: %.200s", miseErr.Stderr)
}

// TestAcceptanceUseInProjectTouchesOnlyThatProject pins the promise of the
// "set for project" button: one project's config changes, the global one does
// not.
func TestAcceptanceUseInProjectTouchesOnlyThatProject(t *testing.T) {
	acceptanceWrites(t)
	c := acceptanceClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mise.toml"), []byte("[tools]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	globalBefore := readIfExists(t, GlobalConfigPath())

	tools, err := c.LS(ctx, mise.LSQuery{Installed: true})
	if err != nil {
		t.Fatalf("ls: %v", err)
	}
	var name, version string
	for n, versions := range tools {
		for _, v := range versions {
			if v.Installed {
				name, version = n, v.Version
				break
			}
		}
		if name != "" {
			break
		}
	}
	if name == "" {
		t.Skip("no installed tool to point a project at")
	}

	if _, err := c.UseInProject(ctx, dir, name+"@"+version); err != nil {
		t.Fatalf("use --path: %v", err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "mise.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), name) {
		t.Errorf("the project config does not mention %s: %q", name, body)
	}
	if after := readIfExists(t, GlobalConfigPath()); after != globalBefore {
		t.Errorf("the global config changed:\nbefore %q\nafter  %q", globalBefore, after)
	}
}

func readIfExists(t *testing.T, path string) string {
	t.Helper()
	if path == "" {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

// TestAcceptanceUpgradeInstallsNewer runs a real upgrade: the tool the
// dashboard calls upgradable must get the version mise listed as latest.
//
// It downloads, so it only runs when something is actually outdated.
func TestAcceptanceUpgradeInstallsNewer(t *testing.T) {
	// This test downloads a release and replaces a version already on the
	// machine. It must not run for an ordinary "go test ./...": developers and
	// CI would silently upgrade their own tools.
	if testing.Short() || os.Getenv("MISE_GUI_ACCEPTANCE") != "1" {
		t.Skip("set MISE_GUI_ACCEPTANCE=1 to run the destructive upgrade test")
	}
	c := acceptanceClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	outdated, err := c.Outdated(ctx, true, false)
	if err != nil {
		t.Fatalf("outdated: %v", err)
	}
	var tool, latest string
	for key, info := range outdated {
		if strings.HasPrefix(key, "skill:") || info.Latest == "" {
			continue
		}
		if info.Current != nil && *info.Current == info.Latest {
			continue
		}
		tool, latest = key, info.Latest
		break
	}
	if tool == "" {
		t.Skip("nothing is outdated on this machine")
	}

	if _, err := c.Upgrade(ctx, tool, false, true, mise.RunOptions{Timeout: 4 * time.Minute}); err != nil {
		t.Fatalf("upgrade %s: %v", tool, err)
	}

	tools, err := c.LS(ctx, mise.LSQuery{Tool: tool, Installed: true})
	if err != nil {
		t.Fatalf("ls %s: %v", tool, err)
	}
	for name, versions := range tools {
		for _, v := range versions {
			if v.Version == latest {
				t.Logf("%s now has %s (was %s)", name, latest, tool)
				return
			}
		}
	}
	t.Fatalf("%s was upgraded but %s is not installed: %+v", tool, latest, tools)
}

// TestAcceptancePinnedPathIsUsed pins the mise the app itself found and
// checks that a read then goes through that file.
func TestAcceptancePinnedPathIsUsed(t *testing.T) {
	c := acceptanceClient(t)

	app := New()
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))
	tt := ui.NewTester(func() {
		ui.Button("pin").OnClick(func() { _ = app.SetMisePath(c.Path) })
	}, 400, 300)
	if err := tt.Click("pin"); err != nil {
		t.Fatal(err)
	}
	waitForWithin(t, tt, 60*time.Second, func() bool { return app.Loaded.Peek() && !app.Loading.Peek() })

	if got := app.MisePath.Peek(); got != c.Path {
		t.Errorf("the app reads %q, want the pinned %q", got, c.Path)
	}
	if app.MiseVersion.Peek() == "" {
		t.Error("the pinned path produced no version")
	}
	if app.Error.Peek() != "" {
		t.Errorf("pinning reported an error: %q", app.Error.Peek())
	}
	t.Logf("pinned %s, version %s", c.Path, app.MiseVersion.Peek())
}

// TestAcceptanceDiskUsageIsReal measures the installs folder this machine
// actually has: three node versions live there, so it cannot be empty.
func TestAcceptanceDiskUsageIsReal(t *testing.T) {
	acceptanceClient(t) // skips when mise is absent

	app := New()
	tt := ui.NewTester(func() {
		ui.Button("measure").OnClick(func() { app.LoadDiskUsage() })
	}, 400, 300)
	if err := tt.Click("measure"); err != nil {
		t.Fatal(err)
	}
	waitForWithin(t, tt, 30*time.Second, func() bool { return !app.DiskBusy.Peek() && app.DiskUsage.Peek() > 0 })

	t.Logf("%s in %s", HumanBytes(app.DiskUsage.Peek()), mise.InstallsDir())
}
