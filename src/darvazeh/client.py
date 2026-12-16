"""Talk to the Darvazeh service (used by the window and the command line)."""
import json
import os
import shutil
import subprocess
import sys
import time
import urllib.request

from . import config

UNIT = "darvazeh.service"
PKG_PARENT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def _base():
    return f"http://127.0.0.1:{config.load_settings()['port']}"


_opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))  # never via a proxy


def call(path, method="GET", timeout=5, **params):
    from urllib.parse import urlencode
    url = _base() + path + ("?" + urlencode(params) if params else "")
    req = urllib.request.Request(url, method=method, headers={"X-Darvazeh": "1"},
                                 data=b"" if method == "POST" else None)
    with _opener.open(req, timeout=timeout) as r:
        return json.loads(r.read())


def alive():
    try:
        call("/api/status", timeout=2)
        return True
    except Exception:
        return False


def ensure_service(wait=8):
    """Start the background service if it isn't running. Returns True when it answers."""
    if alive():
        return True
    started = False
    if shutil.which("systemctl"):
        r = subprocess.run(["systemctl", "--user", "start", UNIT], capture_output=True)
        started = r.returncode == 0
    if not started:  # no unit installed: run it detached ourselves
        env = dict(os.environ, PYTHONPATH=PKG_PARENT)
        subprocess.Popen([sys.executable, "-m", "darvazeh", "service"], env=env,
                         stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, start_new_session=True)
    for _ in range(wait * 5):
        if alive():
            return True
        time.sleep(0.2)
    return False
