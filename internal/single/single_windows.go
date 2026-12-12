//go:build windows

package single

import (
	"sync"
	"time"

	"golang.org/x/sys/windows"
)

const (
	eventName = "mise-gui-single-instance-activate"
	// The second launch may reach us a moment before the first one created
	// its event; retry briefly instead of losing the focus request.
	signalRetries = 20
	signalDelay   = 25 * time.Millisecond
)

var (
	// mutex and event stay open for the life of the process. The OS closes
	// both on exit, which releases the names for the next launch.
	mutex     windows.Handle
	event     windows.Handle
	watchOnce sync.Once
)

// Acquire reports whether this process is the only instance. A second launch
// signals the first one and returns false, so main can exit without a window.
func Acquire() bool {
	namePtr, err := windows.UTF16PtrFromString(`Local\` + name)
	if err != nil {
		return true
	}
	h, err := windows.CreateMutex(nil, false, namePtr)
	if err != nil {
		if err == windows.ERROR_ALREADY_EXISTS {
			if h != 0 {
				_ = windows.CloseHandle(h)
			}
			signalFirst()
			return false
		}
		// No mutex is no reason to refuse to start: run and log nothing, as
		// the spec asks of a failed lock.
		return true
	}
	mutex = h

	// The event is how the second launch asks this instance to come forward.
	// It is separate from the mutex because the mutex only refuses a second
	// instance; it carries no message.
	eventNamePtr, err := windows.UTF16PtrFromString(`Local\` + eventName)
	if err == nil {
		if ev, err := windows.CreateEvent(nil, 0, 0, eventNamePtr); err == nil || err == windows.ERROR_ALREADY_EXISTS {
			event = ev
		}
	}
	return true
}

// Watch calls fn whenever another launch asks this instance to show itself.
// It is safe to call from any goroutine; the window methods it eventually
// calls queue themselves onto the UI thread.
func Watch(fn func()) {
	watchOnce.Do(func() {
		if event == 0 {
			return
		}
		go func() {
			for {
				status, err := windows.WaitForSingleObject(event, windows.INFINITE)
				if err != nil || status != windows.WAIT_OBJECT_0 {
					return
				}
				fn()
			}
		}()
	})
}

// signalFirst sets the first instance's event. It retries because the first
// instance creates the event just after taking the mutex; a second launch can
// win that tiny race.
func signalFirst() {
	namePtr, err := windows.UTF16PtrFromString(`Local\` + eventName)
	if err != nil {
		return
	}
	for i := 0; i < signalRetries; i++ {
		h, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, namePtr)
		if err == nil {
			_ = windows.SetEvent(h)
			_ = windows.CloseHandle(h)
			return
		}
		time.Sleep(signalDelay)
	}
}
