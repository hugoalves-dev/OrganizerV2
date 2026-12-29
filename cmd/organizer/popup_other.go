//go:build !windows && !linux

package main

import "fmt"

func runInternalPopup([]string) error {
	return fmt.Errorf("custom popup is unsupported on this platform")
}
