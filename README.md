<p align="center">
  <img src="assets/branding/organizer.svg" alt="OrganizerV2 checklist logo" width="128" height="128">
</p>

# OrganizerV2

A clean, cross-platform file organizer written in Go. Drop files into a watched folder and they are automatically sorted into category subfolders by extension.

Supports **Windows** and **Linux** from a single codebase.

---

## Features

- **Real-time watching** using fsnotify (no polling delay)
- **Extension-based classification** into configurable category folders
- **Duplicate handling** — `file (2).ext`, `file (3).ext`, …
- **Ignore incomplete downloads** — `.tmp`, `.crdownload`, `.!qB`, and more
- **Desktop notifications** — toast on Linux/Windows with interactive Windows actions
- **One-shot scan** mode with `--dry-run` preview
- **YAML configuration** — no hardcoded paths
- **CI/CD** — GitHub Actions builds and publishes release binaries

---

## Installation

### Download a binary

Grab the latest release binary for your platform from [Releases](../../releases).

### Build from source

```bash
git clone https://github.com/vitorhugo-java/organizerv2.git
cd organizerv2
go build -o organizer ./cmd/organizer
```

#### Build the Windows popup executable

The Windows x64 release is one Go executable with the Rust/egui popup statically linked. It requires Go 1.27.2+, Rust stable, the `x86_64-pc-windows-gnu` Rust target, and MSYS2 MINGW64 with `mingw-w64-x86_64-gcc`. The Windows icon resource is generated at build time from the committed multi-resolution ICO; generated `.syso` files are ignored.

The release workflow is the canonical build. For a local build, follow the complete commands in [`docs/issue-17-custom-popup.md`](docs/issue-17-custom-popup.md), including building the Rust static library before the CGO Go executable.

Branding assets are stored under [`assets/branding`](assets/branding). The editable source is `organizer.svg`; `organizer.png` is intended for documentation and future tooling; `organizer.ico` is embedded in Windows builds.

Requires **Go 1.27.2+** for the integrated Linux Wails package. Windows builds also require Rust and MinGW.

---

## Quick start

```bash
# Generate a default config file
organizer config init

# Edit ~/.config/organizerv2/config.yaml to set your watch paths, then:

# Start the watcher daemon
organizer start

# Or do a one-shot scan (safe preview first)
organizer scan --dry-run ~/Downloads
organizer scan ~/Downloads
```

---

## Configuration

Config file location: `~/.config/organizerv2/config.yaml`

Use `--config /path/to/config.yaml` to override.

See [`configs/config.yaml`](configs/config.yaml) for a fully annotated example.

### Key fields

| Field | Description |
|---|---|
| `watch_paths` | Directories to watch. Each entry has `path` and `target_base`. |
| `rules` | Extension → category mappings. |
| `ignore_extensions` | Extensions that are never moved (partial downloads, temp files). |
| `fallback_category` | Destination for files with unrecognised extensions (default: `Others`). |
| `notifications.enabled` | Enable or disable desktop notifications. |
| `notifications.custom.respect_fullscreen` | Windows custom popup only; defaults to `true` even when omitted from older YAML files. |
| `notifications.custom.fullscreen_behavior` | Defaults to `defer`. Set `silent` to drop during fullscreen or `show` to use the previous immediate behavior. |
| `notifications.actions.open_file` | Show **Open File** in the Windows toast. |
| `notifications.actions.open_location` | Show **Open Location**, which selects the organized file in Explorer. |
| `notifications.actions.copy_path` | Retained for platform compatibility; it is not shown in the Python-compatible Windows toast. |
| `notifications.actions.move_to` | Add configured shortcuts to **Move file to**. Open actions move the file first when another destination is selected. |
| `notifications.actions.copy_to` | Retained for callback compatibility; no separate **Copy To** button is displayed. |
| `notifications.actions.confirm` | Show **Confirm**, which moves the file to the selected destination when it changed, then consumes the notification. |
| `notifications.shortcuts` | Windows-only named destinations listed after the file's actual current folder in **Move file to**. Paths are normalized and arbitrary callback paths are rejected. |

---

## CLI reference

```
organizer start                    Start the file watcher daemon
organizer scan [path]              One-shot scan (--dry-run to preview)
organizer config init              Write default config file
organizer config rules list        List all classification rules
organizer config rules add         Add an extension  (--category, --ext)
organizer config rules remove      Remove an extension  (--ext)
organizer version                  Print version
```

Global flags: `--config <path>`, `--log-level <level>`

---

## Notifications

By default `notifications.provider` is `custom` (including old YAML); `provider: native` selects the existing native notifier. The custom popup runs as a private mode of the same Organizer executable. Windows uses a native Rust/egui popup with drag-rs; Linux x64 uses the existing Wails/GTK3 popup. Windows drag-out is copy-only, and the original file is preserved. Linux drag-out remains experimental and must be validated separately on X11 and native Wayland. Linux arm64 remains headless and uses `notify-send`. Releases use one executable per target with names such as `Organizer-v0.0.175-windows-x64.exe`, `Organizer-v0.0.175-linux-x64`, and `Organizer-v0.0.175-linux-arm64-headless`. See [integration and build](docs/issue-17-custom-popup.md), [acceptance matrix](docs/issue-17-acceptance.md), [issue #28 acceptance](docs/issue-28-acceptance.md), [license audit](docs/issue-17-license-audit.md), and [third-party notices](THIRD_PARTY_NOTICES.md).

### Linux

On Linux x64, the same executable starts the Wails popup in an active graphical session and falls back to `notify-send` if startup fails. Install `libgtk-3-0` and `libwebkit2gtk-4.1-0` (package names vary by distribution). Linux arm64 builds remain headless and use native notifications. X11 and native Wayland drag-out are **experimental** and must be validated independently; a successful build or XWayland run is not proof of native Wayland support. Build details and manual checks are in `docs/issue-17-custom-popup.md`, `docs/issue-17-acceptance.md`, and `docs/issue-28-acceptance.md`.

Native fallback notifications are delivered via `notify-send`. Install it with your package manager:

```bash
# Debian/Ubuntu
sudo apt install libnotify-bin

# Arch
sudo pacman -S libnotify
```

The **Copy Path** action requires one of `wl-copy` (Wayland), `xclip`, or `xsel`.

```bash
sudo apt install wl-clipboard   # Wayland
sudo apt install xclip           # X11
```

The **Open Location** action opens the folder via `xdg-open`. Linux notification behavior is otherwise unchanged.

### Windows

The custom popup **defers by default during fullscreen games, borderless windows and fullscreen video**, even if the YAML lacks the new settings. Windows shell notification state is checked first, with foreground-window bounds as an additional heuristic. Up to eight file notifications are queued in memory, kept for at most ten minutes, then shown sequentially when fullscreen ends. Expired entries and files that no longer exist are skipped. Closing the watcher discards the queue. To override: `notifications.custom.fullscreen_behavior: silent` discards fullscreen notifications, `show` restores immediate popups, and `notifications.custom.respect_fullscreen: false` bypasses the check entirely. Native Windows toasts and Linux notifications are unchanged. Detection is best-effort; exclusive games, DPI and multi-monitor layouts need manual validation.

Each organized file produces the custom popup from the same executable. If the popup fails before READY, Windows falls back to its native toast and Linux falls back to `notify-send`. Both paths use the existing action handler and event registry.

| Interaction | Description |
|---|---|
| **Move file to** | The actual folder containing the organized file is selected by default. Configured shortcuts are listed after it. |
| **Open Location** | If another destination is selected, moves the file there first, then opens Explorer with the resulting file selected. |
| **Open File** | If another destination is selected, moves the file there first, then opens the resulting file with its default application. |
| **Confirm** | If another destination is selected, moves the file there and acknowledges the notification without opening it. |
| Click the notification body | No action. Explicit buttons are required. |

The notification exposes **Open Location**, **Open File**, and **Confirm**. Shortcut names are visible in **Move file to**, but callbacks carry only opaque IDs. File paths and destination directories are resolved from the running process's in-memory event registry and normalized configuration, never from callback text.

Transfer collisions are resolved as `file (2).ext`, `file (3).ext`, and so on. Existing files are never overwritten.

The watcher must remain running for actions associated with the current session. Toasts created before an application restart no longer have a matching in-memory event and are ignored safely. If the library falls back to PowerShell, the notification may still be displayed, but interactive callbacks are unavailable.

---

## Category folders

| Category | Example extensions |
|---|---|
| Image | .jpg .png .gif .webp .heic .svg … |
| Executables | .exe .msi .deb .appimage … |
| Documents | .pdf .docx .xlsx .txt .md … |
| Compacted | .zip .rar .7z .tar.gz … |
| ISO | .iso .img .vhd … |
| Torrent | .torrent |
| Video | .mp4 .mkv .avi .mov … |
| Audio | .mp3 .flac .wav .opus … |
| Script | .py .js .go .rs .sh … |
| Others | everything else |

---

## Running as a background service

### Linux (systemd)

```ini
# ~/.config/systemd/user/organizerv2.service
[Unit]
Description=OrganizerV2 file watcher

[Service]
ExecStart=/usr/local/bin/organizer start
Restart=on-failure

[Install]
WantedBy=default.target
```

```bash
systemctl --user enable --now organizerv2
```

### Windows (startup folder)

Place a shortcut to `organizer.exe start` in:
`%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup`

---

## Contributing

1. Fork the repository
2. Create a feature branch
3. Run tests: `go test ./...`
4. Submit a pull request

---

## License

Original OrganizerV2 source is MIT — see [LICENSE](LICENSE). Windows includes the Rust/egui popup in the same executable and does not link the AGPL drag-out dependency. Linux x64 includes Wails and AGPL-3.0-licensed `eaxum/wails-dragout` in its single executable. The release workflow requires `ORGANIZER_LEGAL_APPROVED=true` after qualified legal approval and includes version-matched source and license archives. See [LICENSES](LICENSES), [third-party notices](THIRD_PARTY_NOTICES.md), [technical license audit](docs/issue-17-license-audit.md), and [integration guidance](docs/issue-17-custom-popup.md).
