# OrganizerV2 popup license audit

This is a technical inventory, not legal advice.

## Source inventory reviewed

- OrganizerV2 original: MIT, `LICENSE` and `LICENSES/MIT.txt`.
- Windows native UI: `eframe` 0.38.1, MIT OR Apache-2.0; this project selects MIT and includes its exact text in `LICENSES/egui-MIT.txt`.
- Windows native drag: `drag` 2.2.0 from `crabnebula-dev/drag-rs`, MIT OR Apache-2.0; this project selects MIT and includes `LICENSES/LICENSE.drag-rs`.
- Linux native drag: `github.com/eaxum/wails-dragout` pinned to commit `b326ce6ab9cb966582522eadcc2388a14d450b4c`, AGPL-3.0, with upstream NOTICE preserved in `LICENSES/AGPL-NOTICE.txt`.
- Wails v3 is pinned to `v3.0.0-beta.32` for Linux.
- Tabler Icons brand asset attribution: MIT, identified in `THIRD_PARTY_NOTICES.md`.
- Other direct/transitive Cargo, Go, GTK, WebKitGTK, and runtime dependencies: **not yet a complete license-by-license audit**.

## Distribution policy

1. Popup-capable Windows releases contain one executable with Go core and Rust/egui popup; they do not link the AGPL `wails-dragout` dependency.
2. Linux amd64 popup releases contain one Go executable with Wails/GTK3 and `wails-dragout`; applicable AGPL-3.0 obligations apply to that distribution.
3. Releases include a version-matched Organizer source archive, exact pinned `wails-dragout` source archive, and license/notice archive. No separate `organizer-popup` binary is published.
4. A YAML `provider: native` setting does not remove AGPL code from a Linux executable that links it.
5. The `release.yml` publisher is guarded by the repository variable `ORGANIZER_LEGAL_APPROVED == 'true'`. Set it only after qualified legal approval for the specific artifact and source offer.

## Release gate

- [x] Preserve the project MIT text.
- [x] Preserve the upstream `wails-dragout` AGPL license and NOTICE.
- [x] Preserve the adapted drag-rs MIT notice and eframe MIT notice.
- [x] Add version-matched Organizer and `wails-dragout` source archives to the release workflow.
- [ ] Verify the entire final dependency/license manifest and dynamic libraries for each target.
- [ ] Test the version-matched corresponding-source offer for the exact release tag.
- [ ] Obtain qualified legal approval for the Linux AGPL-linked distribution.

The Release workflow builds artifacts while the gate is pending but does not publish a GitHub Release unless the repository variable is set after approval.
