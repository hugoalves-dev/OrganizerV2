package main

func dispatchInternalPopup(args []string, runPopup func([]string) error) (bool, error) {
	if len(args) == 0 || args[0] != "--internal-popup" {
		return false, nil
	}
	return true, runPopup(args[1:])
}
