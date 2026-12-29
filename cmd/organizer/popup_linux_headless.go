//go:build linux && (!cgo || !amd64)

package main

import "fmt"

func runInternalPopup([]string) error {
	return fmt.Errorf("Linux custom popup is unavailable in this headless build")
}
