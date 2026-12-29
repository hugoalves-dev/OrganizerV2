//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"path/filepath"
)

type windowsPopupChoice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type windowsPopupRequest struct {
	File         string               `json:"file"`
	Category     string               `json:"category"`
	Event        string               `json:"event"`
	Callback     string               `json:"callback"`
	Token        string               `json:"token"`
	Duration     int                  `json:"duration"`
	Position     string               `json:"position"`
	DragEnabled  bool                 `json:"dragEnabled"`
	Choices      []windowsPopupChoice `json:"choices"`
	OpenFile     bool                 `json:"openFile"`
	OpenLocation bool                 `json:"openLocation"`
	Confirm      bool                 `json:"confirm"`
}

func parseWindowsPopupArgs(args []string) (windowsPopupRequest, error) {
	fs := flag.NewFlagSet("organizer-internal-popup", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	file := fs.String("file", "", "")
	category := fs.String("category", "", "")
	event := fs.String("event", "", "")
	callback := fs.String("callback", "", "")
	token := fs.String("token", "", "")
	duration := fs.Int("duration", 15, "")
	position := fs.String("position", "bottom_right", "")
	dragEnabled := fs.Bool("drag-enabled", true, "")
	choicesRaw := fs.String("choices", "[]", "")
	openFile := fs.Bool("open-file", true, "")
	openLocation := fs.Bool("open-location", true, "")
	confirm := fs.Bool("confirm", true, "")
	if err := fs.Parse(args); err != nil {
		return windowsPopupRequest{}, err
	}
	if fs.NArg() != 0 {
		return windowsPopupRequest{}, fmt.Errorf("unexpected popup arguments: %q", fs.Args())
	}
	if !filepath.IsAbs(*file) || *category == "" || *event == "" || *token == "" {
		return windowsPopupRequest{}, errors.New("popup requires an absolute file path, category, event, and token")
	}
	if *duration < 1 || *duration > 3600 {
		return windowsPopupRequest{}, errors.New("popup duration must be between 1 and 3600 seconds")
	}
	if *position != "bottom_right" {
		return windowsPopupRequest{}, errors.New("unsupported popup position")
	}
	host, port, err := net.SplitHostPort(*callback)
	if err != nil || host != "127.0.0.1" || port == "" {
		return windowsPopupRequest{}, errors.New("popup callback must use an IPv4 loopback endpoint")
	}
	var choices []windowsPopupChoice
	if err := json.Unmarshal([]byte(*choicesRaw), &choices); err != nil {
		return windowsPopupRequest{}, fmt.Errorf("decode popup choices: %w", err)
	}
	if len(choices) == 0 {
		return windowsPopupRequest{}, errors.New("popup requires at least one destination choice")
	}
	for _, choice := range choices {
		if choice.ID == "" || choice.Name == "" {
			return windowsPopupRequest{}, errors.New("popup choices require an id and name")
		}
	}
	return windowsPopupRequest{
		File:         *file,
		Category:     *category,
		Event:        *event,
		Callback:     *callback,
		Token:        *token,
		Duration:     *duration,
		Position:     *position,
		DragEnabled:  *dragEnabled,
		Choices:      choices,
		OpenFile:     *openFile,
		OpenLocation: *openLocation,
		Confirm:      *confirm,
	}, nil
}
