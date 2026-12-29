//go:build windows

package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestWindowsPopupArgsBecomeStableJSONPayload(t *testing.T) {
	args := []string{
		"--file", `C:\Downloads\日本語 file.zip`,
		"--category", "Compacted",
		"--event", "event-1",
		"--callback", "127.0.0.1:45219",
		"--token", "0123456789abcdef",
		"--duration", "15",
		"--position", "bottom_right",
		"--drag-enabled=true",
		"--choices", `[{"id":"current","name":"Downloads"}]`,
		"--open-file=true",
		"--open-location=false",
		"--confirm=true",
	}
	request, err := parseWindowsPopupArgs(args)
	if err != nil {
		t.Fatalf("parse popup args: %v", err)
	}
	got, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal popup request: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatalf("decode popup request JSON: %v", err)
	}
	want := map[string]any{
		"file":         `C:\Downloads\日本語 file.zip`,
		"category":     "Compacted",
		"event":        "event-1",
		"callback":     "127.0.0.1:45219",
		"token":        "0123456789abcdef",
		"duration":     float64(15),
		"position":     "bottom_right",
		"dragEnabled":  true,
		"choices":      []any{map[string]any{"id": "current", "name": "Downloads"}},
		"openFile":     true,
		"openLocation": false,
		"confirm":      true,
	}
	if !reflect.DeepEqual(decoded, want) {
		t.Fatalf("popup JSON = %#v, want %#v", decoded, want)
	}
}

func TestWindowsPopupArgsRejectNonLoopbackCallback(t *testing.T) {
	args := []string{
		"--file", `C:\Downloads\file.zip`,
		"--category", "Compacted",
		"--event", "event-1",
		"--callback", "192.168.1.8:45219",
		"--token", "0123456789abcdef",
		"--duration", "15",
		"--position", "bottom_right",
		"--drag-enabled=true",
		"--choices", `[{"id":"current","name":"Downloads"}]`,
		"--open-file=true",
		"--open-location=false",
		"--confirm=true",
	}
	if _, err := parseWindowsPopupArgs(args); err == nil {
		t.Fatal("non-loopback callback was accepted")
	}
}
