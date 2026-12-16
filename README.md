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
  <img src="https://img.shields.io/badge/platform-Linux%20%7C%20Steam%20Deck-blue" alt="Linux and Steam Deck">
  <img src="https://img.shields.io/badge/python-3.10%2B-blue" alt="Python 3.10+">
  <img src="https://img.shields.io/badge/root-not%20needed-success" alt="No root needed">
</p>

---

*Darvazeh* (دروازه) means **gate** in Persian. Many Iranian websites block visitors whose IP address is outside Iran. Darvazeh gives your browser an **Iranian IP address** for those sites, so Iranians abroad (and anyone else) can reach them. Everything else keeps using your normal, fast connection.

<p align="center">
  <img src="assets/screenshot.png" alt="Darvazeh window: connected, Tehran" width="360">
</p>

## Features

- **One button.** Press connect and Iranian sites open, even in a browser that is **already open**. No restart.
- **Only Iranian sites go through Iran** (default). `.ir` domains and any site whose server is in Iran use the Iranian IP. Google, YouTube and everything else stay direct and fast. An *all traffic* mode is one click away.
- **Finds working Iranian servers by itself.** It downloads public proxy lists, keeps only Iranian IPs, and checks that each server really opens an Iranian site and really exits from Iran. It refreshes every 6 hours, health-checks every minute, and switches automatically when a server dies.
- **Never breaks your internet.** If Darvazeh is stopped, browsers silently fall back to a direct connection.
- **Bring your own server.** Add your own Iranian VPS (or an SSH tunnel) for a private, stable connection. [How to](docs/own-server.md)
- **No root, no dependencies.** Python standard library + GTK 4, installed in your home folder. One command to remove everything.
- Chrome, Firefox (including Flatpak) and KDE apps. Made on and for the **Steam Deck**.
- Persian interface, command line included.

## Install

Requirements: Linux with Python 3.10+, `curl` and GTK 4 for Python (preinstalled on SteamOS, Fedora and most KDE/GNOME desktops).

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
| Connect / disconnect | the big round button, or `darvazeh connect` / `darvazeh disconnect` |
| Choose a server | *Servers → show* and click one |
| Add your own server | *Servers → add* (`socks5://…` or `http://…`) |
| Start connected after boot | the *auto-connect* switch |
| Status / logs | `darvazeh status`, `~/.local/share/darvazeh/darvazeh.log` |

Closing the window does **not** disconnect. The relay keeps running in the background until you press the button again.

## ⚠️ Safety

By default Darvazeh uses **free public proxies**. Their operators can see which websites you visit. HTTPS keeps page contents encrypted, but **do not use them for banking, passwords or personal documents**. For that, [use your own server](docs/own-server.md). See [SECURITY.md](SECURITY.md).

## How it works

Browsers get a PAC file once: *use 127.0.0.1:8899, and if it doesn't answer go direct*. An always-on relay (a `systemd --user` service) decides per site whether to use an Iranian server. Connect only flips a switch and resets open connections, so open browsers react instantly. Details and the reasoning: [docs/how-it-works.md](docs/how-it-works.md).

## FAQ

**Is this a VPN?** Not a kernel VPN. It works for browsers and apps that follow the desktop proxy setting, which covers almost all websites. Games and apps that ignore proxies are not affected.

**Does it unblock sites *inside* Iran?** No, it does the opposite. Darvazeh is for reaching Iranian websites from **outside** Iran.

**A site still says "access denied".** Switch to *all traffic* mode, or pick another server. If it still fails, [report the site](https://github.com/darvazeh/darvazeh/issues/new?template=site_not_working.yml).

**Windows / macOS / iPhone / Android?** In progress. A shared core in Go ([`core/`](core)) will power every platform; see [apps](apps) for the status of each. Contributions are welcome.

## Contributing

Site reports, testing on other desktops and translations are the most helpful right now. See [CONTRIBUTING.md](CONTRIBUTING.md).

If Darvazeh helped you, **give it a ⭐**. It helps other Iranians abroad find it.

## License

[MIT](LICENSE). Not affiliated with any Iranian website or organization mentioned here.

<!--
Keywords: Iranian IP, Iran IP address, Iran VPN, Iran proxy, access Iranian websites from abroad,
open .ir sites outside Iran, geo-restricted Iranian websites, 403 access denied geographic restriction,
Iranians abroad, Iranian diaspora, Steam Deck VPN, Linux Iran proxy, ArvanCloud geo block,
آی‌پی ایران، وی‌پی‌ان ایران، فیلترشکن معکوس، دسترسی به سایت‌های ایرانی از خارج، عدم دسترسی از محدوده جغرافیایی
-->
