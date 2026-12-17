"""Where the proxy lists come from, and the Iranian IP ranges used to filter them.

Two kinds of sources:
  * iran_only=True  -> the publisher already filtered the list to Iran (IR)
  * iran_only=False -> a big worldwide list; we keep only IPs inside Iranian
                       IP blocks (from ipdeny.com), then test them anyway.

The list is copied to ~/.local/share/darvazeh/sources.json on first run,
so you can add/remove sources there without touching the code.
"""
import bisect
import ipaddress
import json
import os
import re
import time
import urllib.request

from . import config

DEFAULT_SOURCES = [
    # --- already filtered to Iran by the publisher -------------------------
    {"name": "Databay IR http", "iran_only": True, "kind": "lines", "scheme": "http",
     "url": "https://raw.githubusercontent.com/databay-labs/free-proxy-list/master/by-country/ir/http.txt"},
    {"name": "Databay IR socks4", "iran_only": True, "kind": "lines", "scheme": "socks4",
     "url": "https://raw.githubusercontent.com/databay-labs/free-proxy-list/master/by-country/ir/socks4.txt"},
    {"name": "Databay IR socks5", "iran_only": True, "kind": "lines", "scheme": "socks5",
     "url": "https://raw.githubusercontent.com/databay-labs/free-proxy-list/master/by-country/ir/socks5.txt"},
    {"name": "Proxifly IR", "iran_only": True, "kind": "proxifly_json",
     "url": "https://raw.githubusercontent.com/proxifly/free-proxy-list/main/proxies/countries/IR/data.json"},
    # --- worldwide lists, filtered locally by Iranian IP ranges ------------
    {"name": "Proxifly all", "iran_only": False, "kind": "lines", "scheme": "http",
     "url": "https://raw.githubusercontent.com/proxifly/free-proxy-list/main/proxies/all/data.txt"},
    {"name": "TheSpeedX http", "iran_only": False, "kind": "lines", "scheme": "http",
     "url": "https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/http.txt"},
    {"name": "TheSpeedX socks4", "iran_only": False, "kind": "lines", "scheme": "socks4",
     "url": "https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/socks4.txt"},
    {"name": "TheSpeedX socks5", "iran_only": False, "kind": "lines", "scheme": "socks5",
     "url": "https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/socks5.txt"},
    {"name": "monosans http", "iran_only": False, "kind": "lines", "scheme": "http",
     "url": "https://raw.githubusercontent.com/monosans/proxy-list/main/proxies/http.txt"},
]

# Servers the "Proxy list" GitHub job tested in the last 30 minutes, best first
# (core/cmd/proxyscan, docs/proxy-list.md). Tried first on every update, so
# connecting tests a few dozen servers instead of thousands. "" turns it off.
CHECKED_URL = "https://raw.githubusercontent.com/darvazeh/darvazeh/proxy-list/checked.json"
CHECKED_MAX_AGE = 12 * 3600  # older means the job stopped: use the raw lists

IR_RANGES_URL = "https://www.ipdeny.com/ipblocks/data/countries/ir.zone"
IR_RANGES_MAX_AGE = 7 * 24 * 3600  # refresh Iranian IP blocks weekly

SCHEMES = ("http", "socks4", "socks5")
_LINE = re.compile(r"^(?:(http|https|socks4|socks5)://)?(\d{1,3}(?:\.\d{1,3}){3}):(\d{1,5})\s*$")


def fetch(url, timeout=25):
    req = urllib.request.Request(url, headers={"User-Agent": "Darvazeh/1.0"})
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return r.read().decode("utf-8", "replace")


def load_sources():
    config.ensure_dir()
    if not os.path.exists(config.SOURCES_FILE):
        config.save_json(config.SOURCES_FILE, DEFAULT_SOURCES)
    return config.load_json(config.SOURCES_FILE, DEFAULT_SOURCES)


def normalize(scheme, ip, port):
    try:
        ipaddress.IPv4Address(ip)
    except ValueError:
        return None
    if not (0 < int(port) < 65536) or scheme not in SCHEMES:
        return None
    return f"{scheme}://{ip}:{int(port)}"


def parse(source, text):
    out = []
    if source.get("kind") == "proxifly_json":
        try:
            items = json.loads(text)
        except ValueError:
            return out
        for it in items:
            m = _LINE.match(str(it.get("proxy", "")).strip())
            if m and m.group(1):
                u = normalize(m.group(1), m.group(2), m.group(3))
                if u:
                    out.append(u)
        return out
    for line in text.splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        m = _LINE.match(line)
        if not m:
            continue
        u = normalize(m.group(1) or source.get("scheme", "http"), m.group(2), m.group(3))
        if u:
            out.append(u)
    return out


def read_custom():
    """Your own proxies (e.g. a VPS in Iran). One per line: socks5://1.2.3.4:1080"""
    config.ensure_dir()
    if not os.path.exists(config.CUSTOM_FILE):
        with open(config.CUSTOM_FILE, "w") as f:
            f.write("# Your own proxies, one per line, e.g.\n# socks5://1.2.3.4:1080\n# http://5.6.7.8:3128\n")
        return []
    out = []
    with open(config.CUSTOM_FILE) as f:
        for line in f:
            m = _LINE.match(line.strip())
            if m:
                u = normalize(m.group(1) or "http", m.group(2), m.group(3))
                if u:
                    out.append(u)
    return out


def add_custom(url):
    m = _LINE.match(url.strip())
    if not m:
        return None
    u = normalize(m.group(1) or "http", m.group(2), m.group(3))
    if u and u not in read_custom():
        with open(config.CUSTOM_FILE, "a") as f:
            f.write(u + "\n")
    return u


class IranRanges:
    """Fast 'is this IPv4 address in Iran?' lookups using ipdeny.com CIDR blocks."""

    def __init__(self):
        self.starts, self.ends = [], []
        self.load()

    def load(self):
        stale = (not os.path.exists(config.IR_RANGES_FILE) or
                 time.time() - os.path.getmtime(config.IR_RANGES_FILE) > IR_RANGES_MAX_AGE)
        if stale:
            try:
                text = fetch(IR_RANGES_URL)
                if text.count("/") > 100:  # sanity check
                    config.ensure_dir()
                    with open(config.IR_RANGES_FILE, "w") as f:
                        f.write(text)
            except Exception as e:
                config.log(f"could not refresh Iranian IP ranges: {e}")
        pairs = []
        try:
            with open(config.IR_RANGES_FILE) as f:
                for line in f:
                    try:
                        n = ipaddress.IPv4Network(line.strip(), strict=False)
                        pairs.append((int(n.network_address), int(n.broadcast_address)))
                    except ValueError:
                        pass
        except OSError:
            pass
        pairs.sort()
        self.starts = [a for a, _ in pairs]
        self.ends = [b for _, b in pairs]

    def __len__(self):
        return len(self.starts)

    def contains(self, ip):
        try:
            v = int(ipaddress.IPv4Address(ip))
        except ValueError:
            return False
        i = bisect.bisect_right(self.starts, v) - 1
        return i >= 0 and v <= self.ends[i]


def parse_checked(text):
    """Server URLs of checked.json, best first. Raises ValueError if it is not one."""
    data = json.loads(text)
    if not isinstance(data, dict) or data.get("version") != 1:
        raise ValueError("unknown checked list version")
    out = []
    for p in data.get("proxies") or []:
        m = _LINE.match(str(p.get("url", "")).strip())
        u = m and m.group(1) and normalize(m.group(1), m.group(2), m.group(3))
        if u and u not in out:
            out.append(u)
    return data.get("updated", 0), out


def fetch_checked(url=None):
    """Download the checked list; raises if it is unavailable or stale."""
    updated, urls = parse_checked(fetch(url or CHECKED_URL))
    if time.time() - updated > CHECKED_MAX_AGE:
        raise ValueError(f"checked list is {(time.time() - updated) / 3600:.0f} hours old")
    return urls
