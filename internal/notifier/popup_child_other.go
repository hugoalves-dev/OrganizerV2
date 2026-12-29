//go:build !windows

package notifier

import "os/exec"

func configurePopupChild(*exec.Cmd) {}
