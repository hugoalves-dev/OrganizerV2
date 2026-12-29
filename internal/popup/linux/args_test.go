//go:build linux && cgo && amd64

package linuxpopup

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestParsePopupArgsPreservesUnicodeAndActions(t *testing.T) {
	file := filepath.Join(t.TempDir(), "Downloads", "日本語 file.zip")
	args := []string{
		"--file", file,
		"--category", "Compacted",
		"--duration", "45",
		"--event", "event-1",
		"--callback", "127.0.0.1:45219",
		"--token", "0123456789abcdef",
		"--choices", `[{"id":"current","name":"Downloads"},{"id":"desk","name":"Desktop"}]`,
		"--position", "bottom_right",
		"--drag-enabled=false",
		"--open-file=true",
		"--open-location=false",
		"--confirm=true",
	}

	got, err := parsePopupArgs(args)
	if err != nil {
		t.Fatalf("parse popup args: %v", err)
	}
	if got.File != file || got.Category != "Compacted" ||
		got.Event != "event-1" || got.Callback != "127.0.0.1:45219" || got.Token != "0123456789abcdef" ||
		got.Duration != 45 || got.Position != "bottom_right" {
		t.Fatalf("popup request lost fields: %+v", got)
	}
	wantChoices := []PopupChoice{{ID: "current", Name: "Downloads"}, {ID: "desk", Name: "Desktop"}}
	if !reflect.DeepEqual(got.Choices, wantChoices) {
		t.Fatalf("choices = %#v, want %#v", got.Choices, wantChoices)
	}
	if got.DragEnabled || !got.OpenFile || got.OpenLocation || !got.Confirm {
		t.Fatalf("action flags were not preserved: %+v", got)
	}
}

func TestParsePopupArgsRejectsNonLoopbackCallback(t *testing.T) {
	file := filepath.Join(t.TempDir(), "Downloads", "file.zip")
	args := []string{
		"--file", file,
		"--category", "Compacted",
		"--duration", "15",
		"--event", "event-1",
		"--callback", "192.168.1.8:45219",
		"--token", "0123456789abcdef",
		"--choices", `[{"id":"current","name":"Downloads"}]`,
		"--position", "bottom_right",
		"--drag-enabled=true",
		"--open-file=true",
		"--open-location=true",
		"--confirm=true",
	}
	if _, err := parsePopupArgs(args); err == nil {
		t.Fatal("non-loopback callback was accepted")
	}
}
