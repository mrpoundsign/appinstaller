//go:build windows

package launcher

import "os/exec"

// setSysProcAttr leaves GUI child window visibility untouched on Windows so
// launching a GUI application does not force SW_HIDE on the child's first window.
func setSysProcAttr(_ *exec.Cmd) {}
