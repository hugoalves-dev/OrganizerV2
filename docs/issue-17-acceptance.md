# OrganizerV2 popup acceptance matrix and evidence

> **Status:** automated source/build checks do not certify physical drag-and-drop. Windows 11, Linux X11, and native Wayland results remain unverified until recorded from desktop runs.

## Prerequisites

- Use one Organizer executable per supported target. Windows x64 uses the Rust popup inside the Go executable; Linux x64 uses the Wails/GTK3 popup inside the Go executable; Linux arm64 remains headless.
- Windows does not require WebView2 or a side-by-side popup executable. Linux x64 requires GTK3/WebKitGTK 4.1 runtime libraries.
- Linux must be tested separately in X11 and native Wayland sessions. XWayland success does not count as native Wayland evidence.
- Set `notifications.provider: custom`, `enabled: true`, and `custom.drag_and_drop.enabled: true`. Use test-only files and destinations.
- Keep `provider: native` available as fallback. A headless/unsupported Linux build uses `notify-send`.
- Record executable SHA-256, OS build, compositor/file manager, monitor/DPI, Go/Rust/Wails versions, GTK/WebKitGTK backend, drag outcome, and logs.

## Automated coverage (GitHub CI)

| Area | Code/evidence |
|---|---|
| Go core/headless tests and vet | `go test ./...`, `go vet ./...` with CGO disabled |
| Windows Rust/CGO popup | `cargo fmt`, Clippy, Rust tests, staticlib link, Go tests, PE subsystem/import checks |
| Linux x64 Wails/GTK3 popup | Binding generation, `go test -tags gtk3`, one-executable build |
| Linux arm64 | CGO-disabled headless build |
| Same-executable child dispatch | Early `--internal-popup` tests and Windows Unicode-path smoke check |
| Missing/capacity/closed child behavior | `popup_lifecycle_test.go` and Windows detached-child tests |
| Linux actions, Unicode, collision-safe moves | `file_action_service_linux_test.go` |
| Source preservation after drag cancel/drop | Rust popup uses copy-only drag and does not delete or update the source |
| Release layout and notices | Versioned file list, no popup sidecar, matching source/license archives |

CI does not synthesize a trusted file-manager drag source, Escape release, real focus behavior, native Wayland serials, monitor scaling, or byte-for-byte cross-volume copy results.

## Manual desktop acceptance (record PASS/FAIL per environment)

Run in **Windows 11 Explorer/Desktop**, **Linux X11 file manager**, and **native Linux Wayland file manager**. Keep a saved pre-test checksum for the source.

| ID | Action | Expected |
|---|---|---|
| A01 | Organize one file | Frameless popup at bottom right, above usable taskbar/panel, with file name/category shown |
| A02 | Hover longer than timeout, then leave | Popup stays while hovered, then dismisses; watcher remains responsive |
| A03 | Drag to desktop and file-manager folder | Real OS copy, correct bytes, original preserved; `Dropped` alone is not proof of completion |
| A04 | Drag and press Escape/reject target | No source mutation or accidental Open/Confirm action |
| A05 | Drag filename with accents, Japanese characters, and spaces | Correct name/bytes, no broken path encoding |
| A06 | Drag a large file, compare SHA-256 and size | Identical destination content; original remains |
| A07 | Drop where filename already exists | No unreported overwrite; record file-manager collision behavior |
| A08 | Choose a configured Move file to shortcut, click Open Location | File moves once with collision-safe name; correct destination opens |
| A09 | Repeat shortcut with Open File | File moves once and the moved file opens |
| A10 | Select shortcut and Confirm | File moves once; no extra Open action |
| A11 | Disable actions and `move_to` in YAML | Disabled actions/shortcuts are not available |
| A12 | Generate five quick downloads | No swapped IDs or paths; the fifth concurrent popup uses native fallback |
| A13 | Rename/delete file before dragging | Graceful error without accidental mutation |
| A14 | Select `provider: native` and set `enabled: false` | Native-only fallback and no notification, respectively |
| A15 | DPI 100/150/200%, second monitor, taskbar/panel on other edges | Placement and visibility recorded; unsupported setups documented |
| A16 | Hold Ctrl, Alt, Shift during drag | Current Windows backend is copy-only; record actual file-manager behavior without claiming Move/Link |
| A17 | Denied/unsupported drop target | Error/cancel without deleting source or consuming an action |
| A18 | Compare Linux X11 and native Wayland | Record whether compositor input/serial requirements allow drag; do not infer from build success |

### Performance comparison

Compare the v0.0.174 Wails helper and Rust/egui popup on the same Windows machine, using release builds and repeated cold/warm runs. Record median/p95 launch-to-READY, process-tree memory/CPU, and drag initiation latency. Do not publish a performance claim without measured results.

### Manual pass criteria

- Windows: A01–A14 and A17 should pass before release. A15–A16 and the performance comparison need recorded results/limitations.
- Linux X11 and native Wayland: test A01–A14 and A17–A18 independently. Until confirmed, mark Linux drag-out experimental and keep native fallback.
- For A03/A06, compare checksums; do not delete the source after drag-out.
- The release reviewer must verify the dependency/license inventory, version-matched corresponding-source archives, and qualified legal approval before publishing the AGPL-linked Linux executable.

## Manual report template

```text
Date and tester:
Target/release tag and executable SHA-256:
Environment: Windows 11 / Linux X11 / Linux native Wayland
OS build / desktop / file manager / GTK backend / monitor DPI:
Checks: A01..A18 = PASS | FAIL | NOT APPLICABLE
Performance: cold/warm READY median/p95, process-tree memory/CPU, drag latency
Source SHA-256 before and after; destination SHA-256:
Problem + reproducible steps + log:
Evidence links:
```
