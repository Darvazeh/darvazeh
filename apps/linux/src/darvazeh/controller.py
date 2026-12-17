"""The Darvazeh service: relay + proxy pool + health checks, controlled over a tiny local API.

Runs in the background (systemd user service). The relay listens on
127.0.0.1:<port> all the time; browsers reach it through the PAC file.
Connect/Disconnect only flip `relay.enabled`, so open browsers react at once.
"""
import collections
import concurrent.futures as cf
import json
import threading
import time
from urllib.parse import parse_qs

from . import checker, config, pool, relay, sources, sysproxy

LOW_POOL = 3                 # refresh early when fewer working servers are left ...
EARLY_REFRESH_HOURS = 0.25   # ... but not more often than every 15 minutes


class Controller:
    def __init__(self, on_event=lambda kind, data: None):
        self.on_event = on_event
        self.settings = config.load_settings()
        self.ranges = sources.IranRanges()
        self.pool = pool.Pool()
        self.relay = relay.Relay(self.settings["port"], self._relay_event)
        self.relay.api = self.api
        self.relay.mode = self.settings["mode"]
        self.relay.ranges = self.ranges
        self.relay.iran_domains = self.settings["iran_domains"]
        self.state = "disconnected"          # disconnected | connecting | connected
        self.connected_since = 0
        self.exit_info = {}
        self.progress = None                 # (done, total, message) while busy
        self.updating = False
        self.logs = collections.deque(maxlen=300)
        self.log_seq = 0
        self._stop = threading.Event()
        self._busy = threading.Lock()

    @property
    def connected(self):
        return self.state == "connected"

    # ------------------------------------------------------------ lifecycle
    def start(self):
        self.relay.start()  # OSError if the port is taken (another copy running)
        if sysproxy.install(self.relay.port):
            self.emit("log", "Browsers now use Darvazeh (falls back to direct when it is off).")
        threading.Thread(target=self._background, daemon=True, name="background").start()
        self.emit("log", f"Service ready on 127.0.0.1:{self.relay.port}")
        if self.settings.get("auto_connect"):
            threading.Thread(target=self.connect, daemon=True).start()

    def shutdown(self):
        self._stop.set()
        self.relay.enabled = False
        self.relay.stop()

    # ------------------------------------------------------------ events
    def emit(self, kind, data=None):
        if kind == "log":
            data = config.log(data)
            self.log_seq += 1
            self.logs.append((self.log_seq, data))
        elif kind == "progress":
            self.progress = data
        self.on_event(kind, data)

    def _relay_event(self, kind, data):
        if kind == "switched":
            self.exit_info = dict(self.pool.entries.get(data["proxy"], {}))
            self.emit("log", f"Switched to {data['proxy']} ({data['reason']})")

    # ------------------------------------------------------------ list
    def update_list(self):
        with self._busy:
            self.updating = True
            try:
                self.emit("log", "Updating proxy list ...")
                res = pool.update(self.pool, self.ranges,
                                  lambda d, t, m: self.emit("progress", (d, t, m)), self._stop)
                if res:
                    self.emit("log", f"List updated: {res[1]} working Iranian proxies out of {res[0]} candidates.")
                if self.connected:
                    self._refresh_upstreams()
                return res
            finally:
                self.updating = False
                self.progress = None

    def _refresh_upstreams(self):
        cur = self.relay.current
        urls = [e["url"] for e in self.pool.ranked()]
        if cur in urls:  # keep the current one first, it is working
            urls.remove(cur)
            urls.insert(0, cur)
        if urls:
            self.relay.set_upstreams(urls)

    def _quick_pick(self, n=10):
        """Re-test the best few proxies in parallel and return them fastest-first."""
        top = [e["url"] for e in self.pool.ranked()[:n]]
        if not top:
            return []
        self.emit("progress", (0, len(top), f"Testing the best {len(top)} servers ..."))
        good = []
        with cf.ThreadPoolExecutor(len(top)) as ex:
            futs = {ex.submit(checker.check, u, self.ranges, 8): u for u in top}
            for i, f in enumerate(cf.as_completed(futs), 1):
                u = futs[f]
                info = f.result()
                self.pool.record(u, info)
                if info:
                    good.append((info["latency"], u))
                self.emit("progress", (i, len(top), f"Tested {i}/{len(top)} - working: {len(good)}"))
        self.pool.save()
        return [u for _, u in sorted(good)]

    # ------------------------------------------------------------ connect
    def connect(self):
        if self.state != "disconnected":
            return self.connected
        self.state = "connecting"
        self.emit("state", self.state)
        try:
            ok = self._connect()
        except Exception as e:
            self.emit("log", f"Connect failed: {e!r}")
            ok = False
        self.progress = None
        if not ok:
            self.relay.enabled = False
            self.state = "disconnected"
        self.emit("state", self.state)
        return ok

    def _connect(self):
        if self.pool.age_hours() > self.settings["auto_update_hours"] or not self.pool.ranked():
            self.update_list()
            best = [e["url"] for e in self.pool.ranked()]  # all just tested
        else:
            best = self._quick_pick(15)
        if not best:
            self.emit("log", "None of the saved servers answered - updating the list ...")
            self.update_list()
            best = self._quick_pick()
        if not best:
            self.emit("log", "No working Iranian server right now. Try again in a while.")
            return False
        if self.state != "connecting":  # cancelled
            return False
        rest = [e["url"] for e in self.pool.ranked() if e["url"] not in best]
        self.relay.set_upstreams(best + rest)
        self.relay.enabled = True
        # end-to-end test through the relay (digikala/aparat are always proxied)
        local = f"http://127.0.0.1:{self.relay.port}"
        self.emit("progress", (0, 0, "Checking the connection ..."))
        for attempt in range(4):
            site = checker.IRAN_SITES[attempt % len(checker.IRAN_SITES)]
            _, code, _ = checker.curl(local, site, 25)
            if 200 <= code < 400:
                break
        else:
            self.emit("log", "Servers answered but the connection test failed. Try again.")
            return False
        if self.state != "connecting":  # disconnect pressed meanwhile
            return False
        self.exit_info = dict(self.pool.entries.get(self.relay.current, {}))
        self._check_exit_ip()
        self.state = "connected"
        self.connected_since = time.time()
        self.relay.drop_all()
        self.emit("log", f"Connected via {self.relay.current} (mode: {self.relay.mode})")
        return True

    def _check_exit_ip(self):
        # ip-api.com is not in Iranian ranges, so force it through the tunnel with the proxy URL
        text, code, _ = checker.curl(self.relay.current, checker.IP_CHECK_URL, 10, body=True)
        if code == 200:
            try:
                info = json.loads(text)
                if info.get("status") == "success":
                    self.exit_info = dict(self.exit_info, exit_ip=info.get("query"),
                                          city=info.get("city"), isp=info.get("isp"),
                                          country=info.get("countryCode"))
            except ValueError:
                pass

    def disconnect(self):
        was = self.state
        self.relay.enabled = False
        self.relay.drop_all()
        self.state = "disconnected"
        self.exit_info = {}
        self.connected_since = 0
        if was != "disconnected":
            self.emit("log", "Disconnected. Your normal connection is in use.")
        self.emit("state", self.state)

    def use_proxy(self, url):
        """Manually pick a server from the list."""
        if not self.connected:
            return
        urls = [url] + [u for u in self.relay.upstreams if u != url]
        self.relay.set_upstreams(urls)
        self.exit_info = dict(self.pool.entries.get(url, {}))
        self.emit("log", f"Now using {url}")

    def set_mode(self, mode):
        if mode not in ("all", "iran"):
            return
        self.settings["mode"] = mode
        config.save_settings(self.settings)
        self.relay.mode = mode
        self.relay.drop_all()
        self.emit("log", "Mode: " + ("all traffic through Iran" if mode == "all" else "only Iranian sites through Iran"))

    def set_auto_connect(self, on):
        self.settings["auto_connect"] = bool(on)
        config.save_settings(self.settings)

    # ------------------------------------------------------------ API
    def status(self):
        r = self.relay
        return {
            "state": self.state,
            "mode": r.mode,
            "auto_connect": self.settings.get("auto_connect", False),
            "since": self.connected_since,
            "current": r.current if self.connected else None,
            "exit": {k: self.exit_info.get(k) for k in ("exit_ip", "city", "isp", "latency")} if self.connected else {},
            "bytes_up": r.bytes_up, "bytes_down": r.bytes_down, "connections": r.connections,
            "progress": self.progress,
            "updating": self.updating,
            "pool_age_hours": self.pool.age_hours(),
            "servers": [{k: e.get(k) for k in ("url", "city", "isp", "latency")} for e in self.pool.ranked()],
            "stale_browsers": sysproxy.stale_browsers(),
            "log_seq": self.log_seq,
        }

    def api(self, method, path, query):
        q = {k: v[0] for k, v in parse_qs(query).items()}
        bg = lambda fn, *a: threading.Thread(target=fn, args=a, daemon=True).start()  # noqa: E731
        if path == "/api/status":
            res = self.status()
        elif path == "/api/log":
            since = int(q.get("since", 0))
            res = [line for seq, line in list(self.logs) if seq > since]
        elif method != "POST":
            return 405, "text/plain", b"POST only"
        elif path == "/api/connect":
            if self.state == "disconnected":
                bg(self.connect)
            res = {"ok": True}
        elif path == "/api/disconnect":
            self.disconnect()
            res = {"ok": True}
        elif path == "/api/mode":
            self.set_mode(q.get("v"))
            res = {"ok": True}
        elif path == "/api/auto_connect":
            self.set_auto_connect(q.get("v") == "1")
            res = {"ok": True}
        elif path == "/api/use":
            self.use_proxy(q.get("url", ""))
            res = {"ok": True}
        elif path == "/api/update":
            if not self.updating and not self._busy.locked():
                bg(self.update_list)
            res = {"ok": True}
        elif path == "/api/add":
            u = sources.add_custom(q.get("url", ""))
            if u:
                self.emit("log", f"Added {u}. It will be tested on the next list update.")
            res = {"ok": bool(u)}
        elif path == "/api/restart_browser":
            name = q.get("name")
            if name in sysproxy.BROWSERS:
                bg(sysproxy.restart_browser, name)
                self.emit("log", f"Restarting {name} ...")
            res = {"ok": True}
        else:
            return 404, "text/plain", b"unknown"
        return 200, "application/json", json.dumps(res).encode()

    # ------------------------------------------------------------ background
    def _background(self):
        """Health-check the current server and refresh the list on schedule."""
        last_health = time.time()
        while not self._stop.wait(5):
            try:
                if self.connected and time.time() - last_health > self.settings["health_check_seconds"]:
                    last_health = time.time()
                    cur = self.relay.current
                    info = checker.check(cur, self.ranges, 10) if cur else None
                    if not info and self.connected and self.relay.current == cur:
                        self.relay.rotate("health check failed", failed=cur)
                    elif info:
                        self.pool.record(cur, info)
                # refresh on schedule, or early when most servers have died
                low = len(self.pool.ranked()) < LOW_POOL and self.pool.age_hours() > EARLY_REFRESH_HOURS
                if ((self.pool.age_hours() > self.settings["auto_update_hours"] or low)
                        and not self._busy.locked() and self.pool.last_update):
                    if low:
                        self.emit("log", f"Fewer than {LOW_POOL} working servers left - refreshing the list early.")
                    self.update_list()
            except Exception as e:
                self.emit("log", f"Background task failed: {e!r}")
