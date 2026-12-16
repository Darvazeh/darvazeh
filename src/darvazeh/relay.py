"""Local relay: a small HTTP proxy on 127.0.0.1 that the whole system points to.

Every connection is forwarded through the current Iranian proxy (HTTP, SOCKS4
or SOCKS5). If that proxy dies, the relay switches to the next one on its own,
so the system settings never have to change while you are connected.

In "iran" mode only Iranian destinations use the proxy (.ir domains, the
domain list in settings, or hosts whose IP is inside Iranian IP blocks);
everything else connects directly.
"""
import asyncio
import ipaddress
import socket
import struct
import threading
import time
from urllib.parse import urlsplit

CONNECT_TIMEOUT = 12
HANDSHAKE_TIMEOUT = 12
RACE_WIDTH = 6     # how many proxies may be tried for one connection
RACE_DELAY = 2.0   # seconds before starting the next proxy in the race


def pac(port):
    """Browsers always ask the relay; if the relay isn't running they go DIRECT,
    so internet never breaks when Darvazeh is closed."""
    return ("function FindProxyForURL(url, host) {\n"
            "  if (isPlainHostName(host) || host == 'localhost' || shExpMatch(host, '127.*') ||\n"
            "      shExpMatch(host, '10.*') || shExpMatch(host, '192.168.*') || shExpMatch(host, '*.local'))\n"
            "    return 'DIRECT';\n"
            f"  return 'PROXY 127.0.0.1:{port}; DIRECT';\n"
            "}\n")


class ProxyDead(Exception):
    """The upstream proxy itself failed (refused / timeout) -> switch proxy."""


class TargetFailed(Exception):
    """The proxy works but refused this destination -> don't switch."""


async def _read_http_head(reader):
    return await asyncio.wait_for(reader.readuntil(b"\r\n\r\n"), HANDSHAKE_TIMEOUT)


async def connect_via(upstream, host, port):
    scheme, rest = upstream.split("://", 1)
    phost, pport = rest.rsplit(":", 1)
    try:
        r, w = await asyncio.wait_for(asyncio.open_connection(phost, int(pport)), CONNECT_TIMEOUT)
    except (OSError, asyncio.TimeoutError) as e:
        raise ProxyDead(f"cannot reach proxy: {e!r}")
    try:
        if scheme == "http":
            w.write(f"CONNECT {host}:{port} HTTP/1.1\r\nHost: {host}:{port}\r\n\r\n".encode())
            await w.drain()
            try:
                head = await _read_http_head(r)
            except (asyncio.IncompleteReadError, asyncio.TimeoutError, asyncio.LimitOverrunError) as e:
                raise ProxyDead(f"no reply from proxy: {e!r}")
            status = head.split(b" ", 2)[1:2]
            if status != [b"200"]:
                raise TargetFailed(head.split(b"\r\n", 1)[0].decode(errors="replace"))
        elif scheme == "socks5":
            w.write(b"\x05\x01\x00")
            await w.drain()
            try:
                ver, method = await asyncio.wait_for(r.readexactly(2), HANDSHAKE_TIMEOUT)
            except (asyncio.IncompleteReadError, asyncio.TimeoutError) as e:
                raise ProxyDead(f"socks5 greeting failed: {e!r}")
            if ver != 5 or method != 0:
                raise ProxyDead("socks5 proxy wants authentication")
            hb = host.encode("idna")
            w.write(b"\x05\x01\x00\x03" + bytes([len(hb)]) + hb + struct.pack(">H", port))
            await w.drain()
            hdr = await asyncio.wait_for(r.readexactly(4), HANDSHAKE_TIMEOUT)
            if hdr[1] != 0:
                raise TargetFailed(f"socks5 error {hdr[1]}")
            atyp = hdr[3]
            n = 4 if atyp == 1 else 16 if atyp == 4 else (await r.readexactly(1))[0]
            await r.readexactly(n + 2)
        elif scheme == "socks4":
            ip = await _resolve_v4(host)
            w.write(b"\x04\x01" + struct.pack(">H", port) + socket.inet_aton(ip) + b"\x00")
            await w.drain()
            try:
                resp = await asyncio.wait_for(r.readexactly(8), HANDSHAKE_TIMEOUT)
            except (asyncio.IncompleteReadError, asyncio.TimeoutError) as e:
                raise ProxyDead(f"socks4 reply failed: {e!r}")
            if resp[1] != 0x5A:
                raise TargetFailed(f"socks4 rejected ({resp[1]})")
        else:
            raise ProxyDead(f"unsupported scheme {scheme}")
    except BaseException:
        w.close()
        raise
    return r, w


async def _resolve_v4(host):
    try:
        ipaddress.IPv4Address(host)
        return host
    except ValueError:
        pass
    infos = await asyncio.get_running_loop().getaddrinfo(host, None, family=socket.AF_INET)
    return infos[0][4][0]


class Relay:
    def __init__(self, port=8899, on_event=lambda kind, data: None):
        self.port = port
        self.on_event = on_event
        self.upstreams = []
        self.idx = 0
        self.mode = "iran"
        self.enabled = False   # False = everything goes direct (disconnected)
        self.api = None        # fn(method, path, query) -> (code, content_type, bytes)
        self.ranges = None
        self.iran_domains = []
        self.bytes_up = self.bytes_down = 0
        self.connections = 0
        self.soft_fails = 0
        self.slow_count = 0
        self._dns_cache = {}
        self._clients = set()   # open client connections (closed on route changes)
        self._loop = None
        self._server = None
        self._thread = None
        self._lock = threading.Lock()

    # ------------------------------------------------------------ control
    @property
    def current(self):
        with self._lock:
            return self.upstreams[self.idx] if self.upstreams else None

    def set_upstreams(self, urls):
        with self._lock:
            self.upstreams = list(urls)
            self.idx = 0

    def rotate(self, reason, failed=None):
        with self._lock:
            if not self.upstreams:
                return None
            if failed is not None and self.upstreams[self.idx] != failed:
                return self.upstreams[self.idx]  # someone already switched
            self.idx = (self.idx + 1) % len(self.upstreams)
            new = self.upstreams[self.idx]
        self.soft_fails = 0
        self.on_event("switched", {"proxy": new, "reason": reason})
        return new

    def start(self):
        ready = threading.Event()
        err = []

        def run():
            self._loop = asyncio.new_event_loop()
            asyncio.set_event_loop(self._loop)
            try:
                self._server = self._loop.run_until_complete(
                    asyncio.start_server(self._handle, "127.0.0.1", self.port, limit=1 << 16))
            except OSError as e:
                err.append(e)
                ready.set()
                return
            ready.set()
            self._loop.run_forever()
            # shutdown
            self._server.close()
            for t in asyncio.all_tasks(self._loop):
                t.cancel()
            self._loop.run_until_complete(asyncio.sleep(0))
            self._loop.close()

        self._thread = threading.Thread(target=run, daemon=True, name="relay")
        self._thread.start()
        ready.wait(5)
        if err:
            raise err[0]

    def stop(self):
        if self._loop and self._loop.is_running():
            self._loop.call_soon_threadsafe(self._loop.stop)
        if self._thread:
            self._thread.join(5)
        self._loop = self._thread = self._server = None

    @property
    def running(self):
        return self._thread is not None and self._thread.is_alive()

    # ------------------------------------------------------------ routing
    def _needs_proxy_sync(self, host):
        if not self.enabled or not self.upstreams:
            return False
        h = host.lower().rstrip(".")
        if h in ("localhost",) or h.startswith("127.") or h == "::1":
            return False
        if self.mode == "all":
            return True
        h = host.lower().rstrip(".")
        if h.endswith(".ir") or any(h == d or h.endswith("." + d) for d in self.iran_domains):
            return True
        return None  # decide by IP

    async def _needs_proxy(self, host):
        v = self._needs_proxy_sync(host)
        if v is not None:
            return v
        if not self.ranges:
            return False
        now = time.time()
        hit = self._dns_cache.get(host)
        if hit and now - hit[1] < 600:
            return hit[0]
        try:
            ip = await asyncio.wait_for(_resolve_v4(host), 5)
            res = self.ranges.contains(ip)
        except Exception:
            res = False
        self._dns_cache[host] = (res, now)
        return res

    async def _open(self, host, port):
        """Open a tunnel to host:port - via the Iranian proxy (with failover) or direct."""
        if not await self._needs_proxy(host):
            return await asyncio.wait_for(asyncio.open_connection(host, port), CONNECT_TIMEOUT)
        # Free proxies are flaky, so race them: start with the current proxy,
        # and if it hasn't answered after RACE_DELAY seconds, also try the next
        # one, and so on. The first that answers wins; the rest are cancelled.
        cands = self._candidates(RACE_WIDTH)
        if not cands:
            raise ProxyDead("no Iranian proxies in the list")
        cur = cands[0]
        tasks = {}
        errors = {}
        winner = None
        pending = set()
        try:
            for i, up in enumerate(cands):
                t = asyncio.ensure_future(connect_via(up, host, port))
                tasks[t] = up
                pending.add(t)
                last_one = i == len(cands) - 1
                while pending:
                    done, pending = await asyncio.wait(
                        pending, timeout=None if last_one else RACE_DELAY,
                        return_when=asyncio.FIRST_COMPLETED)
                    if not done:
                        break  # nobody answered yet -> start the next proxy
                    for d in done:
                        if d.exception() is None and winner is None:
                            winner = d
                        elif d.exception() is not None:
                            errors[tasks[d]] = d.exception()
                    if winner:
                        break
                if winner:
                    break
        finally:
            for t in tasks:
                if t is not winner:
                    t.cancel()
                    if t.done() and not t.cancelled() and t.exception() is None:
                        t.result()[1].close()
        if winner:
            up = tasks[winner]
            self.soft_fails = 0
            if up != cur and isinstance(errors.get(cur), ProxyDead):
                self.switch_to(up, "previous proxy stopped answering")
            elif up != cur:
                self.slow_count += 1
                if self.slow_count >= 3:  # current keeps losing the race
                    self.switch_to(up, "a faster proxy keeps answering first")
            else:
                self.slow_count = 0
            return winner.result()
        if isinstance(errors.get(cur), ProxyDead):
            self.switch_to(cands[1] if len(cands) > 1 else cur, "proxy stopped answering")
        if errors and all(isinstance(e, TargetFailed) for e in errors.values()):
            raise TargetFailed(str(next(iter(errors.values()))))
        raise ProxyDead("no Iranian proxy answered")

    def _candidates(self, n):
        with self._lock:
            if not self.upstreams:
                return []
            k = len(self.upstreams)
            return [self.upstreams[(self.idx + i) % k] for i in range(min(n, k))]

    def switch_to(self, url, reason):
        with self._lock:
            if url not in self.upstreams or self.upstreams[self.idx] == url:
                return
            self.idx = self.upstreams.index(url)
        self.slow_count = 0
        self.on_event("switched", {"proxy": url, "reason": reason})

    async def _open_http_upstream(self):
        """For plain-HTTP requests through an HTTP upstream: connect to the proxy itself."""
        for _ in range(min(3, len(self.upstreams))):
            up = self.current
            _, rest = up.split("://", 1)
            h, p = rest.rsplit(":", 1)
            try:
                return await asyncio.wait_for(asyncio.open_connection(h, int(p)), CONNECT_TIMEOUT)
            except (OSError, asyncio.TimeoutError) as e:
                self.rotate(f"proxy stopped answering ({e})", failed=up)
        raise ProxyDead("no Iranian proxy answered")

    # ------------------------------------------------------------ traffic
    async def _pipe(self, r, w, up):
        try:
            while True:
                data = await r.read(65536)
                if not data:
                    break
                if up:
                    self.bytes_up += len(data)
                else:
                    self.bytes_down += len(data)
                w.write(data)
                await w.drain()
        except (OSError, asyncio.CancelledError, ConnectionError):
            pass
        finally:
            try:
                w.close()
            except Exception:
                pass

    async def _splice(self, cr, cw, ur, uw):
        await asyncio.gather(self._pipe(cr, uw, True), self._pipe(ur, cw, False))

    async def _serve_local(self, method, target, headers, cw):
        """Requests addressed to the relay itself: the PAC file and the control API."""
        u = urlsplit(target)
        code, ctype, body = 404, "text/plain", b"not found"
        if u.path == "/proxy.pac":
            code, ctype, body = 200, "application/x-ns-proxy-autoconfig", pac(self.port).encode()
        elif u.path.startswith("/api/") and self.api:
            # a custom header forces a CORS preflight, so web pages can't drive the API
            if b"x-darvazeh:" not in headers.lower():
                code, body = 403, b"forbidden"
            else:
                try:
                    code, ctype, body = await asyncio.get_running_loop().run_in_executor(
                        None, self.api, method.upper(), u.path, u.query)
                except Exception as e:
                    code, ctype, body = 500, "text/plain", repr(e).encode()
        cw.write(f"HTTP/1.1 {code} OK\r\nContent-Type: {ctype}\r\nContent-Length: {len(body)}\r\n"
                 "Cache-Control: no-store\r\nConnection: close\r\n\r\n".encode() + body)
        try:
            await cw.drain()
        except Exception:
            pass

    def drop_all(self):
        """Close every open tunnel so browsers reconnect through the new route
        (otherwise they keep reusing connections opened before Connect/Disconnect)."""
        def close():
            for w in list(self._clients):
                try:
                    w.transport.abort()
                except Exception:
                    pass
            self._clients.clear()
        if self._loop and self._loop.is_running():
            self._loop.call_soon_threadsafe(close)

    async def _handle(self, cr, cw):
        self.connections += 1
        try:
            try:
                head = await asyncio.wait_for(cr.readuntil(b"\r\n\r\n"), 60)
            except Exception:
                return
            first, _, rest = head.partition(b"\r\n")
            parts = first.decode("latin-1").split()
            if len(parts) < 3:
                return
            method, target, ver = parts[0], parts[1], parts[2]
            if target.startswith("/"):
                await self._serve_local(method, target, rest, cw)
                return
            self._clients.add(cw)  # only proxied traffic is reset on route changes
            try:
                if method.upper() == "CONNECT":
                    host, _, port = target.rpartition(":")
                    host = host.strip("[]")
                    ur, uw = await self._open(host, int(port or 443))
                    cw.write(b"HTTP/1.1 200 Connection Established\r\n\r\n")
                    await cw.drain()
                    await self._splice(cr, cw, ur, uw)
                    return
                u = urlsplit(target)
                if not u.hostname:
                    cw.write(b"HTTP/1.1 400 Bad Request\r\nContent-Length: 0\r\n\r\n")
                    return
                host, port = u.hostname, u.port or 80
                if await self._needs_proxy(host) and self.current and self.current.startswith("http://"):
                    ur, uw = await self._open_http_upstream()
                    uw.write(head)  # absolute-form request, the proxy handles it
                else:
                    ur, uw = await self._open(host, port)
                    path = (u.path or "/") + (("?" + u.query) if u.query else "")
                    lines = [l for l in rest.split(b"\r\n") if l and not
                             l.lower().startswith((b"proxy-connection:", b"connection:", b"keep-alive:"))]
                    req = f"{method} {path} {ver}\r\n".encode() + b"\r\n".join(lines) + \
                        b"\r\nConnection: close\r\n\r\n"
                    uw.write(req)
                await self._splice(cr, cw, ur, uw)
            except (ProxyDead, TargetFailed, OSError, asyncio.TimeoutError, ValueError) as e:
                msg = f"Darvazeh: {e}".encode(errors="replace")
                try:
                    cw.write(b"HTTP/1.1 502 Bad Gateway\r\nContent-Type: text/plain\r\nContent-Length: "
                             + str(len(msg)).encode() + b"\r\nConnection: close\r\n\r\n" + msg)
                    await cw.drain()
                except Exception:
                    pass
        finally:
            self.connections -= 1
            self._clients.discard(cw)
            try:
                cw.close()
            except Exception:
                pass
