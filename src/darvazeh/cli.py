"""Command line:

    darvazeh service       run the background service (systemd starts this)
    darvazeh connect       connect
    darvazeh disconnect    disconnect
    darvazeh status        show status
    darvazeh update        refresh and test the server list
    darvazeh list          show working servers
    darvazeh off           stop the service and give browsers their old proxy settings back
"""
import json
import signal
import subprocess
import sys
import threading
import time

from . import client, sysproxy


def run_service():
    from .controller import Controller
    ctl = Controller(lambda k, d: print(d, flush=True) if k == "log" else None)
    try:
        ctl.start()
    except OSError as e:
        print(f"Port {ctl.relay.port} is busy (already running?): {e}", file=sys.stderr)
        return 1
    done = threading.Event()
    signal.signal(signal.SIGTERM, lambda *_: done.set())
    signal.signal(signal.SIGINT, lambda *_: done.set())
    done.wait()
    ctl.shutdown()
    return 0


def main(argv):
    cmd = argv[0] if argv else "help"
    if cmd == "service":
        return run_service()
    if cmd == "off":
        subprocess.run(["systemctl", "--user", "disable", "--now", client.UNIT], capture_output=True)
        sysproxy.uninstall()
        print("Service stopped, browser proxy settings restored.")
        return 0
    if cmd not in ("connect", "disconnect", "status", "update", "list"):
        print(__doc__)
        return 0
    if not client.ensure_service():
        print("Could not start the Darvazeh service. See ~/.local/share/darvazeh/darvazeh.log")
        return 1
    if cmd == "connect":
        client.call("/api/connect", "POST")
        last = None
        while True:
            s = client.call("/api/status")
            msg = (s.get("progress") or [0, 0, ""])[2]
            if msg and msg != last:
                print(msg)
                last = msg
            if s["state"] != "connecting":
                break
            time.sleep(0.5)
        print("Connected:", s["exit"] if s["state"] == "connected" else "FAILED")
        return 0 if s["state"] == "connected" else 1
    if cmd == "disconnect":
        client.call("/api/disconnect", "POST")
        print("Disconnected.")
    elif cmd == "status":
        s = client.call("/api/status")
        s["servers"] = len(s["servers"])
        print(json.dumps(s, indent=2, ensure_ascii=False))
    elif cmd == "update":
        client.call("/api/update", "POST")
        time.sleep(1)
        while client.call("/api/status")["updating"]:
            p = client.call("/api/status")["progress"]
            if p:
                print("\r" + p[2].ljust(60), end="", flush=True)
            time.sleep(1)
        print("\nDone.")
    elif cmd == "list":
        for e in client.call("/api/status")["servers"]:
            print(f"{e['url']:<30} {e.get('city') or '':<12} {(e.get('isp') or '')[:30]:<30} {e.get('latency')}s")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
