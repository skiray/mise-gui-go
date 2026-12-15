//go:build unix

package mise

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestCancelKillsProcessTree starts a shell that spawns a child, then cancels
// the run: both the shell and the child must be gone. This is the behaviour
// the app relies on when the user presses "Stop" during a mise download.
func TestCancelKillsProcessTree(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &Client{Path: "/bin/sh", Dir: t.TempDir()}

	pidCh := make(chan int, 1)
	done := make(chan error, 1)
	go func() {
		_, err := c.Run(ctx, RunOptions{
			Timeout: 20 * time.Second,
			OnStdout: func(line string) {
				if pid, err := strconv.Atoi(strings.TrimSpace(line)); err == nil {
					select {
					case pidCh <- pid:
					default:
					}
				}
			},
		}, "-c", "sleep 30 & echo $!; wait")
		done <- err
	}()

	var child int
	select {
	case child = <-pidCh:
	case err := <-done:
		t.Fatalf("the shell ended before printing its child pid: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("the shell did not print its child pid")
	}

	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run error = %v, want context.Canceled", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return after cancel")
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		err := syscall.Kill(child, 0)
		if errors.Is(err, syscall.ESRCH) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("child %d survived the cancellation (kill 0 = %v)", child, err)
		}
		time.Sleep(25 * time.Millisecond)
	}
}
