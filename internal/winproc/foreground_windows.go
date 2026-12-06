//go:build windows

package winproc

import "golang.org/x/sys/windows"

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	procAllowSetForegroundWindow = user32.NewProc("AllowSetForegroundWindow")
)

// AllowSetForegroundWindow grants the spawned process permission to call
// SetForegroundWindow on its own windows before the spawning process exits.
func AllowSetForegroundWindow(pid int) {
	if pid <= 0 {
		return
	}
	if err := procAllowSetForegroundWindow.Find(); err != nil {
		return
	}
	_, _, _ = procAllowSetForegroundWindow.Call(uintptr(uint32(pid)))
}
