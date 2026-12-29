# OrganizerV2 custom notification popup

## Current architecture

- `notifications.provider: custom` (default) launches the popup by relaunching the **same Organizer executable** with private `--internal-popup` mode.
- Windows uses the Go core with a statically linked Rust/egui/eframe popup and drag-rs. Windows does not use Wails or WebView2.
- Linux amd64 uses the Go core and the existing Wails v3/GTK3 popup in the same executable. Linux arm64 stays headless and uses native `notify-send` notifications.
- `notifications.provider: native` preserves native Windows toasts and Linux `notify-send` behavior.
- The watcher keeps file mutation, event registration, destination validation, collision handling, action policy, and fallback in Go. The popup only returns authenticated actions over the existing ephemeral `127.0.0.1` callback.
- The executable enters `--internal-popup` before Cobra, singleton locks, watcher startup, or GUI initialization. Each popup remains a child process, with a four-popup limit.
- Pre-READY startup failures use the native fallback. After READY, a popup exit never creates a duplicate toast.

## Windows build (x64)

Use Go 1.27.2+, stable Rust, the `x86_64-pc-windows-gnu` target, and MSYS2 MINGW64 with `mingw-w64-x86_64-gcc`.

```powershell
cd internal/popup/windows
cargo fmt --check
cargo clippy --locked --all-targets --target x86_64-pc-windows-gnu -- -D warnings
cargo test --locked --target x86_64-pc-windows-gnu
cargo build --release --locked --target x86_64-pc-windows-gnu
cd ../../..
$env:CGO_ENABLED = '1'
$env:CC = 'gcc'
go test ./cmd/organizer ./internal/notifier
go build -trimpath -ldflags='-s -w -linkmode=external -extldflags=-static' -o Organizer-windows-x64.exe ./cmd/organizer
```

There is one Organizer `.exe`; no popup sidecar or runtime extraction is used. The private popup child is detached from the console while keeping diagnostics captured by the parent.

## Linux build

The popup-capable Linux build currently targets amd64. Install `pkg-config`, `libgtk-3-dev`, and `libwebkit2gtk-4.1-dev`; matching runtime libraries are also required.

```bash
cd internal/popup/linux
go run -tags gtk3 github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.32 generate bindings -b -d ./assets/bindings
cd ../../..
CGO_ENABLED=1 go test -tags gtk3 ./internal/popup/linux ./cmd/organizer ./internal/notifier
CGO_ENABLED=1 go build -trimpath -tags gtk3 -o Organizer-linux-x64 ./cmd/organizer
```

Wails starts only in the private popup mode; ordinary headless startup does not initialize GTK or WebKitGTK. Linux arm64 builds use `CGO_ENABLED=0`, remain headless, and preserve native notifications.

## Drag behavior and desktop acceptance

- Windows native drag-out is **copy-only**. The original file is never removed after a drag. A `Dropped` result means the target accepted the drag; it does not prove the destination finished copying.
- Linux GTK3 drag-out remains **experimental**. Test X11 and native Wayland separately. XWayland success does not establish native Wayland support because input-event/serial behavior differs.
- Preserve Open File, Open Location, Confirm, destination choices, configured timeout, hover/drag pause, startup diagnostics, cancellation, and native fallback.
- Record physical Windows drag, cancel, DPI/taskbar/multi-monitor results and Linux desktop results in `docs/issue-17-acceptance.md` and `docs/issue-28-acceptance.md`. CI builds do not certify these interactions.

## Release and licenses

Releases publish one executable per target with tag/platform names such as `Organizer-v0.0.175-windows-x64.exe`, `Organizer-v0.0.175-linux-x64`, and `Organizer-v0.0.175-linux-arm64-headless`. Source and license archives use the same tag. No standalone `organizer-popup` executable is published.

To migrate an older side-by-side installation, replace the old watcher with the versioned release executable and remove its obsolete `organizer-popup(.exe)` file. Existing YAML settings remain valid.

The Linux executable includes `eaxum/wails-dragout` (AGPL-3.0). The release workflow requires the repository variable `ORGANIZER_LEGAL_APPROVED=true` and a version-matched source archive before publishing. See [the license audit](issue-17-license-audit.md) and [third-party notices](../THIRD_PARTY_NOTICES.md).
