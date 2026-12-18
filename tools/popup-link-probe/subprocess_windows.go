package main

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000 // Win32 CREATE_NO_WINDOW

func configurePopupProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
}
