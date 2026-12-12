//go:build windows

package single

import (
	"testing"
	"time"
)

// TestAcquireTwice checks the mutex really refuses the second holder and that
// the refused launch signals the first one, so it can bring its window back.
func TestAcquireTwice(t *testing.T) {
	if !Acquire() {
		t.Skip("the app is running: the mutex already belongs to it")
	}
	activated := make(chan struct{}, 1)
	Watch(func() {
		select {
		case activated <- struct{}{}:
		default:
		}
	})
	if Acquire() {
		t.Fatal("a second Acquire succeeded: two instances could run")
	}
	select {
	case <-activated:
	case <-time.After(2 * time.Second):
		t.Fatal("the second launch did not signal the first instance")
	}
}
