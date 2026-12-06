//go:build !windows

package winproc

// AllowSetForegroundWindow is a no-op on non-Windows platforms.
func AllowSetForegroundWindow(_ int) {}
