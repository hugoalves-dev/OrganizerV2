# Issue 28 Single-Executable Popup Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship one Organizer executable per popup-capable platform that runs the organizer core and its custom notification popup.

**Architecture:** The Go executable owns the watcher and notification IPC. It relaunches itself with a private `--internal-popup` mode. Windows calls a Rust egui/eframe static library through CGO; Linux calls the existing Wails/GTK3 popup package from the same Go module. Releases contain one executable per target plus named source and license materials.

**Tech Stack:** Go 1.27.2, Rust stable, eframe 0.38.1, drag 2.2.0, ureq 3.6.1, CGO, Wails v3 beta.32, GTK3/WebKitGTK 4.1, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-12-29-issue-28-single-executable-design.md`

## Investigation Findings

- Base: `origin/main` at v0.0.174 / commit `1767377`; the work branch fast-forwarded to this point.
- Baseline: `go test ./...` passes 161 tests in 7 packages.
- Current production popup is the nested Go 1.27.2 Wails module at `cmd/organizer-popup`; root Go is 1.25.0. Linux single-executable integration therefore requires moving that package under the root module and raising the root minimum to Go 1.27.2.
- The release workflow still builds and publishes `organizer-popup.exe` separately and a two-executable ZIP. The CI workflow also has an auto-publish job, so tag releases need one publisher.
- PR #29's Rust crate is dependency-free static-link/process/OLE proof only; it does not contain eframe or drag-rs production UI. Its GNU target + MinGW workflow is the existing toolchain pattern to extend.
- Local environment has Go 1.26.2 and Rust 1.99.0 but no MinGW GCC; Windows CGO link verification must run on the GitHub Windows/MinGW runner.
- `docs/issue-17-license-audit.md` still marks complete dependency-license inventory, version-matched source distribution, and qualified legal approval as pending. Public Linux release is gated on those checks.

## Global Constraints

- Preserve CLI flags, YAML keys, action allowlists, authenticated `/ready` and `/action` IPC, opaque shortcut IDs, native fallback, cancellation, diagnostics, and the four-popup limit.
- Keep all file operations, event registration, collision handling, and notification policy in Go.
- Windows popup is Rust egui/eframe + drag-rs statically linked into the Go executable; no Wails, WebView2, sidecar helper, runtime extraction, or Organizer-owned DLL.
- Linux keeps Go/Wails v3 + wails-dragout/GTK3 in the same executable; no Rust migration.
- Preserve Linux arm64 headless-only support.
- A popup-capable release is published only after Windows and Linux single-executable build/run checks and license/source packaging checks pass.
- The existing release audit additionally requires a complete dependency inventory, a tested version-matched corresponding-source offer, and qualified legal approval before publishing the AGPL-linked Linux artifact.
- Use versioned, platform/architecture-explicit release filenames; do not publish `organizer-popup.exe` as a separate asset.
- The Windows Rust popup is a self-spawned child of the same executable, entered before Cobra and run on a locked OS thread. The Rust FFI uses UTF-8 JSON and returns only integer status codes.
- Pin `eframe = 0.38.1`, `drag = 2.2.0`, and `ureq = 3.6.1`; commit `Cargo.lock`.

## Review Focus

- A path containing spaces or Unicode must survive parent self-spawn and popup parsing; cover with Go process-argument and Rust FFI tests.
- Missing GUI/display or popup startup failure must not start Wails in normal mode and must preserve the native fallback; cover with dispatch, headless-start, and lifecycle tests.
- A failed Rust child must not terminate the watcher or duplicate a notification after READY; cover with child exit and READY contract tests.
- Simultaneous notifications must retain the four-slot limit and correct event/action routing; preserve and extend notifier concurrency tests.
- Builds without CGO or popup support must retain the documented headless target behavior; cover with the CI build matrix.
- A startup improvement must be measured on the same Windows machine with cold/warm runs and reported as median/p95; drag-out, DPI, taskbar, and multi-monitor checks need recorded desktop results.

---

### Task 1: Add early same-executable popup dispatch and preserve IPC

**Files:**
- Modify: `cmd/organizer/main.go`
- Create: `cmd/organizer/popup_mode.go`
- Create: `cmd/organizer/popup_windows.go`, `cmd/organizer/popup_linux.go`, and `cmd/organizer/popup_other.go` as compile-safe stubs replaced by Tasks 2 and 3
- Modify: `internal/notifier/custom_popup.go`
- Create: `internal/notifier/popup_child_windows.go`
- Create: `internal/notifier/popup_child_other.go`
- Modify: `internal/notifier/custom_popup_args_test.go`
- Modify: `internal/notifier/popup_lifecycle_test.go`
- Modify: `internal/notifier/popup_lifecycle_windows_test.go`
- Create: `cmd/organizer/popup_mode_test.go`

**Interfaces:**
- `main()` checks `dispatchInternalPopup(os.Args[1:])` before `Execute()`; the private mode is `--internal-popup`.
- The notifier still sends the existing notification values as flags, but invokes `os.Executable()` with `--internal-popup` instead of looking for `organizer-popup(.exe)`.
- Windows child launch uses `DETACHED_PROCESS` (`CreationFlags: 0x00000008`) so the self-spawned popup has no console; stdout/stderr remain captured for startup diagnostics.
- `runInternalPopup(args []string) error` is implemented by platform-specific files in later tasks.

- [ ] **Step 1: Add failing Go tests** for early internal-mode dispatch, regular CLI fallthrough, and the exact self-spawn argument list with Unicode/spaces.
- [ ] **Step 2: Run the targeted Go tests and confirm the dispatch and helper lookup expectations fail.**
- [ ] **Step 3: Implement early dispatch and change the notifier to self-spawn with `--internal-popup`; add Windows `DETACHED_PROCESS` and keep `/ready`, `/action`, auth, fallback, diagnostics, and lifecycle behavior intact.**
- [ ] **Step 4: Run `go test ./cmd/organizer ./internal/notifier` with `CGO_ENABLED=0` and verify dispatch and lifecycle tests pass without the Rust library.**

### Task 2: Build the Windows Rust popup and link it into Organizer

**Files:**
- Modify: `.gitignore` for the new Rust `target/` output
- Create: `internal/popup/windows/Cargo.toml`
- Create: `internal/popup/windows/Cargo.lock`
- Create: `internal/popup/windows/src/lib.rs`
- Create: `internal/popup/windows/src/ui.rs`
- Modify: `cmd/organizer/popup_windows.go`
- Create: `cmd/organizer/popup_windows_nocgo.go`
- Create: `cmd/organizer/popup_windows_args.go`
- Create: `cmd/organizer/popup_windows_test.go`
- Modify: `cmd/organizer/main.go`

**Interfaces:**
- The Rust static library exports `organizer_run_popup(payload: *const c_char) -> c_int`; the Go caller owns the input `C.CString` and frees it after return. No Rust-owned allocation crosses the ABI.
- The payload carries the same file/category/event/callback/token/duration/position/choices/action flags as the current popup helper.
- Rust sends authenticated `/ready` only after the complete UI is shown and `/action` for existing actions. It never owns file mutation.
- eframe `Frame` supplies the `raw-window-handle` required by `drag::start_drag`; keep OLE and the eframe event loop on the same locked OS thread.
- Preserve the rounded frameless surface, action order/visibility, timeout, hover/drag pause, and copy-only text. A `Dropped` result only means the target accepted the drag; never remove or update the source based on that result.
- The `!cgo` Windows build returns a clear unsupported-popup error so the existing Go native notification fallback remains available.

- [ ] **Step 1: Add failing Rust tests** for payload validation, Unicode/spaced paths, allowed actions, cancellation result, and panic containment at the FFI boundary.
- [ ] **Step 2: Run `cargo test --locked` in `internal/popup/windows` and confirm the contract tests fail before implementation.**
- [ ] **Step 3: Implement the eframe window and `drag::start_drag` integration** with frameless/topmost/taskbar-hidden placement, Win32 work-area placement, configured timeout, hover/drag dismissal pause, and the existing action controls.
- [ ] **Step 4: Add the CGO wrapper and test the Windows internal mode calls the Rust entry point without crossing ownership or auth-token boundaries.**
- [ ] **Step 5: Run `cargo fmt --check`, `cargo clippy --locked --target x86_64-pc-windows-gnu -- -D warnings`, `cargo test --locked --target x86_64-pc-windows-gnu`, and the Windows Go popup tests.**

### Task 3: Integrate the Linux Wails popup into the main Go module

**Files:**
- Move/refactor: `cmd/organizer-popup/{diagnostics.go,ipc.go,main.go,service.go}` to `internal/popup/linux/`
- Move/refactor: `cmd/organizer-popup/{args_test.go,diagnostics_test.go,frontend_test.go,service_test.go}` to `internal/popup/linux/`
- Move/refactor: `cmd/organizer-popup/assets/{index.html,main.js,bindings/.gitkeep}` to `internal/popup/linux/assets/`
- Remove: `cmd/organizer-popup/go.mod` and `cmd/organizer-popup/go.sum`
- Modify: `.gitignore` to keep generated Wails bindings out of source control
- Modify: `go.mod` and `go.sum`
- Modify: `cmd/organizer/popup_linux.go`
- Create: `cmd/organizer/popup_linux_headless.go`
- Modify: `cmd/organizer/popup_mode.go`
- Modify: `internal/notifier/custom_popup.go`
- Modify: popup frontend and IPC tests under `internal/popup/linux/` and `internal/notifier/`

**Interfaces:**
- `internal/popup/linux.Run(args []string) error` owns Wails setup and the existing service/window lifecycle; replace the old `package main` entry point without changing its window or IPC behavior.
- Wails code compiles only for Linux popup-capable CGO builds with the GTK3 tag; headless Linux arm64 and unsupported builds keep `notify-send` fallback.
- Normal `organizer` mode does not initialize GTK, WebKitGTK, Wails, or a window.
- The root module minimum becomes Go 1.27.2, required by the existing Wails helper module; no Wails package is imported by the Windows build.

- [ ] **Step 1: Add failing tests** for Wails popup-mode dispatch, normal headless startup without display initialization, and existing frontend READY/action bindings.
- [ ] **Step 2: Run targeted Go tests and confirm the new internal mode and package imports fail.**
- [ ] **Step 3: Refactor the existing Wails `main` into an importable `Run(args []string) error` package and remove the nested module boundary.**
- [ ] **Step 4: Add Linux popup/headless build-tag dispatch and integrate Wails dependencies in the root module at the minimum supported Go version.**
- [ ] **Step 5: Run `go test ./internal/popup/linux ./internal/notifier ./cmd/organizer` with the supported GTK3 build settings and a headless normal-mode smoke test.**

### Task 4: Update CI and release packaging

**Files:**
- Modify: `.github/workflows/ci.yml`
- Modify: `.github/workflows/release.yml`
- Modify: `LICENSES/` and `THIRD_PARTY_NOTICES.md`

**Interfaces:**
- Windows CI installs Rust stable for `x86_64-pc-windows-gnu` and MinGW; builds the Rust static library, then links it into one CGO Go executable.
- Linux amd64 CI installs GTK3/WebKitGTK and builds one CGO Go executable containing the internal Wails popup.
- Linux arm64 remains a headless-only Go executable.
- Release assets are named `Organizer-<tag>-windows-x64.exe`, `Organizer-<tag>-linux-x64`, and `Organizer-<tag>-linux-arm64-headless`; license and corresponding-source archives have matching tag names.
- Tag-triggered `.github/workflows/release.yml` is the sole release publisher; remove the current duplicate auto-publish job from `.github/workflows/ci.yml`.
- The release workflow publishes only when the repository variable `ORGANIZER_LEGAL_APPROVED` is exactly `true`; a workflow dispatch on the approved tag can publish after the legal gate is fulfilled.

- [ ] **Step 1: Add failing release-content checks** to assert the release file list has one Organizer executable per target and no `organizer-popup` binary.
- [ ] **Step 2: Run the checks against the current workflow and confirm they fail because it publishes the sidecar popup files.**
- [ ] **Step 3: Update CI/release jobs for Windows Rust+CGO, integrated Wails Linux amd64, and headless Linux arm64; remove duplicate CI auto-publishing.**
- [ ] **Step 4: Package versioned executable names, exact-tag Organizer source, pinned `wails-dragout` source, and required license notices.**
- [ ] **Step 5: Run workflow lint/build checks and inspect generated release contents for one Organizer executable per target and no popup helper.**

### Task 5: Update migration and platform documentation

**Files:**
- Modify: `README.md`
- Modify: `configs/config.yaml`
- Modify: `docs/issue-17-custom-popup.md`
- Modify: `docs/issue-17-acceptance.md`
- Modify: `docs/issue-17-license-audit.md`
- Modify: `internal/notifier/custom_popup.go`
- Modify: `internal/notifier/notifier_linux.go`
- Modify: `internal/notifier/custom_popup_args_test.go`
- Modify: `THIRD_PARTY_NOTICES.md`
- Modify: `tools/popup-link-probe/README.md`
- Create: `docs/issue-28-acceptance.md`
- Create: `docs/superpowers/specs/2026-12-29-issue-28-single-executable-design.md`
- Modify: `docs/superpowers/plans/2026-12-29-issue-28-single-executable.md`

- [ ] **Step 1: Add documentation assertions** for the one-executable platform matrix, old sidecar migration, Linux system libraries, Windows toolchain, and license/source files.
- [ ] **Step 2: Run the doc check or targeted searches and confirm old sidecar install instructions are still present.**
- [ ] **Step 3: Document one executable dispatch, platform dependencies, fallback behavior, migration from side-by-side installs, and release names.**
- [ ] **Step 4: Re-run the doc check and inspect the full diff against issue #28 acceptance criteria.**

### Task 6: Verify platform builds and publish the release

**Files:**
- Verify: `.github/workflows/ci.yml`
- Verify: `.github/workflows/release.yml`
- Verify: generated release assets and license/source archives
- Create: `tools/popup-benchmark.ps1` for same-machine READY/process-tree measurements
- Measure: old v0.0.174 Wails popup and new Rust popup on the same Windows machine

- [ ] **Step 1: Run Go tests and vet on Windows and Linux, Rust fmt/Clippy/tests, Windows PE/import checks, and Linux GTK3 build/smoke checks.**
- [ ] **Step 2: Run internal self-spawn tests from a path with spaces and Unicode; verify headless normal startup does not initialize GUI code.**
- [ ] **Step 3: Measure cold/warm old and new Windows launch-to-READY, process-tree memory/CPU, and Explorer drag initiation on the same machine; report median/p95 and require a measurable startup improvement with no material regression.**
- [ ] **Step 4: Record real Windows drag/cancel, DPI/taskbar/multi-monitor acceptance and Linux X11/Wayland status separately; do not claim unperformed desktop behavior.**
- [ ] **Step 5: If builds, required performance criteria, release-content checks, and the documented qualified legal approval gate pass, publish `v0.0.175` with the organized filenames; otherwise stop and report the specific blocker.**
