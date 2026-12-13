package store

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
)

// RunDiagnostic runs one of the read-only commands the reference app uses for
// troubleshooting: current, which, env -J or settings ls --json-extended.
func (a *App) RunDiagnostic(kind string) {
	tool := strings.TrimSpace(a.DiagTool.Peek())
	args := []string{}
	switch kind {
	case "current":
		args = []string{"current"}
	case "which":
		if tool == "" {
			a.DiagCommand.Set("")
			a.DiagOutput.Set(a.T("diag.toolRequired"))
			return
		}
		args = []string{"which", tool}
	case "env":
		args = []string{"env", "-J"}
	case "settings":
		args = []string{"settings", "ls", "--json-extended"}
	default:
		return
	}
	runner, err := a.run()
	if err != nil {
		a.DiagOutput.Set(a.T("notice.notFound"))
		return
	}
	c := ui.Current()
	// Tag the answer with a request id, as the other async panels do: the
	// answer of an older, slower diagnostic must not overwrite the pane of
	// the one the user asked for last.
	id := a.diagID.Add(1)
	a.DiagBusy.Set(true)
	a.DiagCommand.Set(mise.CommandText(args...))
	a.DiagOutput.Set(a.T("diag.running"))
	empty := a.T("diag.empty")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		res, runErr := runner.Run(ctx, mise.RunOptions{Timeout: 60 * time.Second}, args...)
		text := ""
		if res != nil {
			text = strings.TrimSpace(res.StdoutText())
			if text == "" {
				text = strings.TrimSpace(res.StderrText())
			}
		}
		if runErr != nil {
			if text != "" {
				text += "\n"
			}
			text += errText(runErr)
		}
		if text == "" {
			text = empty
		}
		c.Post(func() {
			if a.diagID.Load() != id {
				return
			}
			a.DiagBusy.Set(false)
			a.DiagOutput.Set(text)
		})
	}()
}
