// Package single keeps the app to one running instance.
//
// MyGo's RequestSingleInstanceLock should do this, but on this Windows build
// it never got as far as listening for the second launch: the hand-off socket
// is never created, so a second launch waits inside the call forever instead
// of exiting. A named mutex is the one Windows primitive that is always there,
// so Windows takes that and the other platforms keep MyGo's hand-off.
package single

// name is per user and per app: a second launch of the same build finds it.
const name = "mise-gui-single-instance"
