# Darvazeh for macOS

A menu bar app (SwiftUI) on top of `darvazehd` from [core](../../core). It follows the macOS part of
[docs/design.md](../../docs/design.md).

- **Menu bar.** A template shield icon (off, connecting, connected, service down) with an optional speed
  next to it. Click it for the panel: connect switch, mode, where you exit from (city, IP, latency, traffic,
  time), server menu, Settings (⌘,) and Quit (⌘Q).
- **Settings.** General (mode, connect automatically, open at login, notifications, speed in the menu bar,
  language), Servers (list, pick one, add your own, refresh), Advanced (system proxy setting, background
  service, log, uninstall), About.
- **Persian first.** Persian is the default language, right to left; English is one click away in Settings.
- **Background service.** The app installs `darvazehd` (inside the app bundle) as a LaunchAgent for the
  current user, so browsers keep working when the menu bar icon is closed. Quitting asks whether to stop it.
- **One-time setup.** The first-run screen explains what happens, then `darvazehd pac install` points every
  enabled network service at the PAC file. macOS asks for an administrator password once. Firefox gets
  `user.js` in every profile on each service start. Settings › Advanced › Uninstall puts everything back.

Files live in `~/Library/Application Support/Darvazeh` (same names as on Linux).

## Build

Needs macOS 13 or later, Xcode 15 or later and Go.

```bash
apps/macos/scripts/build.sh          # build/Darvazeh.app and build/Darvazeh-<version>.dmg (universal)
cd apps/macos && swift test          # unit tests
```

CI builds the `.dmg` for every pull request (artifact "Darvazeh-macOS") and attaches it to each release.

## Install a build

Releases are not notarized yet (that needs an Apple Developer ID), so the first time macOS says it cannot
check the app. Open the `.dmg`, drag Darvazeh to Applications, then either right-click it and choose
**Open**, or allow it in System Settings › Privacy & Security › **Open Anyway**.

## Still to do

- [ ] Developer ID signing and notarization (`SIGN_IDENTITY` and `NOTARY_PROFILE` in `scripts/build.sh` are ready)
- [ ] Homebrew cask
- [ ] Detect browsers that were open before the first setup (`stale_browsers`), like the Linux app
