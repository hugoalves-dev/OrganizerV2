//go:build windows

package notifier

import (
	"os/exec"
	"syscall"
)

const detachedPopupProcess = 0x00000008 // Win32 DETACHED_PROCESS

func configurePopupChild(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedPopupProcess}
}
