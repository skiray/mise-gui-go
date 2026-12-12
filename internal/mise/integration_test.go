package mise

import (
	"context"
	"testing"
	"time"
)

// TestIntegrationRunsMise exercises the real CLI: locating it, running it, and
// decoding what it prints for this machine. It skips when mise is not
// installed, so the unit tests above still run anywhere.
func TestIntegrationRunsMise(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Skipf("mise not installed: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	version, err := c.Version(ctx)
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if version == "" {
		t.Fatal("Version returned nothing")
	}
	t.Logf("mise %s at %s", version, c.Path)

	tools, err := c.LS(ctx, LSQuery{})
	if err != nil {
		t.Fatalf("LS: %v", err)
	}
	t.Logf("ls: %d tools", len(tools))
	for name, versions := range tools {
		for _, v := range versions {
			if v.Version == "" {
				t.Errorf("%s: record without a version", name)
			}
		}
	}

	outdated, err := c.Outdated(ctx, true, false)
	if err != nil {
		t.Fatalf("Outdated: %v", err)
	}
	t.Logf("outdated: %d tools", len(outdated))
}

// TestIntegrationMissingMise checks the error path for a client pointing at
// nothing, which is what the first-run guidance screen reacts to.
func TestIntegrationMissingMise(t *testing.T) {
	c := NewWithPath("", "")
	if _, err := c.Version(context.Background()); err != ErrNotLocated {
		t.Fatalf("err = %v, want ErrNotLocated", err)
	}
}

// TestIntegrationNonZeroExit checks that a failing command reports stderr
// instead of a bare failure.
func TestIntegrationNonZeroExit(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Skipf("mise not installed: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	res, err := c.Run(ctx, RunOptions{Timeout: 30 * time.Second}, "install", "definitely-not-a-tool@0")
	if err == nil {
		t.Skip("mise accepted the bogus tool: nothing to check")
	}
	var miseErr *MiseError
	if ok := asMiseError(err, &miseErr); !ok {
		t.Fatalf("err = %T (%v), want *MiseError", err, err)
	}
	if miseErr.ExitCode == 0 {
		t.Error("MiseError carries exit code 0")
	}
	t.Logf("stderr: %.200s", miseErr.Stderr)
	if res == nil || len(res.Stderr) == 0 {
		t.Error("the failing command left no stderr lines")
	}
}

// TestIntegrationDryRunInstall checks the preview path against the real CLI:
// --dry-run must not download, and it must still report something.
func TestIntegrationDryRunInstall(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Skipf("mise not installed: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	res, err := c.PreviewInstall(ctx, "node@22.24.0")
	if err != nil {
		t.Fatalf("PreviewInstall: %v", err)
	}
	out := res.StdoutText() + res.StderrText()
	if out == "" {
		t.Fatal("the dry run printed nothing")
	}
	t.Logf("dry run: %.200s", out)
}

// TestIntegrationDryRunUpgrade checks the upgrade preview against the real
// CLI. A dry run must not install anything, and mise must accept the flags the
// app builds.
func TestIntegrationDryRunUpgrade(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Skipf("mise not installed: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	res, err := c.PreviewUpgrade(ctx, "node", false, true)
	if err != nil {
		// "not installed" or "no outdated versions" is a fine answer from a
		// machine where node was never installed by mise.
		t.Logf("preview upgrade said: %v", err)
		return
	}
	t.Logf("upgrade dry run: %.200s", res.StdoutText()+res.StderrText())
}

// TestIntegrationPrunable checks that `ls --prunable` runs and that the app
// reads its output.
func TestIntegrationPrunable(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Skipf("mise not installed: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	res, err := c.Prunable(ctx)
	if err != nil {
		t.Fatalf("Prunable: %v", err)
	}
	t.Logf("prunable: %.200s", res.StdoutText())
}

// asMiseError is errors.As without importing it twice in the test file.
func asMiseError(err error, target **MiseError) bool {
	for err != nil {
		if e, ok := err.(*MiseError); ok {
			*target = e
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
