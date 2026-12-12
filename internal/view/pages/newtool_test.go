package pages

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
)

func TestNewToolDialogShowsInputs(t *testing.T) {
	app := store.New()
	app.NewToolName.Set("redis")
	tt := ui.NewTester(func() { NewToolDialog(app) }, 900, 800)
	app.NewToolOpen.Set(true)
	tt.Frame()
	for _, want := range []string{"安装新工具", "Tool", "Version", "查询远端版本", "安装", "安装后会写入全局默认版本"} {
		if !tt.HasText(want) {
			t.Errorf("new tool dialog missing %q; texts: %v", want, tt.Texts())
		}
	}
}
