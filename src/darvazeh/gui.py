"""Darvazeh window (GTK 4). A thin client: the real work happens in the background service."""
import threading
import time

import gi

gi.require_version("Gtk", "4.0")
gi.require_version("Gdk", "4.0")
from gi.repository import Gdk, GLib, Gtk, Pango  # noqa: E402

from . import client, config  # noqa: E402

APP_ID = "io.github.darvazeh.Darvazeh"

CSS = """
* { font-family: "Noto Sans", "Noto Kufi Arabic", sans-serif; }
window.ic { background: linear-gradient(170deg, #121826 0%, #0b0f17 60%, #090c12 100%); color: #e8ecf4; }

.title     { font-size: 17px; font-weight: 700; color: #f2f5fb; }
.subtitle  { font-size: 11px; color: #7f8aa3; }
.muted     { color: #7f8aa3; font-size: 12px; }
.tiny      { color: #5f6a82; font-size: 11px; }

/* --- power button --------------------------------------------------- */
button.power {
  min-width: 168px; min-height: 168px; border-radius: 999px; padding: 0;
  background: radial-gradient(circle, #1d2536 0%, #151b28 70%);
  border: 3px solid #2a3348; color: #8792ab; font-size: 58px;
  box-shadow: 0 10px 40px rgba(0,0,0,.45);
  transition: all 300ms ease;
}
button.power:hover { border-color: #3a4560; color: #c3cbdc; }
button.power.on {
  background: radial-gradient(circle, #1a4a37 0%, #12301f 70%);
  border-color: #2fd38a; color: #7dffc1;
  box-shadow: 0 0 0 10px rgba(47,211,138,.10), 0 0 60px rgba(47,211,138,.35);
}
button.power.busy {
  border-color: #f2b544; color: #ffd27a;
  animation: pulse 1.4s ease-in-out infinite;
}
@keyframes pulse {
  0%   { box-shadow: 0 0 0 0   rgba(242,181,68,.45); }
  70%  { box-shadow: 0 0 0 22px rgba(242,181,68,0); }
  100% { box-shadow: 0 0 0 0   rgba(242,181,68,0); }
}

.state     { font-size: 22px; font-weight: 700; }
.state.on  { color: #3ee69a; }
.state.busy{ color: #ffc95e; }
.state.off { color: #c9d1e2; }

/* --- segmented mode switch ------------------------------------------ */
.segment { background: #161c29; border-radius: 12px; padding: 4px; border: 1px solid #222a3b; }
.segment button {
  background: transparent; border: none; box-shadow: none; border-radius: 9px;
  padding: 8px 14px; color: #8f9ab2; font-weight: 600;
}
.segment button:checked { background: #2b3550; color: #ffffff; }

/* --- cards ----------------------------------------------------------- */
.card {
  background: rgba(255,255,255,.035); border: 1px solid rgba(255,255,255,.06);
  border-radius: 16px; padding: 14px 16px;
}
.k   { color: #7f8aa3; font-size: 12px; }
.v   { color: #eef2f9; font-size: 13px; font-weight: 600; }
.big { font-size: 15px; font-weight: 700; color: #ffffff; }
.stat-v { font-size: 15px; font-weight: 700; color: #ffffff; }
.stat-k { font-size: 11px; color: #7f8aa3; }
.dot-on { color: #3ee69a; }

.banner {
  background: rgba(242,181,68,.10); border: 1px solid rgba(242,181,68,.35);
  border-radius: 14px; padding: 10px 14px; color: #ffd98c;
}

button.pill {
  background: #232c40; color: #dfe5f1; border: 1px solid #2f3a53; border-radius: 10px;
  padding: 6px 14px; box-shadow: none; font-weight: 600;
}
button.pill:hover { background: #2c3750; }
button.accent { background: #2b6cf6; border-color: #2b6cf6; color: white; }
button.accent:hover { background: #3a7bff; }

expander title { color: #c9d1e2; font-weight: 600; }
list.servers { background: transparent; }
list.servers row { border-radius: 10px; padding: 8px 10px; }
list.servers row:hover { background: rgba(255,255,255,.05); }
list.servers row.current { background: rgba(47,211,138,.10); }
entry { background: #161c29; border: 1px solid #262f42; border-radius: 10px; color: #e8ecf4; padding: 6px 10px; }
textview, textview text { background: #0e131d; color: #9aa6bf; font-family: monospace; font-size: 11px; }
progressbar trough { background: #1b2232; min-height: 6px; border-radius: 6px; }
progressbar progress { background: #ffc95e; min-height: 6px; border-radius: 6px; }
switch { background: #2a3348; border: none; border-radius: 999px; min-width: 44px; min-height: 24px; padding: 2px; }
switch:checked { background: #2fd38a; }
switch slider { background: #ffffff; border-radius: 999px; min-width: 20px; min-height: 20px; border: none; box-shadow: none; }
"""

STATE_TEXT = {"disconnected": "وصل نیستید", "connecting": "در حال اتصال…", "connected": "متصل · IP ایران"}


def human(n):
    for unit in ("B", "KB", "MB", "GB"):
        if n < 1024:
            return f"{n:.0f} {unit}" if unit == "B" else f"{n:.1f} {unit}"
        n /= 1024
    return f"{n:.1f} TB"


def duration(sec):
    sec = int(sec)
    h, m, s = sec // 3600, sec % 3600 // 60, sec % 60
    return f"{h}:{m:02}:{s:02}" if h else f"{m:02}:{s:02}"


def ltr(text):
    """Keep IPs/URLs left-to-right inside the RTL layout."""
    return "⁦" + (text or "") + "⁩"


def label(text="", css=None, xalign=None, wrap=False):
    lb = Gtk.Label(label=text)
    for c in (css or "").split():
        lb.add_css_class(c)
    if xalign is not None:
        lb.set_xalign(xalign)
    if wrap:
        lb.set_wrap(True)
        lb.set_justify(Gtk.Justification.CENTER)
    return lb


class Window(Gtk.ApplicationWindow):
    def __init__(self, app):
        super().__init__(application=app, title="Darvazeh")
        self.add_css_class("ic")
        self.set_default_size(440, 800)
        self.set_icon_name(APP_ID)
        self.st = {}
        self.log_since = 0
        self.servers_sig = None
        self._mode_guard = False

        scroll = Gtk.ScrolledWindow(hscrollbar_policy=Gtk.PolicyType.NEVER)
        self.set_child(scroll)
        root = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=16,
                       margin_top=18, margin_bottom=18, margin_start=22, margin_end=22)
        scroll.set_child(root)

        # ---- header
        head = Gtk.Box(spacing=10)
        icon = Gtk.Image.new_from_icon_name(APP_ID)
        icon.set_pixel_size(28)
        head.append(icon)
        tbox = Gtk.Box(orientation=Gtk.Orientation.VERTICAL)
        tbox.append(label("Darvazeh", "title", 0))
        tbox.append(label("دروازه · سایت‌های ایرانی از هر جای دنیا", "subtitle", 0))
        head.append(tbox)
        root.append(head)

        # ---- power
        self.power = Gtk.Button(label="⏻", halign=Gtk.Align.CENTER, margin_top=14)
        self.power.add_css_class("power")
        self.power.connect("clicked", self.on_power)
        root.append(self.power)
        self.state_lbl = label("", "state off")
        root.append(self.state_lbl)
        self.sub_lbl = label("", "muted", wrap=True)
        root.append(self.sub_lbl)
        self.progress = Gtk.ProgressBar(visible=False)
        root.append(self.progress)

        # ---- mode segment
        seg = Gtk.Box(halign=Gtk.Align.CENTER)
        seg.add_css_class("segment")
        self.rb_ir = Gtk.ToggleButton(label="فقط سایت‌های ایرانی")
        self.rb_all = Gtk.ToggleButton(label="همه‌ی ترافیک")
        self.rb_all.set_group(self.rb_ir)
        self.rb_ir.set_tooltip_text("فقط سایت‌های ایرانی از ایران رد می‌شوند؛ بقیه مستقیم و سریع. (پیشنهادی)")
        self.rb_all.set_tooltip_text("همه‌چیز از ایران رد می‌شود. سایت‌های خارجی ممکن است کند شوند.")
        for b in (self.rb_ir, self.rb_all):
            b.connect("toggled", self.on_mode)
            seg.append(b)
        root.append(seg)

        # ---- banner (browsers that need one restart)
        self.banner = Gtk.Box(spacing=10, visible=False)
        self.banner.add_css_class("banner")
        self.banner_lbl = label("", None, 0, False)
        self.banner_lbl.set_wrap(True)
        self.banner_lbl.set_hexpand(True)
        self.banner.append(self.banner_lbl)
        self.banner_btn = Gtk.Button(label="ری‌استارت", valign=Gtk.Align.CENTER)
        self.banner_btn.add_css_class("pill")
        self.banner_btn.connect("clicked", self.on_restart_browser)
        self.banner.append(self.banner_btn)
        root.append(self.banner)

        # ---- connection card
        self.card = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=12, visible=False)
        self.card.add_css_class("card")
        top = Gtk.Box(spacing=10)
        top.append(label("●", "dot-on"))
        self.loc_lbl = label("", "big", 0)
        self.loc_lbl.set_hexpand(True)
        top.append(self.loc_lbl)
        self.ping_lbl = label("", "muted")
        top.append(self.ping_lbl)
        self.card.append(top)
        grid = Gtk.Grid(column_spacing=14, row_spacing=6)
        self.kv = {}
        for i, (k, title) in enumerate([("ip", "IP"), ("isp", "اپراتور"), ("server", "سرور")]):
            grid.attach(label(title, "k", 0), 0, i, 1, 1)
            v = label("", "v", 0)
            v.set_ellipsize(Pango.EllipsizeMode.END)
            v.set_hexpand(True)
            grid.attach(v, 1, i, 1, 1)
            self.kv[k] = v
        self.card.append(grid)
        stats = Gtk.Box(homogeneous=True)
        self.stat = {}
        for k, title in (("down", "دانلود"), ("up", "آپلود"), ("time", "مدت اتصال")):
            b = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=2)
            v = label("", "stat-v")
            b.append(v)
            b.append(label(title, "stat-k"))
            stats.append(b)
            self.stat[k] = v
        self.card.append(stats)
        root.append(self.card)

        # ---- servers
        srv = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=8)
        srv.add_css_class("card")
        sh = Gtk.Box(spacing=8)
        self.srv_title = label("", "v", 0)
        self.srv_title.set_hexpand(True)
        sh.append(self.srv_title)
        self.upd_btn = Gtk.Button(label="به‌روزرسانی لیست")
        self.upd_btn.add_css_class("pill")
        self.upd_btn.connect("clicked", lambda *_: self.post("/api/update"))
        sh.append(self.upd_btn)
        srv.append(sh)
        self.srv_age = label("", "tiny", 0)
        srv.append(self.srv_age)
        exp = Gtk.Expander(label="نمایش سرورها")
        self.listbox = Gtk.ListBox(selection_mode=Gtk.SelectionMode.NONE)
        self.listbox.add_css_class("servers")
        self.listbox.connect("row-activated", self.on_row)
        lb_scroll = Gtk.ScrolledWindow(min_content_height=200, max_content_height=260,
                                       hscrollbar_policy=Gtk.PolicyType.NEVER, propagate_natural_height=True)
        lb_scroll.set_child(self.listbox)
        exp_box = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=8, margin_top=8)
        exp_box.append(lb_scroll)
        add = Gtk.Box(spacing=8)
        self.add_entry = Gtk.Entry(placeholder_text="سرور خودت: socks5://1.2.3.4:1080", hexpand=True)
        self.add_entry.set_direction(Gtk.TextDirection.LTR)
        add.append(self.add_entry)
        add_btn = Gtk.Button(label="افزودن")
        add_btn.add_css_class("pill")
        add_btn.connect("clicked", self.on_add)
        add.append(add_btn)
        exp_box.append(add)
        exp.set_child(exp_box)
        srv.append(exp)
        root.append(srv)

        # ---- settings + log
        opt = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=10)
        opt.add_css_class("card")
        row = Gtk.Box(spacing=10)
        row.append(label("اتصال خودکار بعد از روشن شدن دستگاه", "v", 0))
        row.get_first_child().set_hexpand(True)
        self.auto_sw = Gtk.Switch(valign=Gtk.Align.CENTER)
        self.auto_sw.connect("state-set", self.on_auto)
        row.append(self.auto_sw)
        opt.append(row)
        lexp = Gtk.Expander(label="گزارش")
        self.logbuf = Gtk.TextBuffer()
        self.logview = Gtk.TextView(buffer=self.logbuf, editable=False, cursor_visible=False,
                                    wrap_mode=Gtk.WrapMode.WORD_CHAR)
        self.logview.set_direction(Gtk.TextDirection.LTR)
        lsc = Gtk.ScrolledWindow(min_content_height=140, margin_top=8)
        lsc.set_child(self.logview)
        lexp.set_child(lsc)
        opt.append(lexp)
        root.append(opt)

        root.append(label("⚠ پروکسی‌های رایگان امن نیستند؛ برای بانک و رمز عبور استفاده نکن.", "tiny", wrap=True))

        self.render()
        threading.Thread(target=self._start, daemon=True).start()

    # ------------------------------------------------------------ service I/O
    def _start(self):
        GLib.idle_add(self.set_sub, "در حال راه‌اندازی سرویس…")
        if not client.ensure_service():
            GLib.idle_add(self.set_sub, "سرویس Darvazeh اجرا نشد. گزارش: ~/.local/share/darvazeh/darvazeh.log")
            return
        GLib.idle_add(self.set_sub, "")
        while True:
            try:
                st = client.call("/api/status", timeout=4)
                logs = client.call("/api/log", timeout=4, since=self.log_since) if st["log_seq"] > self.log_since else []
                self.log_since = st["log_seq"]
                GLib.idle_add(self.apply, st, logs)
            except Exception:
                GLib.idle_add(self.apply, {"state": "offline"}, [])
                client.ensure_service(wait=3)
            time.sleep(1)

    def post(self, path, **params):
        def run():
            try:
                client.call(path, "POST", **params)
            except Exception as e:
                GLib.idle_add(self.add_log, f"error: {e}")
        threading.Thread(target=run, daemon=True).start()

    def set_sub(self, text):
        self.sub_lbl.set_text(text)
        return False

    # ------------------------------------------------------------ rendering
    def apply(self, st, logs):
        self.st = st
        for line in logs:
            self.add_log(line)
        self.render()
        return False

    def add_log(self, line):
        self.logbuf.insert(self.logbuf.get_end_iter(), line + "\n")
        self.logview.scroll_to_iter(self.logbuf.get_end_iter(), 0, False, 0, 0)
        return False

    def render(self):
        st = self.st
        state = st.get("state", "disconnected")
        cls = {"connected": "on", "connecting": "busy"}.get(state, "off")
        for c in ("on", "busy", "off"):
            self.power.remove_css_class(c)
            self.state_lbl.remove_css_class(c)
        self.power.add_css_class(cls)
        self.state_lbl.add_css_class(cls)
        self.state_lbl.set_text(STATE_TEXT.get(state, "اتصال به سرویس…"))
        self.power.set_tooltip_text("قطع اتصال" if state != "disconnected" else "اتصال")

        prog = st.get("progress")
        if prog and (state == "connecting" or st.get("updating")):
            d, t, msg = prog
            self.progress.set_visible(True)
            if t:
                self.progress.set_fraction(d / t)
            else:
                self.progress.pulse()
            self.sub_lbl.set_text(msg)
        else:
            self.progress.set_visible(False)
            if state == "connected":
                self.sub_lbl.set_text("سایت‌های ایرانی از ایران باز می‌شوند، بقیه مستقیم."
                                      if st.get("mode") == "iran" else "همه‌ی ترافیک از ایران رد می‌شود.")
            elif state == "disconnected":
                self.sub_lbl.set_text("برای اتصال، دکمه را بزن.")

        if not self._mode_guard and "mode" in st:
            self._mode_guard = True
            (self.rb_all if st["mode"] == "all" else self.rb_ir).set_active(True)
            self._mode_guard = False
        if "auto_connect" in st and self.auto_sw.get_active() != st["auto_connect"]:
            self.auto_sw.set_active(st["auto_connect"])

        stale = st.get("stale_browsers") or []
        self.banner.set_visible(bool(stale))
        if stale:
            self.banner_name = stale[0]
            self.banner_lbl.set_text(f"{stale[0]} از قبل باز بوده. یک‌بار ری‌استارتش کن تا از Darvazeh استفاده کند "
                                     "(تب‌ها دوباره باز می‌شوند).")
            self.banner_btn.set_label(f"ری‌استارت {stale[0]}")

        self.card.set_visible(state == "connected")
        if state == "connected":
            ex = st.get("exit") or {}
            self.loc_lbl.set_text(f"ایران · {ex.get('city') or 'نامشخص'}")
            self.ping_lbl.set_text(f"{ex.get('latency') or 0:.1f}s")
            self.kv["ip"].set_text(ltr(ex.get("exit_ip") or "?"))
            self.kv["isp"].set_text(ex.get("isp") or "—")
            self.kv["server"].set_text(ltr(st.get("current") or ""))
            self.stat["down"].set_text(human(st.get("bytes_down", 0)))
            self.stat["up"].set_text(human(st.get("bytes_up", 0)))
            self.stat["time"].set_text(duration(time.time() - st.get("since", time.time())))

        servers = st.get("servers") or []
        self.srv_title.set_text(f"{len(servers)} سرور ایرانیِ سالم")
        age = st.get("pool_age_hours", 1e9)
        self.srv_age.set_text("هنوز آپدیت نشده" if age > 1e8 else "آپدیت: همین الان" if age < 0.02 else
                              f"آپدیت: {age * 60:.0f} دقیقه پیش" if age < 1 else f"آپدیت: {age:.1f} ساعت پیش")
        self.upd_btn.set_sensitive(not st.get("updating"))
        sig = (tuple(s["url"] for s in servers), st.get("current"))
        if sig != self.servers_sig:
            self.servers_sig = sig
            self.fill_servers(servers, st.get("current"))

    def fill_servers(self, servers, current):
        while (row := self.listbox.get_first_child()) is not None:
            self.listbox.remove(row)
        for s in servers:
            row = Gtk.ListBoxRow()
            row.url = s["url"]
            box = Gtk.Box(spacing=10)
            name = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, hexpand=True)
            name.append(label(f"{s.get('city') or 'ایران'}" + (" · در حال استفاده" if s["url"] == current else ""),
                              "v", 0))
            sub = label(ltr(s["url"]) + "  " + (s.get("isp") or ""), "tiny", 0)
            sub.set_ellipsize(Pango.EllipsizeMode.END)
            name.append(sub)
            box.append(name)
            box.append(label(f"{s.get('latency') or 0:.1f}s", "muted"))
            row.set_child(box)
            if s["url"] == current:
                row.add_css_class("current")
            row.set_tooltip_text("برای استفاده از این سرور کلیک کن")
            self.listbox.append(row)

    # ------------------------------------------------------------ actions
    def on_power(self, _b):
        if self.st.get("state") in ("connected", "connecting"):
            self.post("/api/disconnect")
        else:
            self.st["state"] = "connecting"
            self.st["progress"] = (0, 0, "در حال پیدا کردن بهترین سرور…")
            self.render()
            self.post("/api/connect")

    def on_mode(self, btn):
        if self._mode_guard or not btn.get_active():
            return
        self.post("/api/mode", v="all" if btn is self.rb_all else "iran")

    def on_auto(self, _sw, on):
        self.post("/api/auto_connect", v="1" if on else "0")
        return False

    def on_row(self, _lb, row):
        if self.st.get("state") == "connected":
            self.post("/api/use", url=row.url)
        else:
            self.add_log("اول وصل شو، بعد روی سرور کلیک کن.")

    def on_add(self, _b):
        self.post("/api/add", url=self.add_entry.get_text().strip())
        self.add_entry.set_text("")

    def on_restart_browser(self, _b):
        self.post("/api/restart_browser", name=getattr(self, "banner_name", "Chrome"))
        self.banner.set_visible(False)


def main():
    config.ensure_dir()
    Gtk.Widget.set_default_direction(Gtk.TextDirection.RTL)
    app = Gtk.Application(application_id=APP_ID)

    def activate(a):
        prov = Gtk.CssProvider()
        prov.load_from_string(CSS)
        Gtk.StyleContext.add_provider_for_display(Gdk.Display.get_default(), prov,
                                                  Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)
        Gtk.Settings.get_default().set_property("gtk-application-prefer-dark-theme", True)
        win = a.get_active_window() or Window(a)
        win.present()

    app.connect("activate", activate)
    # closing the window does NOT disconnect: the service keeps running in the background
    app.run([])


if __name__ == "__main__":
    main()
