<p align="center">
  <b>English</b> · <a href="README.fa.md">فارسی</a>
</p>

<p align="center">
  <img src="assets/social-preview.png" alt="Darvazeh: Iranian IP for your browser, from anywhere" width="720">
</p>

<h1 align="center">Darvazeh: Iranian IP for your browser, from anywhere</h1>

<p align="center">
  <b>Open Iran-only websites from abroad with one click.</b><br>
  Government portals, insurance, universities, streaming and shops that answer
  <i>"403 – access denied from your geographic location"</i> outside Iran.
</p>

<p align="center">
  <a href="https://github.com/darvazeh/darvazeh/actions/workflows/ci.yml"><img src="https://github.com/darvazeh/darvazeh/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green" alt="MIT license"></a>
  <a href="https://github.com/darvazeh/darvazeh/releases/latest"><img src="https://img.shields.io/github/v/release/darvazeh/darvazeh?label=download" alt="Latest release"></a>
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux%20%7C%20Steam%20Deck-1a9e9a" alt="Windows, macOS, Linux and Steam Deck">
  <img src="https://img.shields.io/badge/admin-not%20needed-success" alt="No admin rights needed">
</p>

---

*Darvazeh* (دروازه) means **gate** in Persian. Many Iranian websites block visitors whose IP address is outside Iran. Darvazeh gives your browser an **Iranian IP address** for those sites, so Iranians abroad (and anyone else) can reach them. Everything else keeps using your normal, fast connection.

<table align="center">
  <tr>
    <td align="center"><img src="docs/images/windows-flyout.png" alt="Darvazeh on Windows: tray flyout with the gate switch" width="300"><br><sub>Windows: tray flyout</sub></td>
    <td align="center"><img src="docs/images/linux-ui-firouzeh.png" alt="Darvazeh on Linux: big state word and the gate switch" width="300"><br><sub>Linux and Steam Deck</sub></td>
  </tr>
</table>

## Features

- **One button.** Press connect and Iranian sites open, even in a browser that is **already open**. No restart.
- **Only Iranian sites go through Iran** (default). `.ir` domains and any site whose server is in Iran use the Iranian IP. Google, YouTube and everything else stay direct and fast. An *all traffic* mode is one click away.
- **Finds working Iranian servers by itself.** It downloads public proxy lists, keeps only Iranian IPs, and checks that each server really opens an Iranian site and really exits from Iran. It refreshes every 6 hours, health-checks every minute, and switches automatically when a server dies.
- **Never breaks your internet.** If Darvazeh is stopped, browsers silently fall back to a direct connection.
- **Bring your own server.** Add your own Iranian VPS (or an SSH tunnel) for a private, stable connection. [How to](docs/own-server.md)
- **Native on every desktop.** A tray app on Windows (WinUI 3), a menu bar app on macOS (SwiftUI) and a GTK app on Linux and the Steam Deck, all on the same background service.
- **No admin rights on Windows and Linux.** Everything installs for your user only; one click or one command removes everything and restores your proxy settings. macOS asks for the administrator password once, to set the proxy.
- Chrome, Edge, Safari, Firefox (including Flatpak) and KDE apps.
- Persian interface, right to left, command line included.

## Install

Downloads are on the [latest release](https://github.com/darvazeh/darvazeh/releases/latest) page.

### Windows 10 and 11

1. Download [`Darvazeh-windows-x64-setup.exe`](https://github.com/darvazeh/darvazeh/releases/latest/download/Darvazeh-windows-x64-setup.exe) (or [`arm64`](https://github.com/darvazeh/darvazeh/releases/latest/download/Darvazeh-windows-arm64-setup.exe) for Windows on ARM).
2. Run it. It installs for your user only, so no administrator password is needed.
3. Darvazeh starts in the notification area next to the clock. Click the gate icon and flip the switch.

The installer is not code-signed yet, so SmartScreen may say "Windows protected your PC": choose
**More info → Run anyway**. Uninstall from *Settings → Apps*; it restores your proxy settings.
A portable `.zip` is on the release page too.

### macOS 13 or later

1. Download [`Darvazeh-macos.dmg`](https://github.com/darvazeh/darvazeh/releases/latest/download/Darvazeh-macos.dmg) (works on Apple silicon and Intel) and drag Darvazeh to Applications.
2. The app is not notarized yet: the first time, right-click it and choose **Open**, or allow it in
   *System Settings → Privacy & Security → Open Anyway*.
3. Darvazeh lives in the menu bar. The first run explains why macOS asks for the administrator password once.

### iPhone and iPad

No app yet: use **Shadowrocket** with our ready-made config, rebuilt every 30 minutes from servers that work. Scan one QR code: [docs/ios.md](docs/ios.md).

### Linux and Steam Deck

Requirements: Python 3.10+, `curl` and GTK 4 for Python (preinstalled on SteamOS, Fedora and most KDE/GNOME desktops).

```bash
git clone https://github.com/darvazeh/darvazeh.git
cd darvazeh
./scripts/install.sh
```

Then open **Darvazeh** from the app menu (or run `darvazeh`). A browser that was open *before the first install* needs one restart; the app shows a button for it.

Uninstall (also restores your previous browser proxy settings):

```bash
./scripts/uninstall.sh
```

## Usage

| | |
|---|---|
| Connect / disconnect | the gate switch (also in the tray or menu bar menu), or `darvazeh connect` / `darvazeh disconnect` on Linux |
| Choose a server | the server list, or *Settings → Servers* |
| Add your own server | *Settings → Servers → add* (`socks5://…` or `http://…`) |
| Start connected after boot | *Settings → Connect automatically* |
| Logs | *Settings → Advanced*; on Linux also `darvazeh status` and `~/.local/share/darvazeh/darvazeh.log` |

Closing the window does **not** disconnect. The service keeps running in the background until you flip the switch again.

## ⚠️ Safety

By default Darvazeh uses **free public proxies**. Their operators can see which websites you visit. HTTPS keeps page contents encrypted, but **do not use them for banking, passwords or personal documents**. For that, [use your own server](docs/own-server.md). See [SECURITY.md](SECURITY.md).

## How it works

Browsers get a PAC file once: *use 127.0.0.1:8899, and if it doesn't answer go direct*. An always-on relay (a `systemd --user` service on Linux, a per-user background process on Windows, a LaunchAgent on macOS) decides per site whether to use an Iranian server. Connect only flips a switch and resets open connections, so open browsers react instantly. Details and the reasoning: [docs/how-it-works.md](docs/how-it-works.md).

## FAQ

**Is this a VPN?** Not a kernel VPN. It works for browsers and apps that follow the desktop proxy setting, which covers almost all websites. Games and apps that ignore proxies are not affected.

**Does it unblock sites *inside* Iran?** No, it does the opposite. Darvazeh is for reaching Iranian websites from **outside** Iran.

**A site still says "access denied".** Switch to *all traffic* mode, or pick another server. If it still fails, [report the site](https://github.com/darvazeh/darvazeh/issues/new?template=site_not_working.yml).

**Windows / macOS / iPhone / Android?** Windows and macOS are here (see [Install](#install)). On iPhone, use Shadowrocket with our config ([docs/ios.md](docs/ios.md)). Native iPhone and Android apps are in progress on the same Go core ([`core/`](core)); see [apps](apps) for the status of each. Contributions are welcome.

## Contributing

Site reports, testing on other desktops and translations are the most helpful right now. See [CONTRIBUTING.md](CONTRIBUTING.md).

If Darvazeh helped you, **give it a ⭐**. It helps other Iranians abroad find it.

## License

[MIT](LICENSE). Not affiliated with any Iranian website or organization mentioned here.

<!--
Keywords: Iranian IP, Iran IP address, Iran VPN, Iran proxy, access Iranian websites from abroad,
open .ir sites outside Iran, geo-restricted Iranian websites, 403 access denied geographic restriction,
Iranians abroad, Iranian diaspora, Steam Deck VPN, Linux Iran proxy, Windows Iran IP, Mac Iran IP, ArvanCloud geo block,
آی‌پی ایران، وی‌پی‌ان ایران، فیلترشکن معکوس، دسترسی به سایت‌های ایرانی از خارج، عدم دسترسی از محدوده جغرافیایی
-->
