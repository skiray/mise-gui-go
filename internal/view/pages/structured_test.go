package pages

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
)

func TestStructuredConfigDialogShowsSections(t *testing.T) {
	app := store.New()
	app.StructuredHTTPTimeout.Set("30s")
	tt := ui.NewTester(func() { StructuredConfigDialog(app) }, 1000, 900)
	app.StructuredOpen.Set(true)
	tt.Frame()

	for _, want := range []string{"结构化设置", "运行时设置", "网络代理", "Java 别名", "HTTP 超时", "恢复默认别名", "预览变更"} {
		if !tt.HasText(want) {
			t.Errorf("structured dialog missing %q; texts: %v", want, tt.Texts())
		}
	}
}

func TestScanDirRiskDialogConfirmsAndCancels(t *testing.T) {
	app := store.New()
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))
	app.PendingScanDir.Set(`C:\`)
	tt := ui.NewTester(func() { ScanDirRiskDialog(app) }, 900, 700)
	tt.Frame()
	if !tt.HasText("确认扫描范围") {
		t.Fatalf("risk dialog not shown; texts: %v", tt.Texts())
	}
	if err := tt.Click("仍然添加"); err != nil {
		t.Fatalf("click add anyway: %v", err)
	}
	if app.PendingScanDir.Peek() != "" {
		t.Fatal("risk dialog did not clear after confirming")
	}
	if len(app.ScanDirs()) != 1 || !strings.Contains(app.ScanDirs()[0], "C:") {
		t.Fatalf("confirmed root not added: %v", app.ScanDirs())
	}
}
