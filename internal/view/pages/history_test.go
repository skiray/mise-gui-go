package pages

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/store"
)

func TestHistoryDetailDialogShowsCommandStatusAndOutput(t *testing.T) {
	app := store.New()
	exit := 1
	entry := store.HistoryEntry{
		At:         time.Date(2026, 12, 12, 19, 30, 0, 0, time.Local),
		Kind:       "install",
		Spec:       "node@22.24.0",
		Command:    "mise install node@22.24.0",
		OK:         false,
		Level:      "failure",
		ExitCode:   &exit,
		DurationMs: 420,
		Err:        "download failed",
		Stdout:     "downloading node\ninstalling node",
		Stderr:     "warning: mirror slow",
	}

	tt := ui.NewTester(func() { HistoryDetailDialog(app) }, 900, 800)
	app.OpenHistoryDetail(entry)
	tt.Frame()

	for _, want := range []string{
		"操作详情",
		"失败",
		"2026-12-12 19:30:00",
		"安装 node@22.24.0",
		"mise install node@22.24.0",
		"download failed",
		"exit 1",
		"420 ms",
		"downloading node",
		"installing node",
		"warning: mirror slow",
		"标准输出",
		"标准错误",
		"关闭",
	} {
		if !tt.HasText(want) {
			t.Errorf("history detail is missing %q; texts: %v", want, tt.Texts())
		}
	}
}

func TestHistoryDetailDialogShowsCanceledAndEmptyOutput(t *testing.T) {
	app := store.New()
	tt := ui.NewTester(func() { HistoryDetailDialog(app) }, 900, 800)
	app.OpenHistoryDetail(store.HistoryEntry{
		At:       time.Date(2026, 12, 12, 19, 31, 0, 0, time.Local),
		Kind:     "install",
		Spec:     "node@22.24.0",
		Command:  "mise install node@22.24.0",
		OK:       false,
		Canceled: true,
	})
	tt.Frame()

	if !tt.HasText("已取消") {
		t.Errorf("canceled status missing; texts: %v", tt.Texts())
	}
	if !tt.HasText("没有输出") {
		t.Errorf("empty output hint missing; texts: %v", tt.Texts())
	}
}

func TestHistoryDetailCloses(t *testing.T) {
	app := store.New()
	app.OpenHistoryDetail(store.HistoryEntry{Kind: "install", Spec: "node@22.24.0"})
	app.CloseHistoryDetail()
	if got := app.HistoryDetail.Peek(); got != nil {
		t.Fatalf("detail did not close: %+v", got)
	}
}
