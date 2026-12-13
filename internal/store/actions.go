package store

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/i18n"
	"mise-gui-go/internal/mise"
)

// logLimit bounds the streaming output the UI keeps.
const logLimit = 2000

// pending is an action waiting for the user to confirm: the command, the
// message shown when it works, and anything to run afterwards.
type pending struct {
	label  string
	args   []string
	after  []string
	notice string
	// dir is the project the action edits, for `use --path`.
	dir string
	// rescan names a project to re-read after success (trust).
	rescan string
}

// Log returns the output of the running or last command.
//
// It reads the log revision, so a binding calling it re-runs as lines arrive.
func (a *App) Log() []string {
	_ = a.logRev.Get()
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.log...)
}

// Remote returns the versions fetched by LoadRemote.
func (a *App) Remote() []mise.RemoteVersion {
	_ = a.remoteRev.Get()
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]mise.RemoteVersion(nil), a.remote...)
}

// WithRemote fills the install panel's version list, as LoadRemote leaves it.
// Tests and previews use it instead of asking mise.
func (a *App) WithRemote(tool string, versions []mise.RemoteVersion) {
	a.mu.Lock()
	a.remote = versions
	a.mu.Unlock()
	a.remoteRev.Set(a.remoteRev.Peek() + 1)
	a.RemoteTools.Set(tool)
}

// appendLog keeps one line of command output. It runs on a reader goroutine,
// so it only touches the mutex-guarded slice and posts the signal bump.
func (a *App) appendLog(c *ui.Context, line string) {
	a.mu.Lock()
	if len(a.log) == logLimit {
		copy(a.log, a.log[1:])
		a.log[len(a.log)-1] = line
	} else {
		a.log = append(a.log, line)
	}
	a.mu.Unlock()
	c.Post(func() { a.logRev.Set(a.logRev.Peek() + 1) })
}

// clearLog empties the stream before a new command. Main thread only.
func (a *App) clearLog() {
	a.mu.Lock()
	a.log = nil
	a.mu.Unlock()
	a.logRev.Set(a.logRev.Peek() + 1)
}

// ClearLog empties the streamed output, as the panel's button does.
func (a *App) ClearLog() { a.clearLog() }

// WithLog fills the output panel, as a finished command leaves it. Tests and
// previews use it instead of running mise.
func (a *App) WithLog(lines []string) {
	a.mu.Lock()
	a.log = append([]string(nil), lines...)
	a.mu.Unlock()
	a.logRev.Set(a.logRev.Peek() + 1)
}

// LoadRemote fetches the versions of a tool that could be installed.
func (a *App) LoadRemote(tool string) {
	c := ui.Current()
	id := a.remoteID.Add(1)
	runner, err := a.run()
	if err != nil {
		c.Post(func() {
			if a.remoteID.Load() == id {
				a.Error.Set(a.T("notice.notFound"))
			}
		})
		return
	}
	a.RemoteTools.Set(tool)
	a.Pick.Set("")
	a.Preview.Set("")
	a.Command.Set("")
	a.ClearAction()

	// Signals are not safe off the UI thread: read everything the goroutine
	// will need before starting it.
	prerelease := a.RemotePrerelease.Peek()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		versions, err := runner.RemoteVersions(ctx, tool, prerelease)
		c.Post(func() {
			if a.remoteID.Load() != id {
				return
			}
			msg := ""
			if err != nil {
				msg = errText(err)
			}
			a.mu.Lock()
			a.remote = versions
			a.mu.Unlock()
			a.remoteRev.Set(a.remoteRev.Peek() + 1)
			if msg != "" {
				a.Error.Set(msg)
			}
		})
	}()
}

// Prepare stages an action: it shows the command, and the dry run of it so the
// user knows exactly what confirming does.
func (a *App) Prepare(label string, args ...string) {
	a.prepare(label, "", nil, args...)
}

// PrepareThen stages an action whose success shows notice and then runs after.
func (a *App) PrepareThen(label, notice string, after []string, args ...string) {
	a.prepare(label, notice, after, args...)
}

func (a *App) prepare(label, notice string, after []string, args ...string) {
	c := ui.Current()
	// Any new staged action invalidates an older dry run still in flight.
	id := a.previewID.Add(1)
	a.Previewing.Set(false)
	runner, err := a.run()
	if err != nil {
		a.Error.Set(a.T("notice.notFound"))
		return
	}
	p := &pending{label: label, args: args, after: after, notice: notice}
	a.mu.Lock()
	a.pendingAction = p
	a.mu.Unlock()
	if len(args) > 0 {
		a.StagedKind.Set(args[0])
	}
	a.StagedAfter.Set("")
	if len(after) > 0 {
		a.StagedAfter.Set(mise.CommandText(after...))
	}
	a.StagedImpact.Set("")

	a.ActionLabel.Set(label)
	a.Command.Set(mise.CommandText(args...))
	a.Preview.Set("")
	a.Previewing.Set(false)

	if !supportsDryRun(args) {
		a.Preview.Set(a.T("tools.noDryRun"))
		return
	}
	a.Previewing.Set(true)
	a.Preview.Set(a.T("tools.previewing"))
	// The dry run reports in the language that was current when it started.
	lang := i18n.Lang(a.Lang.Peek())
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		dry := append(append([]string(nil), args...), "--dry-run")
		res, err := runner.Run(ctx, mise.RunOptions{Timeout: 30 * time.Second}, dry...)
		text := ""
		if res != nil {
			text = strings.TrimSpace(res.StdoutText())
			if text == "" {
				text = strings.TrimSpace(res.StderrText())
			}
		}
		if err != nil && text == "" {
			text = i18n.T(lang, "tools.previewFailed", errText(err))
		}
		if text == "" {
			text = i18n.T(lang, "tools.previewEmpty")
		}
		c.Post(func() {
			if a.previewID.Load() != id {
				return
			}
			a.Previewing.Set(false)
			a.Preview.Set(text)
		})
	}()
}

// supportsDryRun reports whether mise accepts --dry-run for this command.
func supportsDryRun(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "install", "use", "uninstall", "prune", "upgrade":
		return true
	}
	return false
}

// ClearAction drops a staged action without running it.
func (a *App) ClearAction() {
	a.mu.Lock()
	a.pendingAction = nil
	a.mu.Unlock()
	a.previewID.Add(1) // discard a dry run still in flight
	a.Previewing.Set(false)
	a.ActionLabel.Set("")
	a.StagedTool.Set("")
	a.StagedVersion.Set("")
	a.StagedRequest.Set("")
	a.StagedConfigPath.Set("")
	a.StagedAfter.Set("")
	a.StagedImpact.Set("")
	a.StagedKind.Set("")
	// Picking a version also selects it in the install panel; clearing the
	// action must clear the selection too, or the panel's Run button would
	// launch an install the user never confirmed.
	a.Pick.Set("")
	a.Command.Set("")
	a.Preview.Set("")
}

// staged returns the staged action, if any.
func (a *App) staged() *pending {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.pendingAction
}

// RunPrepared runs the staged action, streaming its output, then reloads.
func (a *App) RunPrepared() {
	p := a.staged()
	if p == nil || a.Busy.Peek() != "" {
		return
	}
	c := ui.Current()
	runner, err := a.run()
	if err != nil {
		a.Error.Set(a.T("notice.notFound"))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	a.setCmdCancel(cancel)
	a.clearLog()
	a.Busy.Set(mise.CommandText(p.args...))
	a.Error.Set("")
	a.ActionError.Set("")
	a.Notice.Set("")

	stream := mise.RunOptions{
		Timeout:  10 * time.Minute,
		OnStdout: func(line string) { a.appendLog(c, line) },
		OnStderr: func(line string) { a.appendLog(c, line) },
	}
	go func() {
		defer func() {
			a.setCmdCancel(nil)
			cancel()
		}()
		start := time.Now()
		lockBefore := mise.SnapshotLockfiles()
		res, runErr := runner.Run(ctx, stream, p.args...)
		command := mise.CommandText(p.args...)
		if runErr == nil && len(p.after) > 0 {
			after := mise.RunOptions{
				Timeout:  time.Minute,
				OnStdout: func(line string) { a.appendLog(c, line) },
				OnStderr: func(line string) { a.appendLog(c, line) },
			}
			afterRes, afterErr := runner.Run(ctx, after, p.after...)
			res = mergeResults(res, afterRes)
			command += " && " + mise.CommandText(p.after...)
			if afterErr != nil {
				runErr = afterErr
			}
		}
		kind, spec := actionKind(p.args)
		duration := time.Since(start)
		cleaned := 0
		if runErr != nil && res != nil {
			cleaned = len(mise.CleanupLockfiles(lockBefore, res.StdoutText()+res.StderrText()))
		}
		c.Post(func() {
			a.Busy.Set("")
			a.record(kind, spec, p.dir, command, res, runErr, duration)
			if runErr != nil {
				msg := errText(runErr)
				if res != nil {
					output := strings.ToLower(res.StderrText())
					if strings.Contains(output, "compile") ||
						strings.Contains(output, "`cc` not found") ||
						strings.Contains(output, "`make` not found") {
						msg += "\n" + a.T("notice.needBuildTools")
					}
				}
				if cleaned > 0 {
					msg += "\n" + a.T("notice.lockCleaned", cleaned)
				}
				// An action failure goes to its own banner: a background read
				// must not be able to wipe what the failed command said.
				a.ActionError.Set(msg)
				return
			}
			a.Notice.Set(p.notice)
			if kind == "self-update" {
				a.MiseUpdateChecked.Set(false)
				a.MiseLatest.Set("")
				a.MiseUpdateAvailable.Set(false)
			}
			a.ClearAction()
			if p.rescan != "" {
				a.RescanProject(p.rescan)
			}
			a.Load()
		})
	}()
}

// mergeResults joins the output of a primary command and its follow-up so one
// history entry holds everything the user saw in the log.
func mergeResults(a, b *mise.Result) *mise.Result {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	a.Stdout = append(a.Stdout, b.Stdout...)
	a.Stderr = append(a.Stderr, b.Stderr...)
	a.Canceled = a.Canceled || b.Canceled
	if b.ExitCode != 0 {
		a.ExitCode = b.ExitCode
	}
	return a
}

// setCmdCancel stores the cancel function of the running command.
func (a *App) setCmdCancel(fn context.CancelFunc) {
	a.cancelMu.Lock()
	a.cmdCancel = fn
	a.cancelMu.Unlock()
}

// setScanCancel stores the cancel function of the running project scan.
func (a *App) setScanCancel(fn context.CancelFunc) {
	a.cancelMu.Lock()
	a.scanCancel = fn
	a.cancelMu.Unlock()
}

// CancelCommand stops the running command, if any.
func (a *App) CancelCommand() {
	a.cancelMu.Lock()
	fn := a.cmdCancel
	a.cancelMu.Unlock()
	if fn != nil {
		fn()
	}
}

// CancelScan stops the project scan, if any. It must not touch the command's
// cancel function: a scan and an install can overlap.
func (a *App) CancelScan() {
	a.cancelMu.Lock()
	fn := a.scanCancel
	a.cancelMu.Unlock()
	if fn != nil {
		fn()
	}
}

// Cancel is the command-stop shortcut kept for callers that predate the
// separate scan button.
func (a *App) Cancel() { a.CancelCommand() }

// PreviewInstall shows what installing tool@version would do.
func (a *App) PreviewInstall(tool, version string) {
	spec := tool + "@" + version
	a.Pick.Set(version)
	a.StagedTool.Set(tool)
	a.StagedVersion.Set(version)
	a.PrepareThen(a.T("notice.install", spec), a.T("notice.installed", spec), nil, "install", spec)
}

// PrepareUseGlobal stages pointing the global config at tool@version.
func (a *App) PrepareUseGlobal(tool, version string) {
	spec := tool + "@" + version
	a.StagedTool.Set(tool)
	a.StagedVersion.Set(version)
	a.PrepareThen(a.T("notice.setGlobal", spec), a.T("notice.globalSet", spec), nil, "use", "--global", spec)
	a.StagedImpact.Set(GlobalConfigPath())
}

// PrepareUseProject stages pointing one project's config at tool@version.
func (a *App) PrepareUseProject(projectDir, tool, version string) {
	spec := tool + "@" + version
	a.StagedTool.Set(tool)
	a.StagedVersion.Set(version)
	a.PrepareThen(a.T("notice.setProject", spec, projectDir),
		a.T("notice.projectSet", projectDir, spec), nil, "use", "--path", projectDir, spec)
	a.StagedImpact.Set(projectDir)
	a.mu.Lock()
	if a.pendingAction != nil {
		a.pendingAction.dir = projectDir
	}
	a.mu.Unlock()
}

// PrepareUninstall stages removing one installed version.
//
// requested is the version exactly as the config wrote it ("22"), which is not
// the installed version ("22.24.0"). source is the config file mise named as
// the request's source. When alsoUnuse is set, the same file is edited with
// unuse --path: passing no --global/--path would let mise pick whichever
// config happens to be loaded in the app's working directory, and omitting the
// version would remove every request for the tool instead of this one.
func (a *App) PrepareUninstall(tool, version, requested, source string, alsoUnuse bool) {
	spec := tool + "@" + version
	a.StagedTool.Set(tool)
	a.StagedVersion.Set(version)
	a.StagedRequest.Set(requested)
	a.StagedConfigPath.Set(source)

	args := []string{"uninstall", "-y", spec}
	var after []string
	label := a.T("notice.uninstall", spec)
	notice := a.T("notice.uninstalled", spec)
	if alsoUnuse && requested != "" {
		after = unuseArgs(tool, requested, source)
		label = a.T("notice.uninstallCfg", spec)
		notice = a.T("notice.uninstalledCfg", spec)
	}
	a.PrepareThen(label, notice, after, args...)
	if source != "" {
		a.StagedImpact.Set(source)
	} else {
		a.StagedImpact.Set(GlobalConfigPath())
	}
}

// unuseArgs edits the config file the request came from, matching the version
// literally. --no-prune keeps unuse from deleting other installations: the
// uninstall step above already removed the version the user chose.
func unuseArgs(tool, requested, source string) []string {
	args := []string{"unuse", "-y", "--no-prune"}
	if source != "" {
		args = append(args, "--path", source)
	} else {
		args = append(args, "--global")
	}
	return append(args, tool+"@"+requested)
}

// PrepareUninstallTool stages removing every installed version of one tool,
// then removing its global config request. The version-by-version path stays
// for users who want to keep one version.
func (a *App) PrepareUninstallTool(tool string) {
	a.StagedTool.Set(tool)
	a.StagedVersion.Set("")
	a.StagedRequest.Set("")
	a.StagedConfigPath.Set(GlobalConfigPath())
	a.PrepareThen(
		a.T("notice.uninstallTool", tool),
		a.T("notice.uninstalledTool", tool),
		[]string{"use", "--global", "--remove", tool},
		"uninstall", "--all", "-y", tool,
	)
	a.StagedImpact.Set(GlobalConfigPath())
}

// PrepareUpgrade stages upgrading one tool, or everything when tool is empty.
//
// The app's "upgradable" count comes from `outdated --inactive`, which includes
// versions no config asks for, so the upgrade has to look at those too:
// without --inactive mise answers "All tools are up to date" for a tool that
// nothing requests, which would make the button do nothing.
func (a *App) PrepareUpgrade(tool string, bump bool) {
	args := []string{"upgrade"}
	label := "notice.upgradeAll"
	notice := "notice.upgradedAll"
	if tool != "" {
		args = append(args, tool)
		label, notice = "notice.upgrade", "notice.upgraded"
	}
	args = append(args, "--inactive")
	if bump {
		args = append(args, "--bump")
	}
	// The "all" keys have no placeholder: handing them the empty tool would
	// print "%!(EXTRA string=)" in the staged title.
	if tool != "" {
		a.PrepareThen(a.T(label, tool), a.T(notice, tool), nil, args...)
		return
	}
	a.PrepareThen(a.T(label), a.T(notice), nil, args...)
}

// PreparePrune stages removing the versions nothing selects.
func (a *App) PreparePrune() {
	a.PrepareThen(a.T("notice.prune"), a.T("notice.pruned"), nil, "prune", "--tools")
}

// LoadPrunable fetches what `mise prune` would remove, for the panel to show
// before anything is deleted.
func (a *App) LoadPrunable() {
	c := ui.Current()
	id := a.pruneID.Add(1)
	runner, err := a.run()
	if err != nil {
		c.Post(func() {
			if a.pruneID.Load() == id {
				a.Error.Set(a.T("notice.notFound"))
			}
		})
		return
	}
	a.PruneList.Set(a.T("tools.previewing"))
	empty := a.T("notice.pruneNone")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		res, err := runner.Run(ctx, mise.RunOptions{Timeout: 60 * time.Second}, "ls", "--prunable")
		text := ""
		if res != nil {
			text = strings.TrimSpace(res.StdoutText())
			if text == "" {
				text = strings.TrimSpace(res.StderrText())
			}
		}
		if err != nil && text == "" {
			text = errText(err)
		}
		if text == "" {
			text = empty
		}
		c.Post(func() {
			if a.pruneID.Load() != id {
				return
			}
			a.PruneList.Set(text)
		})
	}()
}
