package mise

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"time"
)

// DefaultReadTimeout and DefaultWriteTimeout bound read-only and write
// commands. A write may take minutes (a JDK download), a read should not.
const (
	DefaultReadTimeout  = 20 * time.Second
	DefaultWriteTimeout = 10 * time.Minute

	// ringLines is how much output the UI can scroll back through.
	ringLines = 2000
	// killGrace is how long a canceled command gets to exit on its own before
	// its process tree is killed.
	killGrace = 2 * time.Second
)

// ErrNotLocated means Locate found no mise executable.
var ErrNotLocated = errors.New("mise: executable not found (is mise installed?)")

// Result is what a finished command left behind.
type Result struct {
	// Stdout and Stderr keep the last ringLines lines of each stream. mise
	// prints JSON on stdout and progress warnings on stderr, so both matter.
	Stdout []string
	Stderr []string
	// ExitCode is the process exit status, or -1 when the command never ran.
	ExitCode int
	// Canceled reports that ctx ended the command.
	Canceled bool
}

// StdoutText joins stdout with newlines.
func (r *Result) StdoutText() string { return joinLines(r.Stdout) }

// StderrText joins stderr with newlines.
func (r *Result) StderrText() string { return joinLines(r.Stderr) }

func joinLines(lines []string) string {
	n := 0
	for _, l := range lines {
		n += len(l) + 1
	}
	b := make([]byte, 0, n)
	for _, l := range lines {
		b = append(b, l...)
		b = append(b, '\n')
	}
	return string(b)
}

// RunOptions tunes one command.
type RunOptions struct {
	// Timeout bounds the command; 0 uses DefaultReadTimeout.
	Timeout time.Duration
	// Dir is the working directory; "" keeps the process one.
	Dir string
	// OnStdout and OnStderr see each line as it arrives, on the reader
	// goroutine. They must not block: the UI should hand the line to a channel.
	OnStdout func(line string)
	OnStderr func(line string)
}

// Run executes mise with args and waits for it.
//
// A non-zero exit returns a *MiseError carrying stderr, so the UI can show
// what mise said instead of a bare "failed". A canceled context kills the
// process tree and returns a Result with Canceled set; the error then wraps
// context.Canceled.
func (c *Client) Run(ctx context.Context, opts RunOptions, args ...string) (*Result, error) {
	if c == nil || c.Path == "" {
		return nil, ErrNotLocated
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultReadTimeout
	}
	cmd := exec.Command(c.Path, args...)
	cmd.Dir = opts.Dir
	if cmd.Dir == "" {
		// Run from a neutral directory unless a caller names one: mise's
		// answer depends on the nearest config above the working directory.
		cmd.Dir = c.Dir
	}
	// The environment is passed through untouched: mise reads MISE_* and the
	// user's own configuration, and inventing env here changes what it does.
	cmd.Env = nil
	cmd.Stdin = nil // nothing may prompt: the app is not a terminal
	hideWindow(cmd)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("mise: stdout pipe: %w", err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("mise: stderr pipe: %w", err)
	}

	out := newRing(ringLines)
	errOut := newRing(ringLines)
	start := time.Now()

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("mise: start %s: %w", c.Path, err)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		scanLines(stdoutPipe, out, opts.OnStdout)
	}()
	go func() {
		defer wg.Done()
		scanLines(stderrPipe, errOut, opts.OnStderr)
	}()

	// Wait only after both readers hit EOF: exec's own docs warn about
	// closing the pipes under a reader.
	done := make(chan error, 1)
	go func() {
		wg.Wait()
		done <- cmd.Wait()
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	canceled := false
	var waitErr error
	select {
	case waitErr = <-done:
	case <-ctx.Done():
		canceled = true
		select {
		case waitErr = <-done:
		case <-time.After(killGrace):
			killTree(cmd.Process.Pid)
			waitErr = <-done
		}
	case <-timer.C:
		canceled = true
		killTree(cmd.Process.Pid)
		waitErr = <-done
	}

	res := &Result{
		Stdout:   out.snapshot(),
		Stderr:   errOut.snapshot(),
		ExitCode: 0,
		Canceled: canceled,
	}
	if canceled {
		return res, fmt.Errorf("mise %v: canceled after %s: %w", args, time.Since(start).Round(time.Millisecond), context.Canceled)
	}
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
			return res, &MiseError{Args: args, Stderr: res.StderrText(), ExitCode: res.ExitCode}
		}
		return res, fmt.Errorf("mise: wait: %w", waitErr)
	}
	return res, nil
}

// scanLines copies a pipe into a ring buffer, reporting each line.
func scanLines(r interface{ Read([]byte) (int, error) }, dst *ring, onLine func(string)) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024) // mise can print long lines
	for sc.Scan() {
		line := sc.Text()
		dst.add(line)
		if onLine != nil {
			onLine(line)
		}
	}
}

// ring keeps the last max lines of a stream.
type ring struct {
	mu    sync.Mutex
	max   int
	lines []string
}

func newRing(max int) *ring { return &ring{max: max} }

func (r *ring) add(line string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.lines) == r.max {
		copy(r.lines, r.lines[1:])
		r.lines[len(r.lines)-1] = line
		return
	}
	r.lines = append(r.lines, line)
}

func (r *ring) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.lines))
	copy(out, r.lines)
	return out
}
