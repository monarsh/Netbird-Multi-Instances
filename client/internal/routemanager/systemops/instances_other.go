//go:build !linux || android

package systemops

// OtherInstancesActive reports whether another instance shares the forwarding
// settings of this host. Only Linux tracks this.
func OtherInstancesActive() bool { return false }
