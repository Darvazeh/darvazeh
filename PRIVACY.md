# Privacy

**Darvazeh collects nothing.** There is no account, no analytics, no telemetry and no Darvazeh server.

What the app does over the network, all from your own device:

| Request | Why |
|---|---|
| Public proxy lists (GitHub-hosted lists and similar, see `sources.json`) | to find Iranian servers |
| ipdeny.com Iranian IP blocks | to know which IPs are in Iran |
| digikala.com / aparat.com through each candidate server | to check the server really opens Iranian sites |
| ip-api.com through the chosen server | to show you the city and provider you exit from |
| Your browsing to Iranian sites | through the chosen Iranian server; everything else goes direct (default mode) |

What stays on your device: settings, the tested server list and a log, in `~/.local/share/darvazeh/`
(Linux). Uninstalling with `--purge` deletes them.

**The free public servers are run by strangers.** They can see which websites you visit through them.
HTTPS keeps page contents encrypted, but do not use them for banking, passwords or personal documents.
For those, [use your own server](docs/own-server.md). See also [SECURITY.md](SECURITY.md).
