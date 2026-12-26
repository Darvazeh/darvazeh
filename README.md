# Checked Iranian proxies

Written every 30 minutes by the [Proxy list](../../actions/workflows/proxy-list.yml) workflow
(`core/cmd/proxyscan`). Each server opened an Iranian site and its traffic left from Iran.

- `checked.json`: working servers, best first, with latency, speed and uptime (see `docs/proxy-list.md` on main)
- `checked.txt`: the same servers, one per line
- `history.json`: per-server results of the last 48 runs
- `ios/`: Shadowrocket config and subscription for iPhone (see `docs/ios.md` on main)

Latency and speed are measured from GitHub's runners, outside Iran: use them to compare servers.
This branch is rewritten on every run; do not branch from it.
