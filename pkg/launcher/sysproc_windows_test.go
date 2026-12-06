//go:build windows

package launcher

import (
	"os/exec"
	"testing"
)

func TestSetSysProcAttrDoesNotHideGUIWindow(t *testing.T) {
	cmd := exec.Command("towncrier-core.exe")
	setSysProcAttr(cmd)
	if cmd.SysProcAttr != nil && cmd.SysProcAttr.HideWindow {
		t.Fatal("setSysProcAttr must not set HideWindow=true for GUI child processes")
	}
}
