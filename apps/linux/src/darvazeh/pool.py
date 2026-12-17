"""The tested proxy pool (saved to proxies.json) and the list updater."""
import concurrent.futures as cf
import threading
import time

from . import checker, config, sources

DROP_AFTER_FAILS = 3              # consecutive failed checks ...
DROP_IF_NOT_OK_FOR = 3 * 24 * 3600  # ... and no success for 3 days -> forget it


class Pool:
    def __init__(self):
        data = config.load_json(config.PROXIES_FILE, {})
        self.entries = data.get("entries", {})   # url -> info
        self.last_update = data.get("last_update", 0)
        self.lock = threading.Lock()

    def save(self):
        with self.lock:
            data = {"last_update": self.last_update, "entries": dict(self.entries)}
        config.save_json(config.PROXIES_FILE, data)

    def record(self, url, info, source=None):
        now = time.time()
        with self.lock:
            e = self.entries.get(url)
            if info:
                e = e or {"first_seen": now}
                e.update(info)
                e.update({"url": url, "last_ok": now, "fails": 0})
                if source:
                    e.setdefault("source", source)
                self.entries[url] = e
            elif e:
                e["fails"] = e.get("fails", 0) + 1
                e["last_fail"] = now

    def ranked(self):
        """Working proxies, best first (recently OK, then fastest)."""
        with self.lock:
            good = [e for e in self.entries.values() if e.get("fails", 0) == 0]
        return sorted(good, key=lambda e: e.get("latency", 99))

    def all_sorted(self):
        with self.lock:
            es = list(self.entries.values())
        return sorted(es, key=lambda e: (e.get("fails", 0) > 0, e.get("latency", 99)))

    def prune(self):
        now = time.time()
        with self.lock:
            for url in list(self.entries):
                e = self.entries[url]
                if e.get("fails", 0) >= DROP_AFTER_FAILS and now - e.get("last_ok", 0) > DROP_IF_NOT_OK_FOR:
                    del self.entries[url]

    def age_hours(self):
        return (time.time() - self.last_update) / 3600 if self.last_update else 1e9


QUICK_LIMIT = 60  # servers of the checked list tested on a quick update


def update(pool, ranges, progress=lambda done, total, msg: None, stop=None, workers=40, timeout=10):
    """Refresh the pool: first from the checked list (seconds), else from every list (minutes)."""
    if sources.CHECKED_URL:
        try:
            res = update_quick(pool, ranges, progress, stop, workers, timeout)
        except Exception as e:
            config.log(f"checked list unavailable ({e}), testing every list instead")
        else:
            if res is None or res[1] > 0:
                return res
            config.log("no server of the checked list works from here, testing every list instead")
    return update_full(pool, ranges, progress, stop, workers, timeout)


def update_quick(pool, ranges, progress=lambda done, total, msg: None, stop=None, workers=40, timeout=10):
    """Test the checked list, your own servers and the ones that worked last time."""
    progress(0, 0, "Downloading the checked server list ...")
    checked = sources.fetch_checked()
    ranges.load()
    candidates = {u: "checked" for u in checked[:QUICK_LIMIT]}
    config.log(f"checked list: {len(checked)} servers, testing the best {len(candidates)}")
    for u in sources.read_custom():
        candidates[u] = "custom"
    for e in pool.ranked():
        candidates.setdefault(e["url"], e.get("source", "previous"))
    return _test_and_save(pool, candidates, ranges, progress, stop, workers, timeout)


def update_full(pool, ranges, progress=lambda done, total, msg: None, stop=None, workers=40, timeout=10):
    """Download every source, keep Iranian candidates, test them all, save the pool."""
    ranges.load()
    candidates = {}
    srcs = sources.load_sources()
    for i, src in enumerate(srcs):
        if stop and stop.is_set():
            return None
        progress(0, 0, f"Downloading list {i + 1}/{len(srcs)}: {src.get('name')}")
        try:
            urls = sources.parse(src, sources.fetch(src["url"]))
        except Exception as e:
            config.log(f"source failed {src.get('name')}: {e}")
            continue
        kept = 0
        for u in urls:
            if src.get("iran_only") or ranges.contains(checker.proxy_ip(u)):
                if u not in candidates:
                    candidates[u] = src.get("name")
                    kept += 1
        config.log(f"source {src.get('name')}: {len(urls)} proxies, {kept} new Iranian candidates")
    for u in sources.read_custom():
        candidates[u] = "custom"
    for u in list(pool.entries):
        candidates.setdefault(u, pool.entries[u].get("source", "previous"))
    return _test_and_save(pool, candidates, ranges, progress, stop, workers, timeout)


def _test_and_save(pool, candidates, ranges, progress, stop, workers, timeout):
    total = len(candidates)
    done = ok = 0
    progress(0, total, f"Testing {total} Iranian candidates ...")
    with cf.ThreadPoolExecutor(workers) as ex:
        futs = {ex.submit(checker.check, u, ranges, timeout): u for u in candidates}
        for f in cf.as_completed(futs):
            u = futs[f]
            try:
                info = f.result()
            except Exception:
                info = None
            if info:
                ok += 1
            pool.record(u, info, candidates[u])
            done += 1
            progress(done, total, f"Tested {done}/{total} - working: {ok}")
            if stop and stop.is_set():
                for g in futs:
                    g.cancel()
                return None
    checker.geo_fill(pool.ranked())
    pool.last_update = time.time()
    pool.prune()
    pool.save()
    config.log(f"update finished: {total} candidates, {ok} working")
    return total, ok
