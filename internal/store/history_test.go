package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
