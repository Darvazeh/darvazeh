# Darvazeh for Windows (planned)

A small tray app on top of `darvazehd` from [core](../../core). Tracked in the "Windows" milestone.

- [ ] Run `darvazehd` at login for the current user (Startup entry, no administrator rights)
- [x] Install the PAC in Windows proxy settings (`core/sysproxy/windows.go`)
- [ ] Tell running browsers the setting changed (`InternetSetOption` refresh)
- [ ] Firefox: `user.js` in every profile, ported from `apps/linux/src/darvazeh/sysproxy.py`
- [ ] Tray icon: connect/disconnect, mode, server list, through the [local API](../../docs/api.md), following [docs/design.md](../../docs/design.md)
- [ ] Signed installer (`.msi`), then winget and Scoop
