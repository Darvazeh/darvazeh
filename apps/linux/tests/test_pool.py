import time

from darvazeh import checker, config, pool, sources


class _Ranges:
    def load(self):
        pass

    def contains(self, ip):
        return False


def _setup(monkeypatch, tmp_path, checked, works):
    monkeypatch.setattr(config, "PROXIES_FILE", str(tmp_path / "proxies.json"))
    monkeypatch.setattr(config, "CUSTOM_FILE", str(tmp_path / "custom.txt"))
    monkeypatch.setattr(config, "LOG_FILE", str(tmp_path / "log.txt"))
    monkeypatch.setattr(config, "DATA_DIR", str(tmp_path))
    monkeypatch.setattr(sources, "fetch_checked", checked)
    monkeypatch.setattr(checker, "check", lambda u, r, t=10: {"exit_ip": "5.6.7.8", "city": "Tehran",
                                                               "isp": "TCI", "latency": 0.3} if u in works else None)
    monkeypatch.setattr(checker, "geo_fill", lambda entries: None)
    full = []
    monkeypatch.setattr(pool, "update_full", lambda *a, **k: full.append(1) or (0, 0))
    return full


def test_update_uses_checked_list(monkeypatch, tmp_path):
    full = _setup(monkeypatch, tmp_path, lambda: ["socks5://1.1.1.1:1", "socks5://2.2.2.2:1"], {"socks5://2.2.2.2:1"})
    p = pool.Pool()
    assert pool.update(p, _Ranges()) == (2, 1)
    assert [e["url"] for e in p.ranked()] == ["socks5://2.2.2.2:1"]
    assert p.last_update > time.time() - 5 and not full


def test_update_falls_back_to_full_scan(monkeypatch, tmp_path):
    def down():
        raise OSError("offline")
    full = _setup(monkeypatch, tmp_path, down, set())
    pool.update(pool.Pool(), _Ranges())
    assert full == [1]


def test_update_falls_back_when_nothing_works(monkeypatch, tmp_path):
    full = _setup(monkeypatch, tmp_path, lambda: ["socks5://1.1.1.1:1"], set())
    pool.update(pool.Pool(), _Ranges())
    assert full == [1]
