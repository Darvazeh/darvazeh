# How Darvazeh works

```
Chrome / Firefox ──PAC: "PROXY 127.0.0.1:8899; DIRECT"──▶ Darvazeh relay (always running)
                                                           ├─ connected + Iranian site ─▶ Iranian proxy ─▶ site
                                                           └─ otherwise ───────────────▶ direct
```

## Why a PAC file and an always-on relay?

The obvious approach, switching the desktop proxy setting on Connect, does not work in practice:

| Problem | Seen on |
|---|---|
| The browser reads the proxy setting only at startup (the config file is bind-mounted into the sandbox, so later changes are invisible) | Chrome flatpak |
| The desktop proxy setting is ignored completely | Firefox flatpak |
| Open keep-alive / HTTP/2 connections keep using the old route | all browsers |

So Darvazeh writes the browser setting **once**: a PAC file served by the relay that says *use 127.0.0.1:8899, and if it doesn't answer go DIRECT*. The relay runs in the background: a `systemd --user` service on Linux, `darvazehd` started by the tray app on Windows, and a LaunchAgent on macOS. Connect and Disconnect only flip a switch inside the relay and close open tunnels so the browser reconnects through the new route. If the service is stopped, browsers silently go direct, so the internet never breaks.

## Where the servers come from

Darvazeh downloads public proxy lists (Databay and Proxifly lists already filtered to Iran, plus large worldwide lists filtered by [Iranian IP blocks](https://www.ipdeny.com/ipblocks/)) and tests **every** candidate:

1. an Iranian site (digikala.com / aparat.com) must really open through it, over HTTPS, **and**
2. its exit IP must really be in Iran.

The list refreshes every 6 hours (or right away when fewer than 3 working servers are left), the current server is health-checked every 60 seconds, and each new connection races the best few servers, so a dying server is replaced without you noticing. Nothing is hard-coded: the source URLs live in `~/.local/share/darvazeh/sources.json` and can be edited.

These are servers found by internet scanners, often misconfigured machines. They are short-lived and **not trustworthy**. For anything sensitive, [use your own server](own-server.md).

## Files

| Path | What |
|---|---|
| `~/.local/share/darvazeh/app/` | the installed program |
| `~/.local/share/darvazeh/proxies.json` | tested server list (rewritten automatically) |
| `~/.local/share/darvazeh/sources.json` | where lists come from (editable) |
| `~/.local/share/darvazeh/custom_proxies.txt` | your own servers |
| `~/.local/share/darvazeh/settings.json` | mode, port, auto-connect, extra Iranian domains |
| `~/.config/systemd/user/darvazeh.service` | the background relay |

These are the Linux paths. Windows keeps the service files in `%APPDATA%\Darvazeh` (the app log is in `%LOCALAPPDATA%\Darvazeh`) and macOS in
`~/Library/Application Support/Darvazeh`.

## Code map

The shared Go core, `darvazehd`, is in [`core/`](../core); the [Windows](../apps/windows) and [macOS](../apps/macos) apps run it and talk to it through the [local API](api.md). The Linux app lives in `apps/linux/src/darvazeh/` and still has its own Python service with the same API:

| Module | Role |
|---|---|
| `relay.py` | asyncio HTTP proxy: routing, racing/failover, PAC + local API |
| `controller.py` | the service: connect/disconnect, health checks, scheduled list updates, JSON API |
| `pool.py`, `checker.py`, `sources.py` | download, filter and test servers |
| `sysproxy.py` | install the PAC for KDE, GNOME and Firefox; browser restart helper |
| `gui.py`, `client.py`, `cli.py` | GTK 4 window and command line (both talk to the service) |
