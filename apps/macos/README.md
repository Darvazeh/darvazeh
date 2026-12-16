# Darvazeh for macOS (planned)

A menu bar app (SwiftUI) on top of `darvazehd` from [core](../../core). Tracked in the "macOS" milestone.

- [ ] Run `darvazehd` as a LaunchAgent for the current user
- [x] Install the PAC on every enabled network service (`core/sysproxy/macos.go`, asks once for an admin password)
- [ ] Firefox: `user.js` in every profile
- [ ] Menu bar UI: connect/disconnect, mode, server list, through the [local API](../../docs/api.md), following [docs/design.md](../../docs/design.md)
- [ ] Signed and notarized `.dmg` (needs an Apple Developer account), then a Homebrew tap
