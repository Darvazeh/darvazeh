# Apps

Each app is a thin UI on top of the shared [core](../core) and talks to it only through the
[local API](../docs/api.md).

| App | Status | How traffic reaches Iran |
|---|---|---|
| [linux](linux) | shipping (Python service, moving to the Go core) | PAC file in KDE, GNOME and Firefox |
| [windows](windows) | shipping: WinUI 3 tray app, per-user installer (x64, ARM64) | PAC file in Windows proxy settings and Firefox |
| [macos](macos) | shipping: SwiftUI menu bar app, universal `.dmg` | PAC file in macOS network settings and Firefox |
| [android](android) | planned | `VpnService`, only Iranian IP ranges routed |
| [ios](ios) | planned | Network Extension packet tunnel, only Iranian IP ranges routed |
