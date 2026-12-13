package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"mise-gui-go/internal/mise"
)

// historyLimit keeps the file small: the dashboard shows the last few anyway.
const historyLimit = 200

// HistoryEntry is one finished write, as the dashboard lists it and the
// detail dialog shows it.
type HistoryEntry struct {
	At            time.Time `json:"at"`
	Kind          string    `json:"kind"`          // install, use, uninstall, unuse, upgrade, prune, trust, config
	Spec          string    `json:"spec"`          // tool@version, a path for config/trust, or empty for "all"
	Dir           string    `json:"dir,omitempty"` // the project, for `use --path`
	Command       string    `json:"command,omitempty"`
	OK            bool      `json:"ok"`
	Canceled      bool      `json:"canceled,omitempty"`
	Level         string    `json:"level,omitempty"` // success, failure, canceled
	ExitCode      *int      `json:"exitCode,omitempty"`
	DurationMs    int64     `json:"durationMs,omitempty"`
	Err           string    `json:"err,omitempty"`
	Stdout        string    `json:"stdout,omitempty"`
	Stderr        string    `json:"stderr,omitempty"`
	StdoutSnippet string    `json:"stdoutSnippet,omitempty"`
	StderrSnippet string    `json:"stderrSnippet,omitempty"`
}

// HistoryPath is where finished writes are kept.
func (a *App) HistoryPath() (string, error) {
	settings, err := a.settingsFile()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(settings), "history.json"), nil
}

// History returns the finished writes, newest first.
//
// It reads the revision signal, so a binding that calls it follows changes.
func (a *App) History() []HistoryEntry {
	_ = a.historyRev.Get()
	a.mu.Lock()
	out := append([]HistoryEntry(nil), a.history...)
	a.mu.Unlock()
	// Newest first, whatever order the file was written in.
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out
}

// OpenHistoryDetail shows one finished write in the detail dialog.
func (a *App) OpenHistoryDetail(e HistoryEntry) {
	a.HistoryDetail.Set(&e)
}

// CloseHistoryDetail dismisses the detail dialog.
func (a *App) CloseHistoryDetail() {
	a.HistoryDetail.Set(nil)
}

// WithHistory fills the list, as a loaded history file leaves it. Tests and
// previews use it instead of writing records.
func (a *App) WithHistory(entries []HistoryEntry) {
	a.mu.Lock()
	a.history = append([]HistoryEntry(nil), entries...)
	a.mu.Unlock()
	a.historyRev.Set(a.historyRev.Peek() + 1)
}

// LoadHistory reads the history file. A missing file is a first run.
func (a *App) LoadHistory() {
	p, err := a.HistoryPath()
	if err != nil {
		return
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var entries []HistoryEntry
	if err := json.Unmarshal(b, &entries); err != nil {
		return
	}
	a.mu.Lock()
	a.history = entries
	a.mu.Unlock()
	a.historyRev.Set(a.historyRev.Peek() + 1)
}

// record appends one finished write and saves the file. Main thread only.
func (a *App) record(kind, spec, dir, command string, res *mise.Result, runErr error, duration time.Duration) {
	entry := HistoryEntry{
		At:         time.Now(),
		Kind:       kind,
		Spec:       spec,
		Dir:        dir,
		Command:    command,
		OK:         runErr == nil,
		Level:      "success",
		DurationMs: duration.Milliseconds(),
	}
	if runErr != nil {
		entry.Err = errText(runErr)
		entry.Level = "failure"
	}
	if res != nil {
		entry.Canceled = res.Canceled
		entry.Stdout = res.StdoutText()
		entry.Stderr = res.StderrText()
		entry.StdoutSnippet = snippet(entry.Stdout)
		entry.StderrSnippet = snippet(entry.Stderr)
		code := res.ExitCode
		entry.ExitCode = &code
		if entry.Canceled {
			entry.Level = "canceled"
		}
	}

	a.mu.Lock()
	a.history = append(a.history, entry)
	if len(a.history) > historyLimit {
		a.history = a.history[len(a.history)-historyLimit:]
	}
	a.mu.Unlock()
	a.historyRev.Set(a.historyRev.Peek() + 1)
	_ = a.saveHistory()
}

// saveHistory writes the file, creating its directory.
func (a *App) saveHistory() error {
	p, err := a.HistoryPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	a.mu.Lock()
	entries := append([]HistoryEntry(nil), a.history...)
	a.mu.Unlock()

	b, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(p, b, 0o644)
}

// ClearHistory empties the list and the file. The settings page asks for
// confirmation first (AskClearHistory); this is the confirmation's yes.
func (a *App) ClearHistory() {
	a.ClearHistoryPending.Set(false)
	a.clearHistory()
}

// clearHistory does the emptying behind the confirmation.
func (a *App) clearHistory() {
	a.mu.Lock()
	a.history = nil
	a.mu.Unlock()
	a.historyRev.Set(a.historyRev.Peek() + 1)
	_ = a.saveHistory()
}

// AskClearHistory opens the confirmation dialog: one click should not be able
// to erase the whole operation record outright.
func (a *App) AskClearHistory() { a.ClearHistoryPending.Set(true) }

// CancelClearHistory drops the confirmation without clearing anything.
func (a *App) CancelClearHistory() { a.ClearHistoryPending.Set(false) }

// snippet keeps the first three non-empty lines for a one-glance preview.
func snippet(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	out := make([]string, 0, 3)
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		out = append(out, line)
		if len(out) == 3 {
			break
		}
	}
	return strings.Join(out, "\n")
}

// actionKind names a staged command's kind and subject for the history.
func actionKind(args []string) (kind, spec string) {
	if len(args) == 0 {
		return "", ""
	}
	kind = args[0]
	// The subject is the last argument that is not a flag or a flag's value.
	for i := len(args) - 1; i > 0; i-- {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if args[i-1] == "--path" || args[i-1] == "-p" {
			continue
		}
		spec = arg
		break
	}
	return kind, spec
}
