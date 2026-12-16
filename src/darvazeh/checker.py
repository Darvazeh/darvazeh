"""Test a single proxy: does it open Iranian sites, and is its exit IP in Iran?"""
import json
import subprocess

# ip-api.com answers from Iranian IPs (many US services like ipinfo.io refuse
# them because of sanctions). Plain HTTP on purpose: the free tier has no HTTPS.
IP_CHECK_URL = "http://ip-api.com/json/?fields=status,query,countryCode,city,isp"
IRAN_SITES = ["https://www.digikala.com/", "https://www.aparat.com/"]


def curl(proxy, url, timeout, body=False):
    cmd = ["curl", "-s", "--max-time", str(timeout), "-o", "-" if body else "/dev/null",
           "-w", "\n%{http_code} %{time_total}", url]
    if proxy:
        cmd[1:1] = ["--proxy", proxy]
    try:
        out = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout + 5).stdout
    except (subprocess.TimeoutExpired, OSError):
        return "", 0, 0.0
    text, _, tail = out.rpartition("\n")
    try:
        code, t = tail.split()
        return text, int(code), float(t)
    except ValueError:
        return "", 0, 0.0


def proxy_ip(url):
    return url.split("://", 1)[1].rsplit(":", 1)[0]


def check(url, ranges, timeout=10):
    """Return info dict if the proxy works from Iran, else None."""
    latency = None
    for site in IRAN_SITES:
        _, code, t = curl(url, site, timeout)
        if 200 <= code < 400:
            latency = t
            break
    if latency is None:
        return None

    text, code, _ = curl(url, IP_CHECK_URL, timeout, body=True)
    info = {}
    if code == 200:
        try:
            info = json.loads(text)
        except ValueError:
            info = {}
    if info.get("status") == "success":
        if info.get("countryCode") != "IR":
            return None  # works, but exits from another country
        return {"exit_ip": info.get("query"), "city": info.get("city", ""),
                "isp": info.get("isp", ""), "latency": round(latency, 2)}
    # IP check unreachable through this proxy -> trust the proxy's own address
    ip = proxy_ip(url)
    if not ranges.contains(ip):
        return None
    return {"exit_ip": ip, "city": "", "isp": "", "latency": round(latency, 2)}


def geo_fill(entries):
    """Fill missing city/ISP with one ip-api batch call (max 100 IPs)."""
    missing = [e for e in entries if not e.get("city")][:100]
    if not missing:
        return
    import urllib.request
    body = json.dumps([{"query": e["exit_ip"], "fields": "query,city,isp"} for e in missing]).encode()
    try:
        req = urllib.request.Request("http://ip-api.com/batch", data=body,
                                     headers={"Content-Type": "application/json"})
        with urllib.request.urlopen(req, timeout=15) as r:
            res = {x.get("query"): x for x in json.loads(r.read())}
    except Exception:
        return
    for e in missing:
        x = res.get(e["exit_ip"], {})
        e["city"] = x.get("city", "") or e.get("city", "")
        e["isp"] = x.get("isp", "") or e.get("isp", "")
