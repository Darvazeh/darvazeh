# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [1.3.0](https://github.com/Darvazeh/darvazeh/compare/v1.2.0...v1.3.0) (2026-12-20)


### Features

* **core:** pre-tested proxy list from a scheduled job for fast connect ([#38](https://github.com/Darvazeh/darvazeh/issues/38)) ([9bead9c](https://github.com/Darvazeh/darvazeh/commit/9bead9ccf21b1690cf1267f9834c07b5ec5f8e67))
* **ios:** Shadowrocket config, subscription and QR codes from the checked list ([#41](https://github.com/Darvazeh/darvazeh/issues/41)) ([b5638c2](https://github.com/Darvazeh/darvazeh/commit/b5638c23cb14003c12d28e23ab0c6807d9e0b409))

## [1.2.0](https://github.com/Darvazeh/darvazeh/compare/v1.1.0...v1.2.0) (2026-12-16)


### Features

* **core:** Firefox user.js on every desktop and instant Windows proxy refresh ([#25](https://github.com/Darvazeh/darvazeh/issues/25)) ([077a96f](https://github.com/Darvazeh/darvazeh/commit/077a96fe1a47d5aa7911723692c97885abec40e5))
* **core:** port the connection engine to Go ([#28](https://github.com/Darvazeh/darvazeh/issues/28)) ([765cf31](https://github.com/Darvazeh/darvazeh/commit/765cf31024383d7b9ef07c76e6f7448627c4947c))
* **linux:** compact libadwaita window with a preferences window ([#32](https://github.com/Darvazeh/darvazeh/issues/32)) ([fcbe8b3](https://github.com/Darvazeh/darvazeh/commit/fcbe8b3af7e87ac3778efa76a0a9bdbda0e099b0))
* **linux:** Firouzeh brand with a gate switch ([#33](https://github.com/Darvazeh/darvazeh/issues/33)) ([5b13c38](https://github.com/Darvazeh/darvazeh/commit/5b13c3822da32372f4d694bad4619afed00a99ac))
* **linux:** polish window UI/UX and add design guidelines ([#29](https://github.com/Darvazeh/darvazeh/issues/29)) ([dd5ae88](https://github.com/Darvazeh/darvazeh/commit/dd5ae889fe5fe8c76c085f16b74469cc420aecbb))
* **macos:** menu bar app on top of darvazehd ([#31](https://github.com/Darvazeh/darvazeh/issues/31)) ([1090402](https://github.com/Darvazeh/darvazeh/commit/10904026e24a3907600981c87c90333136d6e4c1))
* **windows:** native WinUI 3 tray app with the Firouzeh gate switch ([#30](https://github.com/Darvazeh/darvazeh/issues/30)) ([4ee1cce](https://github.com/Darvazeh/darvazeh/commit/4ee1cce54593b9287690979d7c83390dfea80965))

## [1.1.0](https://github.com/Darvazeh/darvazeh/compare/v1.0.0...v1.1.0) (2026-12-16)


### Features

* monorepo layout, shared Go core, release conventions and platform groundwork ([#3](https://github.com/Darvazeh/darvazeh/issues/3)) ([c327f84](https://github.com/Darvazeh/darvazeh/commit/c327f84a837722a9be3f758bc80e44c3c9d37010))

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
