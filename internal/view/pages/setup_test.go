package pages

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
)

func TestSetupPageShowsCommand(t *testing.T) {
	app := store.New()
	tt := ui.NewTester(func() { Setup(app) }, 900, 700)

	for _, want := range []string{"未检测到 mise", setupCommand(), "复制", "我已安装，重新检测", "打开安装文档"} {
		if !tt.HasText(want) {
			t.Errorf("setup page does not show %q; texts: %v", want, tt.Texts())
		}
	}
}

func TestSetupCopyPutsCommandOnClipboard(t *testing.T) {
	app := store.New()
	tt := ui.NewTester(func() { Setup(app) }, 900, 700)

	if err := tt.Click("复制"); err != nil {
		t.Fatalf("click 复制: %v", err)
	}
	if got := tt.Clipboard(); got != setupCommand() {
		t.Errorf("clipboard = %q", got)
	}
	if !app.Copied.Peek() {
		t.Error("the copy state did not flip")
	}
	tt.Frame()
	if !tt.HasText("已复制") {
		t.Errorf("the button does not say it copied; texts: %v", tt.Texts())
	}
}

// TestSetupCommandIsPlatformSpecific keeps the guidance page from telling a
// Mac user to run winget, and a Windows user to run a POSIX shell script.
func TestSetupCommandIsPlatformSpecific(t *testing.T) {
	want := "curl https://mise.run | sh"
	if runtime.GOOS == "windows" {
		want = "winget install --id jdx.mise --exact"
	}
	if got := setupCommand(); got != want {
		t.Errorf("setupCommand() = %q, want %q", got, want)
	}
}

// TestSetupManualKey checks the paragraph under the command follows the
// platform: Windows talks about winget/zip, macOS about Homebrew, other Unix
// about the archive.
func TestSetupManualKey(t *testing.T) {
	cases := map[string]string{
		"windows": "setup.manualWindows",
		"darwin":  "setup.manualMac",
		"linux":   "setup.manualUnix",
	}
	for goos, want := range cases {
		if got := setupManualKey(goos); got != want {
			t.Errorf("setupManualKey(%q) = %q, want %q", goos, got, want)
		}
	}
}
