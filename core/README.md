# Darvazeh core

The Go core shared by every Darvazeh app. It will do everything that is the same on all platforms:

| Package | Role | Ported from `apps/linux/src/darvazeh/` |
|---|---|---|
| `pac` | the PAC file browsers load once | `relay.pac()` (done, byte-for-byte identical) |
| `api` | the [local API](../docs/api.md) every UI talks to | `controller.api()` (done, with a placeholder controller) |
| `sysproxy` | install the PAC in Windows and macOS proxy settings and restore them on uninstall | `sysproxy.py` (Windows and macOS done; Linux stays in Python for now) |
| `firefox` | the same PAC in `user.js` of every Firefox profile, on Windows, macOS and Linux | `sysproxy.py` Firefox part (done) |
| `sources` | download public lists, keep Iranian IPs | `sources.py` |
| `checker`, `pool` | test each server (opens an Iranian site, exits from Iran), rank them | `checker.py`, `pool.py` |
| `relay` | local HTTP/CONNECT proxy, Iran-only routing, racing and failover | `relay.py` |
| `controller` | connect/disconnect, health checks, scheduled refresh | `controller.py` |
| `tun` | VPN mode for iOS and Android (packets to proxy connections) | new |

Outputs:

- **Desktop**: `cmd/darvazehd`, one static binary for Linux, Windows and macOS. Each desktop app runs it as a
  background service and only adds its UI and the code that installs the PAC in system settings.
- **Mobile**: `gomobile bind` builds `Darvazeh.xcframework` for iOS and an `.aar` for Android.

No dependencies outside the Go standard library unless there is no other way (the `tun` package will need one).

```bash
go test ./...
go run ./cmd/darvazehd -port 8899
```
