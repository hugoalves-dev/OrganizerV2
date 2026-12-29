# Issue #28: single-executable popup acceptance and release evidence

## Distribution contract

| Target | Popup implementation | Expected release asset |
|---|---|---|
| Windows x64 | Go core + Rust/egui/eframe + drag-rs, statically linked | `Organizer-<tag>-windows-x64.exe` |
| Linux x64 | Go core + Wails v3/GTK3 popup | `Organizer-<tag>-linux-x64` |
| Linux arm64 | Headless Go core, native notification only | `Organizer-<tag>-linux-arm64-headless` |

Popup-capable targets contain one Organizer executable. There is no separate popup process on disk, runtime extraction, WebView2 requirement on Windows, or Rust migration on Linux.

## Automated evidence

The CI workflows check Rust formatting/Clippy/tests, Windows static linking/PE imports, Linux GTK3/Wails bindings/tests/build, Linux arm64 headless cross-build, private-mode dispatch, and release asset names. A CI pass does not certify physical drag, DPI, monitor, taskbar, or native Wayland behavior.

## Performance comparison

Compare release builds of v0.0.174 (Go/Wails helper) and the Rust/egui popup on the same Windows machine with `tools/popup-benchmark.ps1`. Run repeated first-process and warm-cache trials. Record:

- launch-to-authenticated-READY median and p95;
- popup process-tree private working set and CPU time;
- drag start-to-native-cursor latency;
- Windows version, CPU, GPU, memory, WebView2 version, Go/Rust versions, and build flags.

| Build | First-process READY median/p95 | Warm-process READY median/p95 | Max private / working set; warm CPU median/p95 | Drag latency |
|---|---|---|---|---|
| v0.0.174 Wails helper | 694.47 / 694.47 ms | 645.23 / 707.83 ms | 213.20 / 356.63 MB; 1906.25 / 2093.75 ms | Manual measurement pending |
| Rust/egui single executable | 868.73 / 868.73 ms | 899.87 / 1077.77 ms | 110.28 / 101.46 MB; 500.00 / 609.38 ms | Manual measurement pending |

These 20-run samples were captured on the same Windows x64 host. The Rust popup used about 48% less peak private memory, 72% less peak working set, and 74% less warm CPU time, but its READY median was about 39% slower and its warm p95 about 52% slower. The process-per-notification implementation therefore **fails the issue's startup-improvement gate**, despite its resource reductions. Raw samples are in [issue-28-benchmark-results.csv](issue-28-benchmark-results.csv). No startup improvement claim is made.

Run `tools/popup-benchmark.ps1 -WailsPopup <v0.0.174 organizer-popup.exe> -RustOrganizer <new Organizer exe> -Runs 20 -DurationSeconds 6 -OutputPath <report.csv>`. The CSV stores snapshots 250 ms and 750 ms after READY; CPU is cumulative through the 750 ms sample. For one long-lived manual UI pass, use `-Runs 1 -DurationSeconds 120` and close each popup after checking it. Drag-initiation latency is a manual desktop measurement; record it alongside the CSV.

## Manual desktop checks

Record Windows drag/cancel, copy checksum, unicode/spaced names, DPI 100/150/200%, taskbar position, multi-monitor placement, action routing, concurrent popups, and self-spawn from a path with spaces/Unicode. Test Linux X11 and native Wayland independently and keep drag-out marked experimental unless each environment is confirmed.

## Release gate

The release workflow publishes only after the version-matched source and license archives are present and `ORGANIZER_LEGAL_APPROVED=true` has been set after qualified legal approval. The complete transitive dependency/license inventory remains a separate prerequisite in `docs/issue-17-license-audit.md`.

### Evidence log

```text
Release tag:
Commit:
Windows CI run:
Linux x64 CI run:
Linux arm64 CI run:
Performance report:
Windows desktop report:
Linux X11 report:
Linux native Wayland report:
Qualified legal approval/source offer:
```
