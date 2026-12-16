# Roadmap

What is planned, in order. Each step has a [milestone](https://github.com/darvazeh/darvazeh/milestones);
pick an issue there if you want to help. Dates are not promised: Darvazeh is built by volunteers.

| # | Step | What "done" means |
|---|---|---|
| 1 | **Public launch (Linux)** | Repository public, first release with install files, landing page, demo GIF |
| 2 | **Go core** | `core/` reaches parity with the Python service (lists, tests, relay, health checks); the Linux window runs on `darvazehd` unchanged |
| 3 | **Windows** | Tray app on top of `darvazehd`, PAC installed in Windows settings and Firefox, signed installer, winget and Scoop |
| 4 | **macOS** | Menu bar app, PAC in network settings, signed and notarized `.dmg`, Homebrew tap |
| 5 | **Android** | `VpnService` that routes only Iranian IP ranges, F-Droid and GitHub releases first |
| 6 | **iPhone** | Network Extension packet tunnel; needs an Apple developer account registered as an organization |

Always ongoing: keeping the server lists healthy, site reports ("this site still says access denied"),
translations, and making "use your own server" easier, because free public proxies are not safe for
banking or passwords (see [SECURITY.md](SECURITY.md)).
