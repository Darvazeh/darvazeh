# Darvazeh for Windows

A tray app on top of `darvazehd` from [core](../../core). Windows 10 and 11, x64 and Arm64. Tracked in the
"Windows" milestone.

## What it does

- **Tray icon** next to the clock. Left click opens the Darvazeh window, right click opens a menu with
  connect/disconnect, mode, servers, "add server from clipboard", start at login and quit. The icon is an
  outline when off (light or dark, following the taskbar theme), filled green when connected and amber with
  dots while connecting, so the state never depends on colour alone. The tooltip says the state in words.
- **Window** (WebView2, Windows 11 Fluent look, right to left): the power button, mode, the exit city, IP
  and traffic while connected, the server list, adding your own server, and settings. It follows the
  Windows light/dark theme, uses a dark title bar and rounded corners, opens above the tray, and closes
  with <kbd>Esc</kbd>. <kbd>Ctrl</kbd>+<kbd>Enter</kbd> connects or disconnects and <kbd>F5</kbd> refreshes
  the list. States and words follow [docs/design.md](../../docs/design.md).
- **Proxy setting**: the PAC file goes into the per-user Windows proxy setting (Edge, Chrome and most
  apps) and into `user.js` of every Firefox profile, once, through
  [`core/sysproxy`](../../core/sysproxy) and [`core/firefox`](../../core/firefox). Running browsers are told
  at once. When Darvazeh is not running the PAC falls back to a direct connection, so the internet never
  breaks.
- **Service**: starts `darvazehd.exe` (next to `Darvazeh.exe`) hidden, restarts it if it stops, and stops it
  on quit. All control goes through the [local API](../../docs/api.md).
- **Start at login** through `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` (on by default, a switch in
  the window and the menu). At login it stays in the tray; starting it by hand opens the window. Starting it
  again while it runs brings the window to the front.
- **No administrator rights** anywhere: per-user installer, per-user registry, per-user files.
- **Uninstall** restores the previous proxy setting, cleans Firefox and removes the login entry
  (`Darvazeh.exe --uninstall`, run by the uninstaller).

Files: `%LOCALAPPDATA%\Programs\Darvazeh` (program), `%LOCALAPPDATA%\Darvazeh` (tray log, proxy backup,
WebView2 data), `%APPDATA%\Darvazeh` (service settings and server lists).

## Build

Go 1.26+, from Linux, macOS or Windows:

```bash
cd apps/windows
go test ./...
./build.sh 1.2.0          # dist/x64 and dist/arm64: Darvazeh.exe + darvazehd.exe
```

Installers need [Inno Setup 6](https://jrsoftware.org/isinfo.php) on Windows:

```powershell
./installer/build.ps1 -Version 1.2.0     # dist/Darvazeh-1.2.0-windows-x64-setup.exe and -arm64-setup.exe
./installer/smoke-test.ps1 -Version 1.2.0  # install, run, check, uninstall (what CI does)
```

The window needs the Microsoft Edge WebView2 Runtime, which ships with Windows 11 and current Windows 10.
Without it Darvazeh offers the download and everything still works from the tray menu.

## Code

| File | Role |
|---|---|
| `client.go` | local API client (never goes through a proxy) |
| `view.go` | what the tray shows for a given `/api/status` (tested on every platform) |
| `setup.go` | PAC and Firefox install/uninstall with a backup of the old setting |
| `tray_windows.go` | tray icon and menu (`fyne.io/systray`) |
| `window_windows.go`, `ui/index.html` | the window (`github.com/jchv/go-webview2`) |
| `service_windows.go` | runs `darvazehd.exe` |
| `startup_windows.go`, `winapi_windows.go` | login entry, clipboard, message boxes, single instance |
| `installer/` | Inno Setup script, build and smoke-test scripts |
| `winres/` | exe icon, version info and manifest (per-monitor DPI v2) |

## Next

- [ ] Code signing for the installer, then winget and Scoop
- [ ] Toast notifications for a connection made in the background or an unexpected disconnect
- [ ] English UI next to Persian
