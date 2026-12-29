//go:build windows && (!cgo || !amd64)

package main

import "fmt"

func runInternalPopup([]string) error {
	return fmt.Errorf("Rust popup is unavailable in this Windows build")
}
