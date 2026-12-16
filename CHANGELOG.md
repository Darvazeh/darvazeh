# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [1.0.0] - 2026-12-16

First public release (previously a private tool called *IranConnect*).

### Added
- Always-on background relay (systemd user service) and a PAC file for browsers. **Browsers that are already open switch to the Iranian IP the moment you press Connect**, with no restart.
- Firefox support through `user.js` (flatpak Firefox ignores the desktop proxy setting).
- "Only Iranian sites" mode (default): `.ir` domains, a short domain list, and any site whose server is in Iran go through Iran; everything else stays direct and fast.
- New GTK 4 window in Persian (right-to-left): connect button, location card, server list, auto-connect, log.
- One-click restart for a browser that was open before the first install.
- Automatic migration from IranConnect (settings, tested server list, service).
- Early list refresh when fewer than 3 working servers are left (instead of waiting up to 6 hours).

### Fixed
- Connect turned green but sites still opened with the foreign IP: Chrome (flatpak) never re-read the proxy setting, Firefox ignored it, and open connections were reused.
