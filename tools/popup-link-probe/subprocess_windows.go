package main

import (
	"os/exec"
	"syscall"
)

const detachedProcess = 0x00000008 // Win32 DETACHED_PROCESS

func configurePopupProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedProcess}
}
