package mise

import (
	"strings"
	"testing"
)

// TestErrorMessageSkipsWarningsAndTrailer pins the case that made an install
// failure look like a permission warning: mise writes WARN lines first and the
// real error after them.
func TestErrorMessageSkipsWarningsAndTrailer(t *testing.T) {
	stderr := strings.Join([]string{
		"mise WARN tool purgatory cleanup failed: 拒绝访问。 (os error 5)",
		"mise WARN failed to write cache file: C:/Users/user/AppData/Local/Temp/mise/go/remote_versions-1.msgpack.z failed create_dir_all: C:/Users/user/AppData/Local/Temp/mise/go: 拒绝访问。 (os error 5)",
		"mise ERROR Failed to install go@1.27.3: download failed: connection reset by peer",
		"mise ERROR Version: 2026.12.6 windows-x64 (2026-12-09)",
		"mise ERROR Run with --verbose or MISE_VERBOSE=1 for more information",
	}, "\n")

	got := ErrorMessage(stderr)
	if !strings.Contains(got, "Failed to install go@1.27.3") {
		t.Errorf("message = %q, want mise's ERROR line", got)
	}
	for _, unwanted := range []string{"purgatory", "cache file", "Version:", "Run with --verbose"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("message = %q, it should not carry %q", got, unwanted)
		}
	}
}

// TestErrorMessageDropsProgress checks the redrawn progress bar and the
// banner line: both are one carriage-return rewrite away from the real output.
func TestErrorMessageDropsProgress(t *testing.T) {
	var b strings.Builder
	b.WriteString("mise by @jdx — installing 1 tool\r\n")
	b.WriteString("mise ████░░░░ 0/1 · 3.0s\r")
	b.WriteString("mise ██████░░ 0/1 · 6.0s\r")
	b.WriteString("mise ERROR Failed to install node@99.0.0: no such version\n")

	got := ErrorMessage(b.String())
	if got != "Failed to install node@99.0.0: no such version" {
		t.Errorf("message = %q", got)
	}
}

// TestErrorMessageFallsBackToTheLastLine keeps a failure that named nothing
// from reporting the banner text instead.
func TestErrorMessageFallsBackToTheLastLine(t *testing.T) {
	got := ErrorMessage("mise by @jdx — installing 1 tool\nwhoops: the tool broke\n")
	if got != "whoops: the tool broke" {
		t.Errorf("message = %q, want the last line", got)
	}
}

// TestErrorMessageFallbackToWarnings checks the last resort: a command that
// only ever printed a warning still says something.
func TestErrorMessageFallbackToWarnings(t *testing.T) {
	got := ErrorMessage("mise WARN tool purgatory cleanup failed: 拒绝访问。 (os error 5)")
	if !strings.Contains(got, "purgatory") {
		t.Errorf("message = %q, want the warning kept", got)
	}
}

// TestErrorMessageEmpty covers a command killed before it printed anything.
func TestErrorMessageEmpty(t *testing.T) {
	if got := ErrorMessage("  \n\r\n"); got != "" {
		t.Errorf("message = %q, want empty", got)
	}
}

// TestMiseErrorNamesCommandAndCause keeps the exit code and arguments the UI
// shows beside the message.
func TestMiseErrorNamesCommandAndCause(t *testing.T) {
	err := &MiseError{
		Args:     []string{"install", "redis@8.6.2"},
		Stderr:   "mise WARN noise\nmise ERROR Failed to install redis@8.6.2: \"cc\" not found\n",
		ExitCode: 1,
	}
	got := err.Error()
	if !strings.HasPrefix(got, "mise install redis@8.6.2: ") {
		t.Errorf("error = %q", got)
	}
	if !strings.Contains(got, "\"cc\" not found") {
		t.Errorf("error = %q, want the cause", got)
	}
	if !strings.Contains(got, "(exit 1)") {
		t.Errorf("error = %q, want the exit code", got)
	}
	if strings.Contains(got, "noise") {
		t.Errorf("error = %q, it should not carry the warning", got)
	}
}

// TestMiseErrorWithoutStderr still names the command.
func TestMiseErrorWithoutStderr(t *testing.T) {
	err := &MiseError{Args: []string{"ls"}, ExitCode: 2}
	if got := err.Error(); got != "mise ls: no stderr (exit 2)" {
		t.Errorf("error = %q", got)
	}
}
