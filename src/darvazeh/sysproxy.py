"""Point the desktop's browsers at Darvazeh's PAC file (no root needed).

The PAC file is served by the always-running Darvazeh service and says
"use 127.0.0.1:8899, and if that isn't answering go DIRECT". So:

* while the service runs, every browser request goes through the relay, and
  the relay decides per site: Iranian proxy (when connected) or direct;
* if the service is stopped, browsers silently fall back to a direct
  connection - the internet never breaks.

Because the setting never changes between Connect and Disconnect, browsers
that are already open pick up Connect immediately. Only a browser that was
already open when the PAC was first installed needs one restart.

Where it is written:
* KDE  (~/.config/kioslaverc)  -> Chrome (also the flatpak), KDE apps
* GNOME/GIO (gsettings)        -> GTK apps
* Firefox user.js (every profile, native + flatpak) -> Firefox ignores the
  KDE setting inside flatpak, so it gets its own prefs.
"""
import glob
import os
import shutil
import subprocess
import time

from . import config

KDE_GROUP = "Proxy Settings"
KDE_KEYS = ["ProxyType", "Proxy Config Script", "httpProxy", "httpsProxy", "ftpProxy", "socksProxy",
            "NoProxyFor", "ReversedException"]
GS = [("org.gnome.system.proxy", "mode"), ("org.gnome.system.proxy", "autoconfig-url")]
FF_BEGIN = "// >>> Darvazeh (remove this block to undo)"
FF_END = "// <<< Darvazeh"
FF_LEGACY = ("// >>> IranConnect (remove this block to undo)", "// <<< IranConnect")


def pac_url(port):
    return f"http://127.0.0.1:{port}/proxy.pac"


def _run(*cmd):
    try:
        return subprocess.run(cmd, capture_output=True, text=True, timeout=10).stdout.strip()
    except (OSError, subprocess.TimeoutExpired):
        return ""


def _kde_tools():
    w = shutil.which("kwriteconfig6") or shutil.which("kwriteconfig5")
    r = shutil.which("kreadconfig6") or shutil.which("kreadconfig5")
    return w, r


def _kde_write(key, value):
    w, _ = _kde_tools()
    if not w:
        return
    if value is None or value == "":
        _run(w, "--file", "kioslaverc", "--group", KDE_GROUP, "--key", key, "--delete")
    else:
        _run(w, "--file", "kioslaverc", "--group", KDE_GROUP, "--key", key, str(value))


def _kde_read(key):
    _, r = _kde_tools()
    return _run(r, "--file", "kioslaverc", "--group", KDE_GROUP, "--key", key) if r else ""


def _kde_notify():
    _run("dbus-send", "--type=signal", "/KIO/Scheduler",
         "org.kde.KIO.Scheduler.reparseSlaveConfiguration", "string:")


def _gs_ok():
    return shutil.which("gsettings") and "org.gnome.system.proxy" in _run("gsettings", "list-schemas")


def firefox_profiles():
    roots = ["~/.mozilla/firefox", "~/.var/app/org.mozilla.firefox/.mozilla/firefox",
             "~/.var/app/org.mozilla.firefox/config/mozilla/firefox"]
    found = []
    for root in roots:
        for d in glob.glob(os.path.join(os.path.expanduser(root), "*")):
            if os.path.isfile(os.path.join(d, "prefs.js")):
                found.append(d)
    return found


def _ff_strip(text):
    out, skip = [], False
    for line in text.splitlines():
        if line.strip() in (FF_BEGIN, FF_LEGACY[0]):
            skip = True
            continue
        if line.strip() in (FF_END, FF_LEGACY[1]):
            skip = False
            continue
        if not skip:
            out.append(line)
    return "\n".join(out).rstrip() + ("\n" if out and any(l.strip() for l in out) else "")


def _ff_write(port):
    block = (f"{FF_BEGIN}\n"
             'user_pref("network.proxy.type", 2);\n'
             f'user_pref("network.proxy.autoconfig_url", "{pac_url(port)}");\n'
             'user_pref("network.proxy.failover_direct", true);\n'
             f"{FF_END}\n")
    for d in firefox_profiles():
        path = os.path.join(d, "user.js")
        try:
            old = open(path).read() if os.path.exists(path) else ""
            new = _ff_strip(old) + block
            with open(path, "w") as f:
                f.write(new)
        except OSError as e:
            config.log(f"firefox profile {d}: {e}")


def _ff_remove():
    for d in firefox_profiles():
        path = os.path.join(d, "user.js")
        if not os.path.exists(path):
            continue
        try:
            new = _ff_strip(open(path).read())
            if new.strip():
                open(path, "w").write(new)
            else:
                os.remove(path)
            # user.js only sets prefs; prefs.js keeps the last value, so reset it explicitly
            pj = os.path.join(d, "prefs.js")
            txt = open(pj).read()
            if "network.proxy.autoconfig_url" in txt and "127.0.0.1" in txt:
                lines = [l for l in txt.splitlines() if not (
                    l.startswith('user_pref("network.proxy.type"') or
                    (l.startswith('user_pref("network.proxy.autoconfig_url"') and "127.0.0.1" in l))]
                open(pj, "w").write("\n".join(lines) + "\n")
        except OSError as e:
            config.log(f"firefox profile {d}: {e}")


def backup():
    if os.path.exists(config.SYSPROXY_BACKUP):
        return  # keep the oldest (real) backup
    data = {"kde": {k: _kde_read(k) for k in KDE_KEYS} if _kde_tools()[1] else {}, "gsettings": {}}
    if _gs_ok():
        for schema, key in GS:
            data["gsettings"][f"{schema} {key}"] = _run("gsettings", "get", schema, key)
    config.save_json(config.SYSPROXY_BACKUP, data)


def install(port):
    """Point KDE, GNOME and Firefox at the PAC. Safe to call every start."""
    first = not is_installed(port)
    backup()
    url = pac_url(port)
    if _kde_read("ProxyType") != "2" or _kde_read("Proxy Config Script") != url:
        _kde_write("ProxyType", 2)
        _kde_write("Proxy Config Script", url)
        _kde_notify()
    if _gs_ok():
        _run("gsettings", "set", "org.gnome.system.proxy", "autoconfig-url", url)
        _run("gsettings", "set", "org.gnome.system.proxy", "mode", "auto")
    _ff_write(port)
    if first:
        s = config.load_settings()
        s["pac_installed_at"] = time.time()
        config.save_settings(s)
        config.log(f"browser proxy (PAC) installed -> {url}")
    return first


def uninstall():
    """Restore the settings from before Darvazeh was installed."""
    data = config.load_json(config.SYSPROXY_BACKUP, None) or {
        "kde": {"ProxyType": "0", "Proxy Config Script": ""},
        "gsettings": {"org.gnome.system.proxy mode": "'none'"}}
    for k, v in data.get("kde", {}).items():
        if k == "ProxyType" and v in ("", "2") and "127.0.0.1" in data["kde"].get("Proxy Config Script", "127.0.0.1"):
            v = "0"
        _kde_write(k, v)
    _kde_notify()
    if _gs_ok():
        for sk, v in data.get("gsettings", {}).items():
            schema, key = sk.split(" ", 1)
            if v:
                _run("gsettings", "set", schema, key, v)
    _ff_remove()
    try:
        os.remove(config.SYSPROXY_BACKUP)
    except OSError:
        pass
    s = config.load_settings()
    s.pop("pac_installed_at", None)
    config.save_settings(s)
    config.log("browser proxy removed (previous settings restored)")


def is_installed(port):
    return _kde_read("ProxyType") == "2" and _kde_read("Proxy Config Script") == pac_url(port)


def _proc_start_time(pid):
    """Unix time a process started."""
    try:
        with open(f"/proc/{pid}/stat") as f:
            ticks = int(f.read().rsplit(")", 1)[1].split()[19])
        with open("/proc/stat") as f:
            btime = next(int(l.split()[1]) for l in f if l.startswith("btime"))
        return btime + ticks / os.sysconf("SC_CLK_TCK")
    except (OSError, ValueError, StopIteration, IndexError):
        return None


BROWSERS = {
    # name: (process name, command to start it again)
    "Chrome": ("chrome", ["flatpak", "run", "com.google.Chrome"]),
    "Firefox": ("firefox", ["flatpak", "run", "org.mozilla.firefox"]),
}


def _browser_main_pids(proc):
    pids = []
    for d in os.listdir("/proc"):
        if not d.isdigit():
            continue
        try:
            with open(f"/proc/{d}/cmdline", "rb") as f:
                argv = f.read().split(b"\0")
        except OSError:
            continue
        exe = os.path.basename(argv[0].decode(errors="ignore")) if argv and argv[0] else ""
        args = b" ".join(argv)
        if exe == proc and b"--type=" not in args and b"steam" not in args.lower() \
                and b"iran-profile" not in args and b"--headless" not in args:
            pids.append(int(d))
    return pids


def stale_browsers():
    """Browsers that were already open before the PAC was installed (need one restart)."""
    since = config.load_settings().get("pac_installed_at")
    if not since:
        return []
    out = []
    for name, (proc, _) in BROWSERS.items():
        for pid in _browser_main_pids(proc):
            t = _proc_start_time(pid)
            if t and t < since - 1:
                out.append(name)
                break
    return out


def restart_browser(name):
    """Close the browser gracefully (it saves its tabs) and start it again."""
    proc, cmd = BROWSERS[name]
    pids = _browser_main_pids(proc)
    for pid in pids:
        try:
            os.kill(pid, 15)
        except OSError:
            pass
    for _ in range(50):
        if not any(os.path.exists(f"/proc/{p}") for p in pids):
            break
        time.sleep(0.2)
    time.sleep(1)
    extra = ["--restore-last-session"] if name == "Chrome" else []
    subprocess.Popen(cmd + extra, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, start_new_session=True)
