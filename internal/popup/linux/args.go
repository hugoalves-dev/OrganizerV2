//go:build linux && cgo && amd64

package linuxpopup

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"strconv"
)

type popupArgs struct {
	File         string
	Category     string
	Duration     int
	Event        string
	Callback     string
	Token        string
	Choices      []PopupChoice
	Position     string
	DragEnabled  bool
	OpenFile     bool
	OpenLocation bool
	Confirm      bool
}

func parsePopupArgs(args []string) (popupArgs, error) {
	fs := flag.NewFlagSet("organizer-internal-popup", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	file := fs.String("file", "", "organized file path")
	category := fs.String("category", "", "category")
	duration := fs.Int("duration", 15, "timeout in seconds")
	event := fs.String("event", "", "event identifier")
	callback := fs.String("callback", "", "callback address")
	token := fs.String("token", "", "callback key")
	choicesRaw := fs.String("choices", "[]", "destination selections")
	position := fs.String("position", "bottom_right", "popup position")
	dragEnabled := fs.Bool("drag-enabled", true, "drag permission")
	openFile := fs.Bool("open-file", true, "open file action")
	openLocation := fs.Bool("open-location", true, "open folder action")
	confirm := fs.Bool("confirm", true, "confirm action")
	if err := fs.Parse(args); err != nil {
		return popupArgs{}, err
	}
	if fs.NArg() != 0 {
		return popupArgs{}, fmt.Errorf("unexpected positional popup arguments: %q", fs.Args())
	}
	if !filepath.IsAbs(*file) || *event == "" || *token == "" {
		return popupArgs{}, errors.New("popup requires an absolute file path, event, and token")
	}
	host, port, err := net.SplitHostPort(*callback)
	portNumber, portErr := strconv.Atoi(port)
	if err != nil || host != "127.0.0.1" || portErr != nil || portNumber < 1 || portNumber > 65535 {
		return popupArgs{}, errors.New("popup callback must use an IPv4 loopback endpoint")
	}
	if *duration < 1 || *duration > 3600 {
		return popupArgs{}, errors.New("popup duration must be between 1 and 3600 seconds")
	}
	if *position != "bottom_right" {
		return popupArgs{}, errors.New("unsupported popup position")
	}
	var choices []PopupChoice
	if err := json.Unmarshal([]byte(*choicesRaw), &choices); err != nil {
		return popupArgs{}, fmt.Errorf("decode popup choices: %w", err)
	}
	if len(choices) == 0 {
		return popupArgs{}, errors.New("popup requires at least one destination choice")
	}
	for _, choice := range choices {
		if choice.ID == "" || choice.Name == "" {
			return popupArgs{}, errors.New("popup choices require an id and name")
		}
	}
	return popupArgs{
		File:         *file,
		Category:     *category,
		Duration:     *duration,
		Event:        *event,
		Callback:     *callback,
		Token:        *token,
		Choices:      choices,
		Position:     *position,
		DragEnabled:  *dragEnabled,
		OpenFile:     *openFile,
		OpenLocation: *openLocation,
		Confirm:      *confirm,
	}, nil
}
