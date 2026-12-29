//go:build linux && cgo && amd64

package main

import linuxpopup "github.com/vitorhugo-java/organizerv2/internal/popup/linux"

func runInternalPopup(args []string) error {
	return linuxpopup.Run(args)
}
