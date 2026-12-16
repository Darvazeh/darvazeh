"""Paths and user settings. Everything lives in ~/.local/share/darvazeh/."""
import json
import os
import threading

DATA_DIR = os.path.join(os.path.expanduser("~"), ".local", "share", "darvazeh")
PROXIES_FILE = os.path.join(DATA_DIR, "proxies.json")       # tested proxy pool
SOURCES_FILE = os.path.join(DATA_DIR, "sources.json")       # where lists come from (editable)
CUSTOM_FILE = os.path.join(DATA_DIR, "custom_proxies.txt")  # your own proxies, one per line
IR_RANGES_FILE = os.path.join(DATA_DIR, "ir_ranges.txt")    # Iranian IP blocks (CIDR)
SETTINGS_FILE = os.path.join(DATA_DIR, "settings.json")
SYSPROXY_BACKUP = os.path.join(DATA_DIR, "sysproxy_backup.json")
LOG_FILE = os.path.join(DATA_DIR, "darvazeh.log")

DEFAULT_SETTINGS = {
    # "all"  = every app/site goes through the Iranian proxy
    # "iran" = only Iranian sites (.ir, hosted in Iran, or listed below); the rest go direct
    "mode": "iran",
    "port": 8899,
    "auto_update_hours": 6,
    "health_check_seconds": 60,
    "auto_connect": False,   # reconnect automatically when the service starts (e.g. after reboot)
    "iran_domains": [
        "digikala.com", "aparat.com", "filimo.com", "telewebion.com",
        "varzesh3.com", "torob.com", "sheypoor.com", "digistyle.com",
        "namava.ir", "divar.ir", "snapp.ir", "cafebazaar.ir",
    ],
}

_lock = threading.Lock()


LEGACY_DIR = os.path.join(os.path.expanduser("~"), ".local", "share", "iranconnect")


def migrate_legacy():
    """The project used to be called IranConnect: keep its tested list and settings."""
    if os.path.isdir(LEGACY_DIR) and not os.path.exists(DATA_DIR):
        os.rename(LEGACY_DIR, DATA_DIR)
        old_log = os.path.join(DATA_DIR, "iranconnect.log")
        if os.path.exists(old_log):
            os.rename(old_log, LOG_FILE)


def ensure_dir():
    migrate_legacy()
    os.makedirs(DATA_DIR, exist_ok=True)


def load_json(path, default):
    try:
        with open(path) as f:
            return json.load(f)
    except (OSError, ValueError):
        return default


def save_json(path, data):
    ensure_dir()
    tmp = path + ".tmp"
    with _lock:
        with open(tmp, "w") as f:
            json.dump(data, f, indent=2, ensure_ascii=False)
        os.replace(tmp, path)


def load_settings():
    s = dict(DEFAULT_SETTINGS)
    s.update(load_json(SETTINGS_FILE, {}))
    return s


def save_settings(s):
    save_json(SETTINGS_FILE, s)


def log(msg):
    import time
    ensure_dir()
    line = time.strftime("%Y-%m-%d %H:%M:%S ") + msg
    try:
        with open(LOG_FILE, "a") as f:
            f.write(line + "\n")
    except OSError:
        pass
    return line
