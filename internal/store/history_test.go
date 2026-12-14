package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
)

func TestActionKind(t *testing.T) {
	cases := []struct {
		args []string
		kind string
		spec string
	}{
		{[]string{"install", "node@22.24.0"}, "install", "node@22.24.0"},
		{[]string{"uninstall", "java@17.0.21+9"}, "uninstall", "java@17.0.21+9"},
		{[]string{"use", "--global", "node@22"}, "use", "node@22"},
		{[]string{"use", "--path", `D:\work\a`, "node@20"}, "use", "node@20"},
		{[]string{"unuse", "node"}, "unuse", "node"},
		{nil, "", ""},
	}
	for _, c := range cases {
		kind, spec := actionKind(c.args)
		if kind != c.kind || spec != c.spec {
			t.Errorf("actionKind(%v) = %q, %q; want %q, %q", c.args, kind, spec, c.kind, c.spec)
		}
	}
}

func TestHistoryRecordsAndReloads(t *testing.T) {
	dir := t.TempDir()
	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	app.SetRunner(&fakeRunner{})

	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() { app.PrepareUseGlobal("node", "22.24.0") })
		ui.Button("run").OnClick(func() { app.RunPrepared() })
	}, 400, 300)

	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && len(app.History()) == 1 })

	entry := app.History()[0]
	if entry.Kind != "use" || entry.Spec != "node@22.24.0" || !entry.OK {
		t.Errorf("entry = %+v", entry)
	}
	if got := app.HistoryLabel(entry); got != "全局版本 node@22.24.0" {
		t.Errorf("label = %q", got)
	}

	// The file is what survives a restart.
	again := New()
	again.SetSettingsPath(filepath.Join(dir, "settings.json"))
	again.LoadHistory()
	if got := again.History(); len(got) != 1 || got[0].Spec != "node@22.24.0" {
		t.Errorf("reloaded history = %+v", got)
	}
}

func TestHistoryRecordsFailure(t *testing.T) {
	app := New()
	app.SetSettingsPath(filepath.Join(t.TempDir(), "settings.json"))
	app.SetRunner(&failingRunner{})

	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() { app.PrepareUseGlobal("node", "99") })
		ui.Button("run").OnClick(func() { app.RunPrepared() })
	}, 400, 300)
	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && len(app.History()) == 1 })

	entry := app.History()[0]
	if entry.OK {
		t.Error("a failed run was recorded as ok")
	}
	if !strings.Contains(entry.Err, "boom") {
		t.Errorf("err = %q", entry.Err)
	}
}

// failingRunner fails every write with a fixed message.
type failingRunner struct{ fakeRunner }

func (f *failingRunner) Run(_ context.Context, _ mise.RunOptions, args ...string) (*mise.Result, error) {
	if len(args) > 0 && args[len(args)-1] == "--dry-run" {
		return &mise.Result{}, nil
	}
	return &mise.Result{Stderr: []string{"boom"}}, errors.New("mise: boom")
}

func TestHistoryClear(t *testing.T) {
	dir := t.TempDir()
	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	app.SetRunner(&fakeRunner{})

	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() { app.PrepareUseGlobal("node", "22") })
		ui.Button("run").OnClick(func() { app.RunPrepared() })
	}, 400, 300)
	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && len(app.History()) == 1 })

	app.ClearHistory()
	if got := app.History(); len(got) != 0 {
		t.Fatalf("history = %+v, want empty", got)
	}
	// The file is cleared too.
	p, err := app.HistoryPath()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read history file: %v", err)
	}
	if strings.Contains(string(b), "node@22") {
		t.Errorf("history file still holds entries: %s", b)
	}
}

// TestClipOutputBoundsOversizedText checks the history budget: huge output is
// clipped to the limit, keeps the beginning and the failure at the end, and
// says how much was left out.
func TestClipOutputBoundsOversizedText(t *testing.T) {
	text := strings.Repeat("start line\n", 5000) + "the real error at the end"
	got := clipOutput(text, historyOutputLimit)
	if len(got) > historyOutputLimit {
		t.Fatalf("clipped output is %d bytes, limit %d", len(got), historyOutputLimit)
	}
	if !strings.HasPrefix(got, "start line") {
		t.Errorf("clipped output lost its beginning: %q", got[:40])
	}
	if !strings.HasSuffix(got, "the real error at the end") {
		t.Errorf("clipped output lost its tail: %q", got[len(got)-60:])
	}
	if !strings.Contains(got, "bytes omitted") {
		t.Errorf("clipped output does not say what was omitted: %q", got[:80])
	}
}

// TestClipOutputKeepsUTF8Valid keeps a byte budget from cutting a multi-byte
// character in half.
func TestClipOutputKeepsUTF8Valid(t *testing.T) {
	text := strings.Repeat("中文日志", 5000)
	got := clipOutput(text, 1001)
	if len(got) > 1001 {
		t.Fatalf("clipped output is %d bytes, limit 1001", len(got))
	}
	if !utf8.ValidString(got) {
		t.Fatal("clipped output is not valid UTF-8")
	}
	if !strings.Contains(got, "bytes omitted") {
		t.Error("clipped output missing the omission note")
	}
}

// TestHistoryRecordClipsHugeOutput checks the record path uses the budget and
// keeps a bounded history file for large command output.
func TestHistoryRecordClipsHugeOutput(t *testing.T) {
	app := newTestApp(t)
	huge := strings.Repeat("noise line\n", 10000) + "final failure reason"
	app.SetRunner(&fakeRunner{result: &mise.Result{Stdout: []string{huge}, Stderr: []string{huge}}})

	tt := ui.NewTester(func() {
		ui.Button("stage").OnClick(func() { app.PrepareUseGlobal("node", "22.24.0") })
		ui.Button("run").OnClick(func() { app.RunPrepared() })
	}, 400, 300)
	if err := tt.Click("stage"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("run"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return app.Busy.Peek() == "" && len(app.History()) == 1 })

	entry := app.History()[0]
	if len(entry.Stdout) > historyOutputLimit || len(entry.Stderr) > historyOutputLimit {
		t.Fatalf("history kept stdout=%d stderr=%d bytes, limit %d",
			len(entry.Stdout), len(entry.Stderr), historyOutputLimit)
	}
	if !strings.HasSuffix(strings.TrimSpace(entry.Stdout), "final failure reason") {
		t.Errorf("history lost the end of stdout: %q", entry.Stdout[len(entry.Stdout)-40:])
	}
}
