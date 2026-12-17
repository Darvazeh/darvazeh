# Darvazeh core

The Go core shared by every Darvazeh app. It does everything that is the same on all platforms:

| Package | Role | Ported from `apps/linux/src/darvazeh/` |
|---|---|---|
| `pac` | the PAC file browsers load once | `relay.pac()` (done, byte-for-byte identical) |
| `api` | the [local API](../docs/api.md) every UI talks to | `controller.api()` (done) |
| `sysproxy` | install the PAC in Windows and macOS proxy settings and restore them on uninstall | `sysproxy.py` (Windows and macOS done; Linux stays in Python for now) |
| `firefox` | the same PAC in `user.js` of every Firefox profile, on Windows, macOS and Linux | `sysproxy.py` Firefox part (done) |
| `config` | data directory, `settings.json` (same keys and files as Linux) | `config.py` (done) |
| `sources` | download public lists, keep Iranian IPs | `sources.py` (done) |
| `upstream` | connect through an HTTP, SOCKS4 or SOCKS5 proxy | `relay.connect_via()` (done) |
| `checker`, `pool` | test each server (opens an Iranian site, exits from Iran), rank them | `checker.py`, `pool.py` (done, no `curl` needed) |
| `scan` | build the pre-tested server list every 30 minutes on GitHub Actions (`cmd/proxyscan`, [docs](../docs/proxy-list.md)) | new |
| `relay` | local HTTP/CONNECT proxy, Iran-only routing, racing and failover | `relay.py` (done) |
| `controller` | connect/disconnect, health checks, scheduled refresh | `controller.py` (done) |
| `tun` | VPN mode for iOS and Android (packets to proxy connections) | new |

Outputs:

- **Desktop**: `cmd/darvazehd`, one static binary for Linux, Windows and macOS. Each desktop app runs it as a
  background service and only adds its UI and the code that installs the PAC in system settings.
- **Mobile**: `gomobile bind` builds `Darvazeh.xcframework` for iOS and an `.aar` for Android.

No dependencies outside the Go standard library unless there is no other way (the `tun` package will need one).

```bash
go test ./...
go run ./cmd/darvazehd -port 8899        # the service
go run ./cmd/darvazehd pac install       # point Windows or macOS proxy settings at the PAC (once)
go run ./cmd/darvazehd pac uninstall     # put the previous settings back
```

`-data DIR` picks the data directory. The default is `~/Library/Application Support/Darvazeh` on macOS,
`%AppData%\Darvazeh` on Windows and `~/.local/share/darvazeh` on Linux (the same files as the Python service).
