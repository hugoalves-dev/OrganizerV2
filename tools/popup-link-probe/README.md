# Popup static-link probe

This remains the dependency-free Go/Rust process and OLE regression probe added by PR #29. Production Windows popup code lives in `internal/popup/windows`; this probe does not exercise eframe, drag-rs, or the production UI. It starts itself with `--internal-popup` through `os.Executable()`, checks OLE initialization and teardown on a locked OS thread on Windows, checks that popup children have no console, and checks that a contained Rust panic in one child leaves the parent able to launch another child.

The probe passes integer status codes by value. No allocation or pointer crosses the ABI. The Go program owns process launch and cancellation. Windows uses the GNU x86-64 Rust target and MinGW-w64 for CGO. The child uses `DETACHED_PROCESS`, preserving the console subsystem for normal CLI execution.

## Run

From this directory on Windows x86-64, use stable Rust with the `x86_64-pc-windows-gnu` target, Go 1.25+, and MSYS2 MINGW64 with `mingw-w64-x86_64-gcc`. Run in the MINGW64 shell with the toolchains on PATH.

```bash
export CC=gcc CGO_ENABLED=1
cargo fmt --check
cargo clippy --locked --target x86_64-pc-windows-gnu -- -D warnings
cargo test --locked --target x86_64-pc-windows-gnu
cargo build --release --locked --target x86_64-pc-windows-gnu
go build -ldflags="-linkmode=external -extldflags=-static" -o "target/Pop-up café.exe" .
objdump -p "target/Pop-up café.exe" | grep -E 'Subsystem|DLL Name'
"target/Pop-up café.exe"
```

On Linux x86-64, use GCC, the `x86_64-unknown-linux-gnu` Rust target, and Go 1.25+.

```bash
cargo build --release --locked --target x86_64-unknown-linux-gnu
CGO_ENABLED=1 go build -ldflags="-linkmode=external" -o "target/Pop-up café" .
"target/Pop-up café"
```

Both commands should print `static-link probe passed`.

## Production acceptance not covered by this probe

- The production Windows `internal/popup/windows` code must link eframe and drag-rs and receive its own CI and real-desktop verification.
- Measure the v0.0.174 Wails popup and production Rust popup on the same Windows machine; report cold/warm median and p95, process-tree memory/CPU, and drag latency in `docs/issue-28-acceptance.md`.
- Test the integrated Linux Wails/GTK3 executable and keep native X11/Wayland validation separate. Complete the combined-artifact license audit before publishing.
