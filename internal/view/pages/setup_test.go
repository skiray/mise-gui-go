package pages

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
)

const wantSetupCommand = "winget install --id jdx.mise --exact"

func TestSetupPageShowsCommand(t *testing.T) {
	app := store.New()
	tt := ui.NewTester(func() { Setup(app) }, 900, 700)

	for _, want := range []string{"未检测到 mise", wantSetupCommand, "复制", "我已安装，重新检测", "打开安装文档"} {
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
	if got := tt.Clipboard(); got != wantSetupCommand {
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
