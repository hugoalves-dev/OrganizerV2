package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestDispatchInternalPopupBeforeCLI(t *testing.T) {
	args := []string{"--internal-popup", "--file", `E:\Downloads\日本語 file.zip`}
	var got []string

	handled, err := dispatchInternalPopup(args, func(popupArgs []string) error {
		got = popupArgs
		return nil
	})
	if err != nil {
		t.Fatalf("dispatch internal popup: %v", err)
	}
	if !handled {
		t.Fatal("internal popup mode was not handled before CLI execution")
	}
	if want := []string{"--file", `E:\Downloads\日本語 file.zip`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("popup args = %#v, want %#v", got, want)
	}
}

func TestDispatchRegularArgumentsToCLI(t *testing.T) {
	handled, err := dispatchInternalPopup([]string{"start", "--log-level", "debug"}, func([]string) error {
		t.Fatal("popup handler ran for normal CLI arguments")
		return nil
	})
	if err != nil {
		t.Fatalf("dispatch normal CLI arguments: %v", err)
	}
	if handled {
		t.Fatal("normal CLI arguments were consumed as popup mode")
	}
}

func TestDispatchInternalPopupReturnsHandlerError(t *testing.T) {
	wantErr := errors.New("popup initialization failed")
	handled, err := dispatchInternalPopup([]string{"--internal-popup"}, func([]string) error {
		return wantErr
	})
	if !handled || !errors.Is(err, wantErr) {
		t.Fatalf("handled=%t err=%v, want handled and %v", handled, err, wantErr)
	}
}
