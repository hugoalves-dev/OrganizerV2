//go:build windows && amd64 && cgo

package main

/*
#cgo windows,amd64 LDFLAGS: -L${SRCDIR}/../../internal/popup/windows/target/x86_64-pc-windows-gnu/release -lorganizer_popup -lkernel32 -lntdll -luserenv -lws2_32 -ldbghelp -lsynchronization -lole32 -luser32 -lgdi32 -lopengl32 -lshell32 -lshlwapi -ldwmapi -lwinmm -limm32 -luxtheme -ladvapi32 -lbcrypt -lcrypt32 -lcomctl32 -lwindowscodecs -lversion -luuid
#include <stdlib.h>
int organizer_run_popup(const char *payload);
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"runtime"
	"unsafe"
)

func runInternalPopup(args []string) error {
	request, err := parseWindowsPopupArgs(args)
	if err != nil {
		return fmt.Errorf("parse Rust popup request: %w", err)
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("encode Rust popup request: %w", err)
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cPayload := C.CString(string(payload))
	defer C.free(unsafe.Pointer(cPayload))
	if status := C.organizer_run_popup(cPayload); status != 0 {
		return fmt.Errorf("Rust popup exited with status %d", int(status))
	}
	return nil
}
