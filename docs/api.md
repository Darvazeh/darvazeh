# Local API

Every Darvazeh app is split in two: a **service** that does the work (finds servers, runs the relay) and a
**UI** (window, tray icon, command line) that only talks to the service over this API. The Python service in
`apps/linux` and the Go core in `core/` serve the same API, so a UI works with either.

- Address: `http://127.0.0.1:<port>`, port `8899` by default (`port` in `settings.json`).
- The same port is the HTTP proxy that browsers use, so clients must **not** send API calls through a proxy.
- Every `/api/` request must carry the header `X-Darvazeh: 1`. A custom header forces a CORS preflight,
  so web pages cannot drive the API. Without it the answer is `403`.
- Reads are `GET`, changes are `POST` with parameters in the query string and an empty body.
  A `POST`-only path called with `GET` answers `405`. An unknown path answers `404`.
- Answers are JSON. Changes answer `{"ok": true}` at once; long work (connecting, refreshing the list)
  runs in the background and shows up in `/api/status`.

## Endpoints

| Method | Path | Parameters | What it does |
|---|---|---|---|
| GET | `/proxy.pac` | | The PAC file browsers use: `PROXY 127.0.0.1:<port>; DIRECT` for everything except local hosts. No header needed. |
| GET | `/api/status` | | Full state, see below |
| GET | `/api/log` | `since` = last `log_seq` seen | Log lines newer than `since`, as a list of strings |
| POST | `/api/connect` | | Start connecting (no-op unless `disconnected`) |
| POST | `/api/disconnect` | | Disconnect and drop open tunnels |
| POST | `/api/mode` | `v` = `iran` or `all` | `iran`: only Iranian sites go through Iran. `all`: everything does |
| POST | `/api/auto_connect` | `v` = `1` or `0` | Connect when the service starts |
| POST | `/api/use` | `url` = a server from `servers` | Use this server first (only while connected) |
| POST | `/api/update` | | Download and test the server lists again |
| POST | `/api/add` | `url` = `socks5://…`, `socks4://…` or `http://…` | Add your own server; `ok` is `false` if the URL is invalid |
| POST | `/api/restart_browser` | `name` = a name from `stale_browsers` | Restart a browser that started before the PAC was installed (desktop only) |

## `/api/status`

```json
{
  "state": "connected",
  "mode": "iran",
  "auto_connect": false,
  "since": 1765878000.0,
  "current": "socks5://1.2.3.4:1080",
  "exit": {"exit_ip": "1.2.3.4", "city": "Tehran", "isp": "…", "latency": 0.41},
  "bytes_up": 10240, "bytes_down": 524288, "connections": 3,
  "progress": [12, 40, "Testing servers"],
  "updating": false,
  "pool_age_hours": 1.5,
  "servers": [{"url": "socks5://1.2.3.4:1080", "city": "Tehran", "isp": "…", "latency": 0.41}],
  "stale_browsers": ["firefox"],
  "log_seq": 57
}
```

| Field | Meaning |
|---|---|
| `state` | `disconnected`, `connecting` or `connected` |
| `since` | Unix time the connection started, `0` when not connected |
| `current` | Server in use, `null` when not connected |
| `exit` | Where traffic leaves Iran; empty when not connected |
| `progress` | `[done, total, message]` while connecting or updating, else `null` |
| `servers` | Working servers, best first |
| `stale_browsers` | Browsers that need one restart to pick up the PAC (desktop only, else `[]`) |
| `log_seq` | Number of the newest log line; pass it to `/api/log?since=` |

Changing this API means changing every app. Add fields rather than renaming or removing them.
