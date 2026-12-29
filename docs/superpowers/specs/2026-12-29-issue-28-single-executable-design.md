# OrganizerV2 single-executable popup design

## Intent

Replace the separate Windows Wails popup process with a native Rust/egui popup while keeping the Go organizer core. A popup-capable Windows or Linux installation must use one Organizer executable, so the custom UI works without distributing or extracting `organizer-popup.exe`.

## Goals

- Keep file watching, classification, file actions, collision handling, notification policy, and CLI in Go.
- Windows: build the Rust egui/eframe and drag-rs popup as a static library linked into the Go executable through CGO.
- Linux: keep the existing Go/Wails/GTK3 popup, but dispatch it from the same executable using a private `--internal-popup` mode.
- Preserve the authenticated loopback `/ready` and `/action` IPC contract, opaque destination IDs, startup timeout, native fallback, cancellation, and four-popup limit.
- Publish one Organizer executable per popup-capable platform/architecture with clear release asset names; retain headless-only targets where popup support is unavailable.

## Non-goals and failure conditions

- Do not rewrite the Go core or migrate Linux to Rust.
- Do not ship a sidecar popup executable, runtime extraction, Organizer-owned DLL, WebView2 on Windows, or an MSI installer unless the single-executable constraints prove impossible and the user approves an alternative.
- Do not claim desktop drag-out, DPI, monitor, or input behavior is verified from CI-only checks.
- Do not publish a popup-capable release unless Windows and Linux single-executable build/run checks pass and the combined Linux license notices/source obligations are packaged.
- The existing license audit also requires a complete dependency inventory, a tested version-matched corresponding-source offer, and qualified legal approval before distributing the Linux artifact containing the AGPL drag-out dependency.

## Approaches

1. Keep the Go/Wails helper beside the watcher. This is the current behavior and is rejected because users must install two Organizer executables.
2. Use one Go executable per platform, with a Rust static library for the Windows popup and the existing Wails popup for Linux. This is the approved issue #28 design: it preserves the Go core and Linux behavior while giving Windows the requested native UI.
3. Rewrite the whole application in Rust or use Rust/Wails on both platforms. This is rejected because the issue keeps the Go core and explicitly retains Linux Wails.

## Design calls

- The same installed executable dispatches `--internal-popup` before Cobra, singleton locks, watcher startup, or GUI initialization. The parent resolves itself with `os.Executable()` and launches a child for each notification.
- Windows popup code lives in a Rust crate with a narrow C ABI. Go owns process lifecycle and file mutations. Rust owns egui rendering, native window lifecycle, and drag-rs calls. Keep COM/OLE and the egui event loop on the required locked OS thread and contain Rust panics at the FFI boundary.
- Pin eframe 0.38.1, drag 2.2.0, and ureq 3.6.1; build the static library for `x86_64-pc-windows-gnu` with the same MinGW toolchain used by CGO.
- Linux popup code is refactored into an importable Go package. Build tags isolate Wails/CGO and GTK3 dependencies from headless-only builds. Wails starts only in the private popup mode; ordinary watcher startup remains headless.
- Keep config keys and UI/action behavior compatible. Preserve native notifications as the fallback for pre-READY failures, without generating a duplicate after READY.
- Preserve the frameless rounded popup layout, actions, configured timeout, hover/drag pause, and copy-only drag semantics. A drop-accepted signal does not prove a copy finished; never delete or mutate the source based on drag result.
- Release assets use versioned, platform/architecture-explicit executable names. Source and license archives may accompany them; no standalone popup helper is published.
- The release tag follows the current sequence (`v0.0.175` after `v0.0.174`); publishing remains subject to the license audit gate above.

## Validation

- Add Go contract and lifecycle tests plus Rust unit tests for IPC arguments, mode dispatch, panic containment, cancellation, event isolation, and child startup.
- Build the Rust Windows static library and link it into the Go executable with the supported Windows CGO toolchain. Verify PE subsystem/imports and self-spawn from paths with spaces and Unicode.
- Build and smoke-test Linux amd64 with the Wails popup integrated, GTK3 tags, and headless normal-mode startup. Preserve existing headless-only Linux arm64 behavior.
- Run existing targeted Go tests and CI checks. Record real Windows desktop acceptance as pending unless performed interactively.
- Inspect final release contents to confirm one Organizer executable per popup-capable target and required license/source notices.
