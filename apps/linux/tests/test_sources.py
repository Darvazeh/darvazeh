import json

from darvazeh import sources


def test_parse_plain_lines_uses_source_scheme():
    src = {"kind": "lines", "scheme": "socks4"}
    text = "# comment\n1.2.3.4:1080\n\nnot a proxy\n5.6.7.8:99999\n"
    assert sources.parse(src, text) == ["socks4://1.2.3.4:1080"]


def test_parse_keeps_explicit_scheme():
    assert sources.parse({"kind": "lines"}, "socks5://9.9.9.9:1080") == ["socks5://9.9.9.9:1080"]


def test_parse_proxifly_json():
    text = json.dumps([{"proxy": "http://1.1.1.1:8080"}, {"proxy": "garbage"}, {"proxy": "socks4://2.2.2.2:1"}])
    assert sources.parse({"kind": "proxifly_json"}, text) == ["http://1.1.1.1:8080", "socks4://2.2.2.2:1"]


def test_normalize_rejects_bad_input():
    assert sources.normalize("http", "999.1.1.1", 80) is None
    assert sources.normalize("ftp", "1.1.1.1", 80) is None
    assert sources.normalize("http", "1.1.1.1", 0) is None


def test_iran_ranges_lookup():
    r = sources.IranRanges.__new__(sources.IranRanges)
    r.starts, r.ends = [], []
    import ipaddress
    for cidr in ("2.176.0.0/12", "5.160.0.0/16"):  # sorted, like IranRanges.load
        n = ipaddress.IPv4Network(cidr)
        r.starts.append(int(n.network_address))
        r.ends.append(int(n.broadcast_address))
    assert r.contains("5.160.103.246")
    assert r.contains("2.188.1.1")
    assert not r.contains("8.8.8.8")
    assert not r.contains("not-an-ip")
