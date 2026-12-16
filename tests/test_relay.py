import asyncio
import socket
import urllib.request

import pytest

from darvazeh import relay


def test_pac_falls_back_to_direct():
    pac = relay.pac(8899)
    assert "PROXY 127.0.0.1:8899; DIRECT" in pac
    assert "isPlainHostName" in pac


def make_relay(mode="iran", enabled=True):
    r = relay.Relay(0)
    r.mode = mode
    r.enabled = enabled
    r.upstreams = ["socks5://1.2.3.4:1080"]
    r.iran_domains = ["digikala.com"]
    return r


@pytest.mark.parametrize("host,expected", [
    ("es.tamin.ir", True),
    ("www.digikala.com", True),
    ("digikala.com", True),
    ("notdigikala.com", None),   # decided by IP lookup
    ("localhost", False),
    ("127.0.0.1", False),
])
def test_routing_in_iran_mode(host, expected):
    assert make_relay()._needs_proxy_sync(host) is expected


def test_all_mode_proxies_everything_but_localhost():
    r = make_relay(mode="all")
    assert r._needs_proxy_sync("google.com") is True
    assert r._needs_proxy_sync("localhost") is False


def test_disconnected_goes_direct():
    assert make_relay(enabled=False)._needs_proxy_sync("es.tamin.ir") is False


def free_port():
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def test_local_endpoints():
    port = free_port()
    r = relay.Relay(port)
    r.api = lambda method, path, query: (200, "application/json", b'{"ok": true}')
    r.start()
    try:
        opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        base = f"http://127.0.0.1:{port}"
        assert b"FindProxyForURL" in opener.open(base + "/proxy.pac", timeout=5).read()
        # the API refuses requests without the custom header (blocks web pages)
        with pytest.raises(urllib.error.HTTPError) as e:
            opener.open(base + "/api/status", timeout=5)
        assert e.value.code == 403
        req = urllib.request.Request(base + "/api/status", headers={"X-Darvazeh": "1"})
        assert opener.open(req, timeout=5).read() == b'{"ok": true}'
    finally:
        r.stop()


def test_drop_all_without_loop_is_safe():
    relay.Relay(0).drop_all()
    asyncio.run(asyncio.sleep(0))
