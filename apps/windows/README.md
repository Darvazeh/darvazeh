# Darvazeh for Windows

A native WinUI 3 (Windows App SDK) tray app on top of `darvazehd` from [core](../../core).
Windows 10 (1809+) and 11, x64 and Arm64. It follows [docs/design.md](../../docs/design.md).

## What it does

- **Tray icon** in the notification area. Left click opens the flyout; right click opens a WinUI menu with
  Open, Connect/Disconnect, mode, Settings and Quit. Off, connecting and connected differ in shape (outline,
  dots, filled), not only colour; the "off" glyph follows the taskbar's light or dark theme; the tooltip says
  the state in words.
- **Flyout** above the tray, with Acrylic: the power button, the state in words with a progress bar, mode,
  the exit city, IP (copy button), ping and traffic while connected, and the server picker. It closes when it
  loses focus or on <kbd>Esc</kbd>. <kbd>Ctrl</kbd>+<kbd>Enter</kbd> connects or disconnects, <kbd>F5</kbd>
  refreshes the list, <kbd>Ctrl</kbd>+<kbd>S</kbd> opens Settings. On first run it explains how to keep the
  icon out of the overflow.
- **Settings** window with Mica and a `NavigationView`: General (mode, connect automatically, open at login,
  notifications), Servers (list, pick, refresh, add your own with inline errors), Advanced (copy the log, open
  the log folder, restart the service) and About (version, safety note, source, report a problem, privacy).
  Built from `ToggleSwitch`, `RadioButtons`, `ListView` and Community Toolkit `SettingsCard`s.
- **Notifications** only for what you did not see: a connection made in the background and an unexpected
  disconnect.
- **Right to left** throughout, Persian first; IPs and URLs in left-to-right isolates. System light, dark and
  high-contrast themes, accent colour, Narrator names on icon-only buttons, full keyboard use.
- **Service**: starts `darvazehd.exe` (next to `Darvazeh.exe`) hidden, restarts it if it stops, and stops it
  on quit. Every control goes through the [local API](../../docs/api.md). On start it runs
  `darvazehd pac install` (per-user Windows proxy setting, no administrator rights); darvazehd itself keeps
  `user.js` in every Firefox profile up to date.
- **Open at login** through `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` with `--background` (tray
  only). Starting Darvazeh again while it runs opens the flyout.
- **Uninstall** (`Darvazeh.exe --uninstall`, run by the uninstaller) restores the previous proxy setting,
  cleans Firefox and removes the login entry.

Files: `%LOCALAPPDATA%\Programs\Darvazeh` (program), `%LOCALAPPDATA%\Darvazeh` (app settings and log),
`%APPDATA%\Darvazeh` (service settings, server lists and log).

## Build

On Windows with the .NET 10 SDK, Go and [Inno Setup 6](https://jrsoftware.org/isinfo.php):

```powershell
cd apps/windows
dotnet test tests/Darvazeh.Tests            # the UI-free logic; also runs on Linux and macOS
./build.ps1 -Version 1.2.0                  # dist\x64 and dist\arm64, self-contained
./installer/build.ps1 -Version 1.2.0        # dist\Darvazeh-1.2.0-windows-x64-setup.exe and -arm64-setup.exe
./installer/smoke-test.ps1 -Version 1.2.0   # install, run, screenshot, uninstall (what CI does)
```

Debug from Visual Studio 2022 or later: open `src/Darvazeh/Darvazeh.csproj`, platform x64.

## Code

| Path | Role |
|---|---|
| `src/Darvazeh/Logic/` | API client, the state and words for each status (`Presenter`), formatting, app settings; no UI, tested |
| `src/Darvazeh/Views/TrayController.cs` | tray icon and menu (`H.NotifyIcon.WinUI`) |
| `src/Darvazeh/Views/FlyoutWindow.xaml` | the flyout |
| `src/Darvazeh/Views/SettingsWindow.xaml` | the settings window |
| `src/Darvazeh/Services/` | running darvazehd, the login entry, taskbar theme |
| `src/Darvazeh/App.xaml.cs`, `Program.cs` | single instance, polling `/api/status`, actions |
| `tests/Darvazeh.Tests/` | xunit tests for `Logic/` |
| `installer/` | Inno Setup script (per user), build and smoke-test scripts |

## Next

- [ ] Code signing, then winget and Scoop
- [ ] English UI next to Persian (`.resw` resources)
- [ ] MSIX package with `StartupTask` for the Microsoft Store
