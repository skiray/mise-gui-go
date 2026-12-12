//go:build !windows

package single

import "github.com/egoist/mygo"

// Acquire reports whether this process is the only instance. Away from
// Windows MyGo's lock does the job, including handing the command line over.
func Acquire() bool { return mygo.App.RequestSingleInstanceLock() }

// Watch is a no-op away from Windows: MyGo's OnSecondInstance callback already
// brings the window forward there.
func Watch(func()) {}
