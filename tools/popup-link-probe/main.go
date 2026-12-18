// The isolated probe exercises static linkage and self-spawn before either
// production popup is integrated.
package main

/*
#cgo linux,amd64 LDFLAGS: -L${SRCDIR}/target/x86_64-unknown-linux-gnu/release -lpopup_link_probe -ldl -lpthread -lm
#cgo windows,amd64 LDFLAGS: -L${SRCDIR}/target/x86_64-pc-windows-gnu/release -lpopup_link_probe -lkernel32 -lntdll -luserenv -lws2_32 -ldbghelp -lsynchronization -lole32
int organizer_popup_probe(int force_panic);
int organizer_popup_has_console(void);
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

const internalMode = "--internal-popup"

func main() {
	if len(os.Args) > 1 && os.Args[1] == internalMode {
		os.Exit(runPopup(os.Args[2:]))
	}
	if err := checkChildren(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("static-link probe passed")
}

func runPopup(args []string) int {
	// CGO executes on the calling OS thread. A future GUI must keep this
	// thread locked for its whole native event loop and OLE lifetime.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if C.organizer_popup_has_console() != 0 {
		return 3
	}

	var forcePanic C.int
	if len(args) != 0 {
		if len(args) != 1 || args[0] != "--probe-panic" {
			return 64
		}
		forcePanic = 1
	}
	return int(C.organizer_popup_probe(forcePanic))
}

func checkChildren() error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	popupCommand := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, executable, append([]string{internalMode}, args...)...)
		configurePopupProcess(cmd)
		return cmd
	}

	successfulChild := popupCommand()
	if err := successfulChild.Start(); err != nil {
		return fmt.Errorf("launch popup: %w", err)
	}
	panicChild := popupCommand("--probe-panic")
	panicErr := panicChild.Run()
	successErr := successfulChild.Wait()
	if successErr != nil {
		return fmt.Errorf("popup exit: %w", successErr)
	}
	var exitErr *exec.ExitError
	if !errors.As(panicErr, &exitErr) || exitErr.ExitCode() != 1 {
		return fmt.Errorf("expected panic status 1, got %v", panicErr)
	}

	// Verify the parent can still start another popup after a child error.
	if err := popupCommand().Run(); err != nil {
		return fmt.Errorf("popup after child error: %w", err)
	}
	return nil
}
