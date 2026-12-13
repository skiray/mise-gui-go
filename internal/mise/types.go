// Package mise wraps the mise command line: locating the executable, running
// it, and decoding the JSON it prints.
//
// It is the only package in this app allowed to start processes. Long paths,
// hidden console windows and the process tree kill live here too.
package mise

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ToolVersion is one record of `mise ls --json` (mise's JSONToolVersion).
//
// The zero value means "mise did not say": fields mise omits when they would
// be false or empty are plain zero values here, so callers must not treat
// Broken or ScheduledForPruning as meaningful without checking.
type ToolVersion struct {
	Version             string            `json:"version"`
	RequestedVersion    string            `json:"requested_version"`
	InstallPath         string            `json:"install_path"`
	Source              map[string]string `json:"source"`
	Sources             []ToolSource      `json:"sources"`
	SymlinkedTo         string            `json:"symlinked_to"`
	Broken              bool              `json:"broken"`
	ScheduledForPruning bool              `json:"scheduled_for_pruning"`
	PruneAfter          string            `json:"prune_after"`
	Installed           bool              `json:"installed"`
	Active              bool              `json:"active"`
}

// ToolSource is one entry of ToolVersion.Sources: mise emits the source
// fields flattened beside the request that entry makes, so the keys are not
// fixed (type, path, and whatever that source kind adds).
type ToolSource struct {
	Fields           map[string]string
	RequestedVersion string
}

// UnmarshalJSON flattens one source entry, keeping requested_version apart.
func (t *ToolSource) UnmarshalJSON(b []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	t.Fields = make(map[string]string, len(raw))
	for k, v := range raw {
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			continue // skip numbers/bools/null: mise only puts strings here
		}
		if k == "requested_version" {
			t.RequestedVersion = s
			continue
		}
		t.Fields[k] = s
	}
	return nil
}

// RemoteVersion is one record of `mise ls-remote <tool> --json`.
type RemoteVersion struct {
	Version    string `json:"version"`
	CreatedAt  string `json:"created_at"`
	ReleaseURL string `json:"release_url"`
	Rolling    bool   `json:"rolling"`
	Checksum   string `json:"checksum"`
	// Prerelease is nil when the source has no pre-release signal at all,
	// which is different from a confirmed stable release.
	Prerelease *bool `json:"prerelease"`
}

// IsPrerelease reports whether mise confirmed this version is a prerelease.
func (v RemoteVersion) IsPrerelease() bool { return v.Prerelease != nil && *v.Prerelease }

// OutdatedInfo is one entry of `mise outdated --json`, keyed by tool name.
//
// Bump is only filled when the command ran with --bump; Current is null for a
// requested version that is not installed.
type OutdatedInfo struct {
	Name       string            `json:"name"`
	Requested  string            `json:"requested"`
	Current    *string           `json:"current"`
	Bump       *string           `json:"bump"`
	Latest     string            `json:"latest"`
	ReleaseURL string            `json:"release_url"`
	Source     map[string]string `json:"source"`

	// Key is the tool name or key this entry was found under. mise prefixes
	// skill entries with "skill:", and may suffix the global one with ":global".
	Key string `json:"-"`
}

// SkillName returns the skill name for a "skill:" entry, and "" otherwise.
func (o OutdatedInfo) SkillName() string {
	name, ok := strings.CutPrefix(o.Key, "skill:")
	if !ok {
		return ""
	}
	return strings.TrimSuffix(name, ":global")
}

// MiseError is a mise command that exited non-zero.
type MiseError struct {
	Args     []string
	Stderr   string
	ExitCode int
}

// Error names the command and what mise said went wrong.
//
// It reports the lines ErrorMessage picked, not the first line of stderr: mise
// prints warnings before the failure, so the first line is usually irrelevant.
func (e *MiseError) Error() string {
	msg := ErrorMessage(e.Stderr)
	if msg == "" {
		msg = "no stderr"
	}
	return fmt.Sprintf("mise %s: %s (exit %d)", strings.Join(e.Args, " "), msg, e.ExitCode)
}

// errorMessageLines is how much of stderr the UI gets to explain a failure:
// mise's "what failed" line, the specific cause, and one line more.
const errorMessageLines = 3

// ErrorMessage picks the part of stderr that says why a command failed.
//
// mise prints progress and warnings first, then "mise ERROR <what>" and the
// specific cause, then a trailer ("Version:", "Run with --verbose") that says
// nothing about this run. Prefer the ERROR lines, drop the trailer, and fall
// back to the last interesting line when mise reported no error of its own.
func ErrorMessage(stderr string) string {
	var errs, notes, warns []string
	for _, line := range stderrLines(stderr) {
		if msg, ok := errorLine(line); ok {
			if !isErrorTrailer(msg) {
				errs = appendUnique(errs, msg)
			}
			continue
		}
		if isWarningLine(line) {
			warns = appendUnique(warns, line)
			continue
		}
		if !isNoiseLine(line) {
			notes = appendUnique(notes, line)
		}
	}
	picked := errs
	if len(picked) == 0 {
		// A command can fail without an ERROR line (a panic, a kill); the
		// last thing it printed is then the best clue there is.
		picked = tail(notes, 1)
	}
	if len(picked) == 0 {
		picked = tail(warns, errorMessageLines)
	}
	return strings.Join(tail(picked, errorMessageLines), "\n")
}

// stderrLines splits captured output into displayable lines: mise rewrites its
// progress bar with a carriage return and writes colour escapes even to a pipe.
func stderrLines(text string) []string {
	var out []string
	for _, frame := range strings.Split(strings.ReplaceAll(stripANSI(text), "\r\n", "\n"), "\r") {
		for _, raw := range strings.Split(frame, "\n") {
			if line := strings.TrimSpace(raw); line != "" {
				out = append(out, line)
			}
		}
	}
	return out
}

// stripANSI removes the CSI escape sequences mise uses for colour.
func stripANSI(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != 0x1b {
			b.WriteByte(s[i])
			continue
		}
		// ESC: skip the CSI introducer and its parameters, up to the final
		// byte (a letter), which ends the sequence.
		if i++; i < len(s) && s[i] == '[' {
			for i++; i < len(s) && (s[i] < '@' || s[i] > '~'); i++ {
			}
		}
	}
	return b.String()
}

// errorLine returns the message of a "mise ERROR ..." line.
func errorLine(line string) (string, bool) {
	for _, prefix := range []string{"mise ERROR ", "ERROR "} {
		if msg, ok := strings.CutPrefix(line, prefix); ok {
			return strings.TrimSpace(msg), true
		}
	}
	return "", false
}

// isErrorTrailer reports the lines mise appends to every error, which name the
// version or a flag rather than the failure.
func isErrorTrailer(msg string) bool {
	for _, prefix := range []string{"Version:", "Run with --verbose", "For more information"} {
		if strings.HasPrefix(msg, prefix) {
			return true
		}
	}
	return false
}

// isWarningLine reports a mise warning: "mise WARN ..." or its symbol form.
func isWarningLine(line string) bool {
	return strings.Contains(line, " WARN ") || strings.Contains(line, "WARN  ") || strings.Contains(line, "⚠")
}

// isNoiseLine reports progress and banner lines that carry no information.
func isNoiseLine(line string) bool {
	if strings.ContainsAny(line, "█░") || strings.HasPrefix(line, "mise by @jdx") {
		return true
	}
	return false
}

// tail returns the last n entries of list.
func tail(list []string, n int) []string {
	if len(list) <= n {
		return list
	}
	return list[len(list)-n:]
}

// appendUnique appends s unless list already ends with (or contains) it.
func appendUnique(list []string, s string) []string {
	for _, existing := range list {
		if existing == s {
			return list
		}
	}
	return append(list, s)
}
