# Third-Party Notices

## Tabler Icons

OrganizerV2's checklist brand asset is adapted from the `checklist` icon in Tabler Icons.

- Project: https://github.com/tabler/tabler-icons
- Copyright: Paweł Kuna and Tabler Icons contributors
- License: MIT

## Windows Rust popup

- UI: `eframe` 0.38.1 from https://github.com/emilk/egui, licensed MIT OR Apache-2.0. The MIT option is used; its exact text is in `LICENSES/egui-MIT.txt`.
- Native file drag: `drag` 2.2.0 from https://github.com/crabnebula-dev/drag-rs, licensed MIT OR Apache-2.0. The MIT notice is included as `LICENSES/LICENSE.drag-rs`.
- The pinned Rust dependency tree is recorded in `internal/popup/windows/Cargo.lock`.

## Linux Wails popup

- Wails: `github.com/wailsapp/wails/v3` v3.0.0-beta.32.
- Native drag-out: `github.com/eaxum/wails-dragout` pinned to commit `b326ce6ab9cb966582522eadcc2388a14d450b4c`, licensed AGPL-3.0. The exact license and upstream notice are in `LICENSES/AGPL-3.0.txt` and `LICENSES/AGPL-NOTICE.txt`.
- Adapted drag-rs portions retain the original MIT text in `LICENSES/LICENSE.drag-rs`.
- The matching `wails-dragout` source archive is included with releases that pass the license gate.

The complete direct and transitive dependency/license inventory and qualified legal approval remain pending in `docs/issue-17-license-audit.md`. No AGPL-linked Linux release should be published until that gate is complete.
