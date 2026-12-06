package winproc

import "testing"

func TestAllowSetForegroundWindowIgnoresNonPositivePID(t *testing.T) {
	AllowSetForegroundWindow(0)
	AllowSetForegroundWindow(-1)
}
