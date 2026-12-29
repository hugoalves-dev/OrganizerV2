//go:build windows

package notifier

import "testing"

func TestPopupChildIsDetachedFromParentConsole(t *testing.T) {
	cmd := popupChildCommand("organizer.exe", nil)
	if cmd.SysProcAttr == nil {
		t.Fatal("popup child has no Windows process attributes")
	}
	if cmd.SysProcAttr.CreationFlags != 0x00000008 {
		t.Fatalf("popup child creation flags = %#x, want DETACHED_PROCESS", cmd.SysProcAttr.CreationFlags)
	}
}
