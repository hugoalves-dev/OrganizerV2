package main

import (
	"log"
	"os"
)

func main() {
	handled, err := dispatchInternalPopup(os.Args[1:], runInternalPopup)
	if handled {
		if err != nil {
			log.Printf("[popup] internal mode failed: %v", err)
			os.Exit(2)
		}
		return
	}
	Execute()
}
