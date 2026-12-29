//go:build linux && cgo && amd64

package linuxpopup

import (
	"embed"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed assets
var assets embed.FS

func Run(args []string) error {
	options, err := parsePopupArgs(args)
	if err != nil {
		return err
	}
	details := PopupDetails{
		Filename:     filepath.Base(options.File),
		Folder:       filepath.Base(filepath.Dir(options.File)),
		Destination:  filepath.Dir(options.File),
		Category:     options.Category,
		Duration:     options.Duration,
		Choices:      options.Choices,
		OpenFile:     options.OpenFile,
		OpenLocation: options.OpenLocation,
		Confirm:      options.Confirm,
		DragEnabled:  options.DragEnabled,
	}
	service := NewPopupService(options.File, options.Category, options.Duration)
	service.configure(options.Callback, options.Token, details)
	// Keep startup errors on stderr so the watcher captures them from its child.
	log.Printf("[popup] initializing Wails (pid=%d)", os.Getpid())
	app := application.New(application.Options{
		Name:   "OrganizerV2 Popup",
		Logger: slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})),
		ErrorHandler: func(err error) {
			log.Printf("[popup] Wails error: %v", err)
		},
		WarningHandler: func(message string) {
			log.Printf("[popup] Wails warning: %s", message)
		},
		Services: []application.Service{application.NewService(service)},
		Assets: application.AssetOptions{
			Handler:    popupDiagnosticHandler(application.BundledAssetFileServer(assets)),
			Middleware: popupAssetRequestLogger,
		},
	})
	service.setApplication(app)
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:                      "OrganizerV2",
		Width:                      popupWidth,
		Height:                     popupHeight,
		URL:                        "/",
		Hidden:                     true,
		Frameless:                  true,
		BackgroundType:             application.BackgroundTypeTransparent,
		AlwaysOnTop:                true,
		DisableResize:              true,
		HideOnEscape:               true,
		DefaultContextMenuDisabled: true,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableMenu:                       true,
			DisableFramelessWindowDecorations: true,
		},
	})
	service.setWindow(window)
	window.OnWindowEvent(events.Windows.WebViewNavigationCompleted, func(_ *application.WindowEvent) {
		log.Print("[popup] Wails: WebView navigation completed")
	})
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(_ *application.WindowEvent) {
		log.Print("[popup] Wails: frontend runtime ready")
	})
	log.Print("[popup] starting Wails event loop")
	if err := app.Run(); err != nil {
		return fmt.Errorf("[popup] Wails Run failed: %w", err)
	}
	return nil
}
