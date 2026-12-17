# The checked proxy list

Connecting used to take minutes on a fresh install or after the saved list got old: the app downloaded nine
public lists, kept the Iranian addresses (often a thousand or more) and tested every one, and most free
proxies are dead, so most tests waited for a timeout.

Now a GitHub Actions job does that work every 30 minutes and publishes the result, and apps start from it.

## How it works

```
every 30 min   .github/workflows/proxy-list.yml
               └ core/cmd/proxyscan
                 1. pool.UpdateFull: download every list in sources.json, keep Iranian IPs,
                    test each one exactly like an app does (opens digikala/aparat, exit IP in Iran)
                 2. scan.Measure each working server: latency (median of 3) and download speed
                 3. add the run to history.json (last 48 runs = one day) and compute uptime
                 4. rank by score and push checked.json, checked.txt, history.json and the
                    Shadowrocket files ios/iran.conf, ios/all.conf, ios/subscription.txt
                    (docs/ios.md) to the proxy-list branch (one commit, force-pushed)

on connect     apps (core/pool UpdateQuick, apps/linux pool.update_quick)
               1. download checked.json (a few KB)
               2. test its best 60, plus your own servers and the ones that worked last time
               3. use the working ones, fastest from where the user is first
               falls back to the old full update if the list is missing, older than 12 hours,
               or none of it works from where the user is
```

`https://raw.githubusercontent.com/darvazeh/darvazeh/proxy-list/checked.json`:

```json
{
 "version": 1,
 "updated": 1765930000,
 "tested": 1450,
 "proxies": [
  {"url": "socks5://1.2.3.4:1080", "exit_ip": "1.2.3.4", "city": "Tehran", "isp": "…",
   "latency": 0.41, "speed_kbps": 820, "uptime": 0.96, "checks": 48, "score": 0.912}
 ]
}
```

| Field | Meaning |
|---|---|
| `latency` | Seconds to the first byte of an Iranian site through the server, median of 3 |
| `speed_kbps` | Kilobytes per second downloading an Iranian page (up to 2 MB, 10 s), `0` if unknown |
| `uptime`, `checks` | Share of the last `checks` runs (up to 48, one day) in which the server worked |
| `score` | 0 to 1: 60% uptime, 25% latency, 15% speed. Few checks pull uptime towards 50%, so a server that worked once does not beat one that worked all day |

## Limits worth knowing

- **The runner is not in Iran or near the user.** GitHub-hosted runners run in Azure data centres outside Iran. Latency
  and speed from there are not what a user in Europe sees; they are good for comparing servers with each other.
  That is why apps still test the best few themselves and sort by their own latency.
- **Schedules are best effort.** GitHub runs scheduled workflows at most every 5 minutes, delays them under load
  (worst at the top of the hour, hence `:17` and `:47`) and sometimes skips one. The list is used for up to
  12 hours, so a late or skipped run does not matter.
- **Inactivity.** GitHub disables scheduled workflows in a public repository after 60 days without activity.
  The job pushes to the `proxy-list` branch every run, which should count as activity; if the job ever stops,
  apps fall back to the full update on their own after 12 hours, and "Run workflow" on the Actions tab restarts it.
- **Cost.** Standard GitHub-hosted runners are free for public repositories. One run takes a few minutes.
- **Terms.** GitHub's Actions terms ask that Actions be used for the project itself and not put a burden on
  GitHub out of proportion to the benefit. This job tests the servers the app itself uses, every 30 minutes,
  much like several public proxy-list projects do. If GitHub ever objects, `proxyscan` runs unchanged on any
  small server (`go run ./cmd/proxyscan -out DIR` from cron) or as a self-hosted runner.

## Running it yourself

```bash
cd core
go run ./cmd/proxyscan -out /tmp/list   # keeps /tmp/list/history.json between runs
```

To turn the checked list off in an app, set `sources.CheckedURL` (Go) or `sources.CHECKED_URL` (Python) to `""`.
