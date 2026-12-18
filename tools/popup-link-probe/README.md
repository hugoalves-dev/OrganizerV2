# Popup static-link probe

Issue #28 requires testing the Go/Rust boundary before integrating the Windows GUI. This standalone program links a dependency-free Rust static library into a CGO console executable. It starts itself with `--internal-popup` through `os.Executable()`, checks OLE initialization and teardown on a locked OS thread on Windows, checks that popup children have no console, and checks that a contained Rust panic in one child leaves the parent able to launch another child.

The probe passes integer status codes by value. No allocation or pointer crosses the ABI. The Go program owns process launch and cancellation. Windows uses the GNU x86-64 Rust target and MinGW-w64 for CGO. The child uses `CREATE_NO_WINDOW`, preserving the console subsystem for normal CLI execution.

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

## Acceptance still pending

- Link eframe and drag-rs with the same toolchain. Verify the native window handle, event loop and OLE drag-out on a real Windows desktop.
- Measure production Wails and Rust builds on the same Windows machine. Record cold and warm runs separately and report median and p95. Measure spawn-to-visible using desktop capture and spawn-to-authenticated-READY at the callback receiver. Sample total private working set and CPU time over the same startup and visible intervals, including WebView2 descendants. Time drag from the input threshold to the native drag cursor with the same Explorer target and sample file.
- Verify a separate Wails/GTK3 single-executable probe on Linux, including headless startup without a display. Complete the combined-artifact license audit before changing release packaging.
