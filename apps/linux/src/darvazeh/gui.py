"""Darvazeh window (GTK 4, libadwaita when installed). A thin client: the work happens in the background service.

Layout follows the GNOME HIG: one compact window that never scrolls (the connect button, the mode and what
the connection is doing), and a separate Preferences window (Ctrl+,) for settings, servers and the log.
With libadwaita the app follows the system's light/dark style, accent colour and high contrast; without it
the same widgets get a dark stylesheet, so SteamOS and older desktops still work.
"""
import os
import threading
import time

import gi

gi.require_version("Gtk", "4.0")
gi.require_version("Gdk", "4.0")
try:
    gi.require_version("Adw", "1")
    from gi.repository import Adw  # noqa: E402
except (ValueError, ImportError):
    Adw = None
from gi.repository import Gdk, Gio, GLib, Gtk, Pango  # noqa: E402

from . import __version__, client, config  # noqa: E402

APP_ID = "io.github.darvazeh.Darvazeh"
GUI_SETTINGS = os.path.join(config.DATA_DIR, "gui.json")  # settings of this window only (the service has its own)

# Colours come from libadwaita's named colours, so light, dark and high contrast all work.
# Without libadwaita, FALLBACK defines the same names with the dark brand palette.
FALLBACK = """
@define-color window_bg_color #0f1422;
@define-color window_fg_color #e8ecf4;
@define-color headerbar_bg_color #121826;
@define-color card_bg_color #182032;
@define-color card_fg_color #e8ecf4;
@define-color accent_bg_color #2b6cf6;
@define-color accent_color #6ea8ff;
@define-color success_color #3ee69a;
@define-color warning_color #ffc95e;
@define-color dim_fg #9aa5bd;
window { background: @window_bg_color; color: @window_fg_color; }
headerbar { background: @headerbar_bg_color; color: @window_fg_color; box-shadow: none; }
list.boxed-list { background: @card_bg_color; border-radius: 12px; border: 1px solid alpha(white, .06); }
list.boxed-list > row { padding: 0; border-bottom: 1px solid alpha(white, .05); }
list.boxed-list > row:last-child { border-bottom: none; }
.dim-label, .caption { color: @dim_fg; }
.title-1 { font-size: 22px; font-weight: 800; }
.heading { font-weight: 700; }
.caption { font-size: 12px; }
.toast { background: #2a3348; color: white; border-radius: 999px; padding: 8px 18px; margin: 12px; }
.banner { background: alpha(@warning_color, .14); padding: 8px 14px; }
.linked > button:checked { background: @accent_bg_color; color: white; }
"""
FALLBACK_ADW_ONLY = "@define-color dim_fg alpha(@window_fg_color, .7);"

CSS = """
* { font-family: "Vazirmatn", "Noto Sans Arabic UI", "Noto Sans Arabic", "Cantarell", sans-serif; }
.row-box { padding: 10px 14px; min-height: 30px; }

/* power button: the one action, the biggest control */
button.power {
  min-width: 132px; min-height: 132px; border-radius: 999px; padding: 0;
  background: alpha(@window_fg_color, .06); border: 3px solid alpha(@window_fg_color, .14);
  color: alpha(@window_fg_color, .65); box-shadow: none;
  transition: border-color 250ms ease-out, color 250ms ease-out, box-shadow 300ms ease-out, background 300ms;
}
button.power:hover { border-color: alpha(@window_fg_color, .3); color: @window_fg_color; }
button.power:active { background: alpha(@window_fg_color, .12); }
button.power:disabled { opacity: .45; }
button.power.on {
  background: alpha(@success_color, .14); border-color: @success_color; color: @success_color;
  box-shadow: 0 0 0 10px alpha(@success_color, .10), 0 0 48px alpha(@success_color, .30);
}
button.power.busy { border-color: @warning_color; color: @warning_color; animation: pulse 1.4s ease-in-out infinite; }
@keyframes pulse {
  0%   { box-shadow: 0 0 0 0    alpha(@warning_color, .45); }
  70%  { box-shadow: 0 0 0 22px alpha(@warning_color, 0); }
  100% { box-shadow: 0 0 0 0    alpha(@warning_color, 0); }
}
.state-on { color: @success_color; }
.state-busy { color: @warning_color; }
.stat { font-weight: 700; font-feature-settings: "tnum"; }
button:focus-visible, row:focus-visible { outline: 2px solid @accent_color; outline-offset: 2px; }
"""

STATE_TEXT = {"disconnected": "وصل نیستید", "connecting": "در حال اتصال…", "connected": "متصل · IP ایران",
              "offline": "سرویس در دسترس نیست"}

# The server lists name cities in English; show the common ones in Persian.
CITY_FA = {
    "tehran": "تهران", "mashhad": "مشهد", "isfahan": "اصفهان", "esfahan": "اصفهان", "shiraz": "شیراز",
    "tabriz": "تبریز", "karaj": "کرج", "qom": "قم", "ahvaz": "اهواز", "kerman": "کرمان", "rasht": "رشت",
    "yazd": "یزد", "urmia": "ارومیه", "kermanshah": "کرمانشاه", "hamadan": "همدان", "zanjan": "زنجان",
    "arak": "اراک", "ardabil": "اردبیل", "sari": "ساری", "gorgan": "گرگان", "bandar abbas": "بندرعباس",
}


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


def city(name):
    return CITY_FA.get((name or "").strip().lower(), name) if name else "ایران"


def latency(sec):
    """Round-trip time in milliseconds: easier to compare at a glance than fractions of a second."""
    return f"{round((sec or 0) * 1000)} ms"


def ltr(text):
    """Keep IPs/URLs left-to-right inside the RTL layout."""
    return "⁦" + (text or "") + "⁩"


def age_text(age):
    if age > 1e8:
        return "هنوز به‌روز نشده"
    if age < 0.02:
        return "همین الان به‌روز شد"
    return f"{age * 60:.0f} دقیقه پیش به‌روز شد" if age < 1 else f"{age:.1f} ساعت پیش به‌روز شد"


def label(text="", css=None, xalign=None, wrap=False, ellipsize=False):
    lb = Gtk.Label(label=text)
    for c in (css or "").split():
        lb.add_css_class(c)
    if xalign is not None:
        lb.set_xalign(xalign)
    if wrap:
        lb.set_wrap(True)
        lb.set_wrap_mode(Pango.WrapMode.WORD_CHAR)
    if ellipsize:
        lb.set_ellipsize(Pango.EllipsizeMode.END)
    return lb


def load_gui_settings():
    s = {"notify": True}
    s.update(config.load_json(GUI_SETTINGS, {}))
    return s


def boxed_list():
    lb = Gtk.ListBox(selection_mode=Gtk.SelectionMode.NONE)
    lb.add_css_class("boxed-list")
    return lb


def make_row(title, subtitle=None, suffix=None, activatable=False):
    """A list row with a title, an optional dim subtitle and an optional widget at the end (Adw.ActionRow look)."""
    row = Gtk.ListBoxRow(activatable=activatable)
    box = Gtk.Box(spacing=12)
    box.add_css_class("row-box")
    text = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, hexpand=True, valign=Gtk.Align.CENTER, spacing=2)
    row.title = label(title, None, 0, ellipsize=True)
    text.append(row.title)
    row.subtitle = label(subtitle or "", "caption dim-label", 0, ellipsize=True)
    row.subtitle.set_visible(bool(subtitle))
    text.append(row.subtitle)
    box.append(text)
    if suffix is not None:
        suffix.set_valign(Gtk.Align.CENTER)
        box.append(suffix)
    if activatable:
        box.append(Gtk.Image.new_from_icon_name("go-next-symbolic"))  # GTK mirrors it to point left in RTL
    row.set_child(box)
    return row


class Toasts(Gtk.Overlay):
    """Short messages at the bottom of the window: Adw.ToastOverlay when available, a revealer otherwise."""

    def __init__(self, child):
        super().__init__()
        if Adw:
            self.adw = Adw.ToastOverlay(child=child)
            self.set_child(self.adw)
            return
        self.adw = None
        self.set_child(child)
        self.rev = Gtk.Revealer(valign=Gtk.Align.END, halign=Gtk.Align.CENTER,
                                transition_type=Gtk.RevealerTransitionType.SLIDE_UP)
        self.lbl = label("", "toast")
        self.rev.set_child(self.lbl)
        self.add_overlay(self.rev)
        self._timer = 0

    def show(self, text):
        if self.adw:
            self.adw.add_toast(Adw.Toast(title=text, timeout=3))
            return
        self.lbl.set_text(text)
        self.rev.set_reveal_child(True)
        if self._timer:
            GLib.source_remove(self._timer)
        self._timer = GLib.timeout_add_seconds(3, self._hide)

    def _hide(self):
        self.rev.set_reveal_child(False)
        self._timer = 0
        return False


class Window(Gtk.ApplicationWindow):
    def __init__(self, app):
        super().__init__(application=app, title="دروازه")
        self.set_default_size(380, 660)  # fits a 768 px screen and a Steam Deck (800 px) without scrolling
        self.set_size_request(340, 560)
        self.set_icon_name(APP_ID)
        self.st = {}
        self.log_since = 0
        self.log_lines = []
        self._mode_guard = False
        self.last_state = None
        self.user_disconnect = False
        self.prefs = None
        self.gui = load_gui_settings()

        # ---- header bar: title + one primary menu (GNOME HIG)
        bar = Gtk.HeaderBar()
        menu = Gio.Menu()
        menu.append("تنظیمات و سرورها", "app.preferences")
        menu.append("به‌روزرسانی لیست سرورها", "app.update")
        section = Gio.Menu()
        section.append("میانبرهای کیبورد", "app.shortcuts")
        section.append("درباره‌ی دروازه", "app.about")
        menu.append_section(None, section)
        mb = Gtk.MenuButton(icon_name="open-menu-symbolic", menu_model=menu, tooltip_text="منوی اصلی",
                            primary=True)
        mb.update_property([Gtk.AccessibleProperty.LABEL], ["منوی اصلی"])
        bar.pack_end(mb)
        self.set_titlebar(bar)

        outer = Gtk.Box(orientation=Gtk.Orientation.VERTICAL)
        self.toasts = Toasts(outer)
        self.set_child(self.toasts)

        # ---- banner: a browser that started before the proxy was set needs one restart
        if Adw:
            self.banner = Adw.Banner(button_label="ری‌استارت")
            self.banner.connect("button-clicked", self.on_restart_browser)
            outer.append(self.banner)
        else:
            self.banner = Gtk.Revealer()
            bb = Gtk.Box(spacing=10)
            bb.add_css_class("banner")
            self.banner_lbl = label("", None, 0, wrap=True)
            self.banner_lbl.set_hexpand(True)
            bb.append(self.banner_lbl)
            btn = Gtk.Button(label="ری‌استارت", valign=Gtk.Align.CENTER)
            btn.connect("clicked", self.on_restart_browser)
            bb.append(btn)
            self.banner.set_child(bb)
            outer.append(self.banner)

        root = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=14, vexpand=True,
                       margin_top=20, margin_bottom=16, margin_start=18, margin_end=18)
        outer.append(root)

        # ---- the one action
        self.power = Gtk.Button(halign=Gtk.Align.CENTER, margin_top=4)
        self.power.set_child(Gtk.Image(icon_name="system-shutdown-symbolic", pixel_size=48))
        self.power.add_css_class("power")
        self.power.connect("clicked", self.on_power)
        root.append(self.power)

        head = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=4)
        self.state_lbl = label("", "title-1")
        head.append(self.state_lbl)
        self.sub_lbl = label("", "dim-label", wrap=True)
        self.sub_lbl.set_justify(Gtk.Justification.CENTER)
        head.append(self.sub_lbl)
        self.progress = Gtk.ProgressBar(visible=False, margin_top=6, margin_start=40, margin_end=40)
        head.append(self.progress)
        root.append(head)

        # ---- mode: a linked pair, the native GTK segmented control
        seg = Gtk.Box(halign=Gtk.Align.CENTER)
        seg.add_css_class("linked")
        self.rb_ir = Gtk.ToggleButton(label="فقط سایت‌های ایرانی")
        self.rb_all = Gtk.ToggleButton(label="همه‌ی ترافیک")
        self.rb_all.set_group(self.rb_ir)
        self.rb_ir.set_tooltip_text("فقط سایت‌های ایرانی از ایران رد می‌شوند؛ بقیه مستقیم و سریع. (پیشنهادی)")
        self.rb_all.set_tooltip_text("همه‌چیز از ایران رد می‌شود. سایت‌های خارجی ممکن است کند شوند.")
        for b in (self.rb_ir, self.rb_all):
            b.connect("toggled", self.on_mode)
            seg.append(b)
        root.append(seg)

        # ---- what the connection is doing, as a boxed list (it never needs to scroll)
        self.info = boxed_list()
        self.info.connect("row-activated", self.on_info_row)
        loc_end = Gtk.Box(spacing=4)
        self.lat_lbl = label("", "dim-label stat")
        loc_end.append(self.lat_lbl)
        copy = Gtk.Button(icon_name="edit-copy-symbolic", tooltip_text="کپی IP")
        copy.add_css_class("flat")
        copy.update_property([Gtk.AccessibleProperty.LABEL], ["کپی IP"])
        copy.connect("clicked", self.on_copy_ip)
        loc_end.append(copy)
        self.row_loc = make_row("", "", loc_end)
        stats = Gtk.Box(homogeneous=True, hexpand=True)
        self.stat = {}
        for k, title in (("down", "دانلود"), ("up", "آپلود"), ("time", "مدت اتصال")):
            b = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=2)
            v = label("", "stat")
            b.append(v)
            b.append(label(title, "caption dim-label"))
            stats.append(b)
            self.stat[k] = v
        self.row_stats = Gtk.ListBoxRow(activatable=False)
        sb = Gtk.Box()
        sb.add_css_class("row-box")
        sb.append(stats)
        self.row_stats.set_child(sb)
        self.row_servers = make_row("سرورها", None, None, activatable=True)
        for r in (self.row_loc, self.row_stats, self.row_servers):
            self.info.append(r)
        root.append(self.info)

        spacer = Gtk.Box(vexpand=True)
        root.append(spacer)
        note = label("پروکسی‌های رایگان امن نیستند؛ برای بانک، پرداخت و رمز عبور از دروازه استفاده نکن.",
                     "caption dim-label", wrap=True)
        note.set_justify(Gtk.Justification.CENTER)
        root.append(note)

        self.render()
        threading.Thread(target=self._start, daemon=True).start()

    # ------------------------------------------------------------ service I/O
    def _start(self):
        GLib.idle_add(self.set_sub, "در حال راه‌اندازی سرویس…")
        if not client.ensure_service():
            GLib.idle_add(self.set_sub, "سرویس دروازه اجرا نشد. گزارش: ~/.local/share/darvazeh/darvazeh.log")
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

    def post(self, path, done=None, **params):
        def run():
            try:
                res = client.call(path, "POST", **params)
            except Exception as e:
                GLib.idle_add(self.add_log, f"error: {e}")
                res = {"ok": False, "error": str(e)}
            if done:
                GLib.idle_add(done, res)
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
        if self.prefs:
            self.prefs.render(st)
        return False

    def add_log(self, line):
        self.log_lines = (self.log_lines + [line])[-500:]
        if self.prefs:
            self.prefs.add_log(line)
        return False

    def render(self):
        st = self.st
        state = st.get("state", "disconnected")
        self.notify_change(state)
        offline = state not in STATE_TEXT or state == "offline"
        connected = state == "connected"
        for w in (self.power, self.rb_ir, self.rb_all):
            w.set_sensitive(not offline)

        cls = {"connected": "on", "connecting": "busy"}.get(state)
        for c in ("on", "busy"):
            self.power.remove_css_class(c)
        for c in ("state-on", "state-busy"):
            self.state_lbl.remove_css_class(c)
        if cls:
            self.power.add_css_class(cls)
            self.state_lbl.add_css_class("state-" + cls)
        self.state_lbl.set_text(STATE_TEXT.get(state, "اتصال به سرویس…"))
        action = "قطع اتصال" if state in ("connected", "connecting") else "اتصال"
        self.power.set_tooltip_text(action + " (Ctrl+Enter)")
        # an icon means nothing to a screen reader: give the button its action as a name
        self.power.update_property([Gtk.AccessibleProperty.LABEL], [action])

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
            if connected:
                self.sub_lbl.set_text("سایت‌های ایرانی از ایران باز می‌شوند، بقیه مستقیم."
                                      if st.get("mode") == "iran" else "همه‌ی ترافیک از ایران رد می‌شود.")
            elif state == "disconnected":
                self.sub_lbl.set_text("برای اتصال، دکمه را بزن.")
            elif offline:
                self.sub_lbl.set_text("در حال راه‌اندازی دوباره‌ی سرویس پس‌زمینه…")

        if not self._mode_guard and "mode" in st:
            self._mode_guard = True
            (self.rb_all if st["mode"] == "all" else self.rb_ir).set_active(True)
            self._mode_guard = False

        stale = st.get("stale_browsers") or []
        if stale:
            self.banner_name = stale[0]
            text = f"مرورگر {ltr(stale[0])} یک‌بار ری‌استارت لازم دارد."
            if Adw:
                self.banner.set_title(text)
            else:
                self.banner_lbl.set_text(text)
        if Adw:
            self.banner.set_revealed(bool(stale))
        else:
            self.banner.set_reveal_child(bool(stale))

        # info list: the connection rows only while connected, the servers row always
        for r in (self.row_loc, self.row_stats):
            r.set_visible(connected)
        if connected:
            ex = st.get("exit") or {}
            self.row_loc.title.set_text(f"{city(ex.get('city')) if ex.get('city') else 'ایران'}"
                                        + (f" · {ex['isp']}" if ex.get("isp") else ""))
            self.lat_lbl.set_text(latency(ex.get("latency")))
            self.lat_lbl.set_tooltip_text("زمان پاسخ سرور")
            self.row_loc.subtitle.set_text("IP خروجی " + ltr(ex.get("exit_ip") or "?"))
            self.row_loc.subtitle.set_visible(True)
            self.row_loc.set_tooltip_text("سرور: " + (st.get("current") or ""))
            self.stat["down"].set_text(human(st.get("bytes_down", 0)))
            self.stat["up"].set_text(human(st.get("bytes_up", 0)))
            self.stat["time"].set_text(duration(time.time() - st.get("since", time.time())))
        servers = st.get("servers") or []
        self.row_servers.title.set_text("سرورها" if offline else
                                        f"{len(servers)} سرور ایرانی سالم" if servers else "هنوز سرور سالمی پیدا نشده")
        self.row_servers.subtitle.set_text("" if offline else
                                           "در حال به‌روزرسانی…" if st.get("updating") else
                                           age_text(st.get("pool_age_hours", 1e9)))
        self.row_servers.subtitle.set_visible(not offline)

    def notify_change(self, state):
        """Tell the user about connection changes they did not see happen (window hidden or in the background)."""
        prev, self.last_state = self.last_state, state
        if prev is None or prev == state or self.is_active() or not self.gui.get("notify", True):
            return
        if state == "connected" and prev == "connecting":
            n = Gio.Notification.new("دروازه وصل شد")
            n.set_body("سایت‌های ایرانی حالا با IP ایران باز می‌شوند.")
        elif state == "disconnected" and prev == "connected" and not self.user_disconnect:
            n = Gio.Notification.new("اتصال دروازه قطع شد")
            n.set_body("برای اتصال دوباره، دروازه را باز کن.")
            n.set_priority(Gio.NotificationPriority.HIGH)
        else:
            return
        n.set_default_action("app.show")
        self.get_application().send_notification("state", n)

    # ------------------------------------------------------------ actions
    def on_power(self, _b=None):
        if not self.power.get_sensitive():
            return
        if self.st.get("state") in ("connected", "connecting"):
            self.user_disconnect = True
            self.post("/api/disconnect")
        else:
            self.user_disconnect = False
            self.st["state"] = "connecting"
            self.st["progress"] = (0, 0, "در حال پیدا کردن بهترین سرور…")
            self.render()
            self.post("/api/connect")

    def on_mode(self, btn):
        if self._mode_guard or not btn.get_active():
            return
        self.post("/api/mode", v="all" if btn is self.rb_all else "iran")

    def on_info_row(self, _lb, row):
        if row is self.row_servers:
            self.open_prefs("servers")

    def on_copy_ip(self, _b):
        ip = (self.st.get("exit") or {}).get("exit_ip")
        if ip:
            self.get_clipboard().set(ip)
            self.toasts.show("IP کپی شد")

    def on_restart_browser(self, *_):
        self.post("/api/restart_browser", name=getattr(self, "banner_name", "Chrome"))
        self.toasts.show("مرورگر دوباره باز می‌شود؛ تب‌ها برمی‌گردند.")

    def open_prefs(self, page="general"):
        if not self.prefs:
            self.prefs = Preferences(self)
            self.prefs.connect("close-request", self._prefs_closed)
            self.prefs.render(self.st)
        self.prefs.stack.set_visible_child_name(page)
        self.prefs.present()

    def _prefs_closed(self, *_):
        self.prefs = None
        return False


class Preferences(Gtk.Window):
    """Settings, servers and the log, in their own window so the main one stays small."""

    def __init__(self, main):
        super().__init__(application=main.get_application(), transient_for=main, title="تنظیمات",
                         default_width=440, default_height=560)
        self.main = main
        self.servers_sig = None
        bar = Gtk.HeaderBar()
        self.stack = Gtk.Stack(transition_type=Gtk.StackTransitionType.CROSSFADE)
        bar.set_title_widget(Gtk.StackSwitcher(stack=self.stack))
        self.set_titlebar(bar)
        self.toasts = Toasts(self.stack)
        self.set_child(self.toasts)
        ctl = Gtk.ShortcutController()
        ctl.add_shortcut(Gtk.Shortcut(trigger=Gtk.ShortcutTrigger.parse_string("Escape|<Control>w"),
                                      action=Gtk.NamedAction.new("window.close")))
        self.add_controller(ctl)

        # ---- general
        page = self._page()
        page.append(label("اتصال", "heading", 0))
        lb = boxed_list()
        self.auto_sw = Gtk.Switch()
        self.auto_sw.connect("state-set", lambda _s, on: self.main.post("/api/auto_connect", v="1" if on else "0")
                             and False)
        lb.append(make_row("اتصال خودکار", "وقتی سرویس بالا می‌آید، مثلاً بعد از روشن شدن دستگاه", self.auto_sw))
        page.append(lb)
        page.append(label("پنجره", "heading", 0))
        lb = boxed_list()
        self.notify_sw = Gtk.Switch(active=main.gui.get("notify", True))
        self.notify_sw.connect("state-set", self.on_notify)
        lb.append(make_row("اعلان‌ها", "وقتی وصل شد یا اتصال ناگهان قطع شد", self.notify_sw))
        page.append(lb)
        page.append(label("پروکسی‌های رایگان امن نیستند؛ برای بانک، پرداخت و رمز عبور از دروازه استفاده نکن.",
                          "caption dim-label", 0, wrap=True))
        self.stack.add_titled(self._scroll(page), "general", "عمومی")

        # ---- servers
        page = self._page()
        top = Gtk.Box(spacing=8)
        tb = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, hexpand=True)
        self.srv_title = label("", "heading", 0)
        tb.append(self.srv_title)
        self.srv_age = label("", "caption dim-label", 0)
        tb.append(self.srv_age)
        top.append(tb)
        self.upd_btn = Gtk.Button(label="به‌روزرسانی", valign=Gtk.Align.CENTER, tooltip_text="F5")
        self.upd_btn.connect("clicked", lambda *_: self.main.post("/api/update"))
        top.append(self.upd_btn)
        page.append(top)
        self.srv_hint = label("", "caption dim-label", 0, wrap=True)
        page.append(self.srv_hint)
        self.listbox = boxed_list()
        self.listbox.connect("row-activated", self.on_row)
        page.append(self.listbox)
        page.append(label("سرور خودت", "heading", 0))
        add = Gtk.Box(spacing=8)
        add.add_css_class("linked")
        self.add_entry = Gtk.Entry(placeholder_text="socks5://1.2.3.4:1080", hexpand=True)
        self.add_entry.set_direction(Gtk.TextDirection.LTR)
        self.add_entry.update_property([Gtk.AccessibleProperty.LABEL], ["آدرس سرور خودت"])
        self.add_entry.connect("activate", self.on_add)
        add.append(self.add_entry)
        self.add_btn = Gtk.Button(label="افزودن")
        self.add_btn.add_css_class("suggested-action")
        self.add_btn.connect("clicked", self.on_add)
        add.append(self.add_btn)
        page.append(add)
        page.append(label("socks5، socks4 یا http. در به‌روزرسانی بعدی تست می‌شود.", "caption dim-label", 0, wrap=True))
        self.stack.add_titled(self._scroll(page), "servers", "سرورها")

        # ---- log
        page = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=10, margin_top=12, margin_bottom=12,
                       margin_start=12, margin_end=12)
        self.logbuf = Gtk.TextBuffer()
        self.logbuf.set_text("\n".join(main.log_lines) + ("\n" if main.log_lines else ""))
        self.logview = Gtk.TextView(buffer=self.logbuf, editable=False, cursor_visible=False, monospace=True,
                                    wrap_mode=Gtk.WrapMode.WORD_CHAR, top_margin=8, bottom_margin=8,
                                    left_margin=8, right_margin=8)
        self.logview.set_direction(Gtk.TextDirection.LTR)
        sc = Gtk.ScrolledWindow(vexpand=True, child=self.logview)
        sc.add_css_class("card")
        page.append(sc)
        btns = Gtk.Box(spacing=8, halign=Gtk.Align.END)
        b = Gtk.Button(label="باز کردن پوشه")
        b.connect("clicked", lambda *_: self.get_application().activate_action("open-log", None))
        btns.append(b)
        b = Gtk.Button(label="کپی گزارش")
        b.connect("clicked", self.on_copy_log)
        btns.append(b)
        page.append(btns)
        self.stack.add_titled(page, "log", "گزارش")

    def _page(self):
        return Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=10, margin_top=18, margin_bottom=18,
                       margin_start=18, margin_end=18)

    def _scroll(self, child):
        clamp = Gtk.Box(orientation=Gtk.Orientation.VERTICAL)
        clamp.append(child)
        return Gtk.ScrolledWindow(hscrollbar_policy=Gtk.PolicyType.NEVER, child=clamp)

    def render(self, st):
        if "auto_connect" in st and self.auto_sw.get_active() != st["auto_connect"]:
            self.auto_sw.set_active(st["auto_connect"])
        offline = st.get("state") not in ("disconnected", "connecting", "connected")
        connected = st.get("state") == "connected"
        servers = st.get("servers") or []
        self.srv_title.set_text(f"{len(servers)} سرور ایرانی سالم" if servers else "هنوز سرور سالمی پیدا نشده")
        self.srv_age.set_text("در حال به‌روزرسانی…" if st.get("updating") else age_text(st.get("pool_age_hours", 1e9)))
        self.upd_btn.set_sensitive(not offline and not st.get("updating"))
        self.srv_hint.set_text("روی یک سرور بزن تا از آن استفاده شود." if connected
                               else "بعد از اتصال می‌توانی سرور را عوض کنی.")
        sig = (tuple(s["url"] for s in servers), st.get("current"), connected)
        if sig != self.servers_sig:
            self.servers_sig = sig
            self.fill_servers(servers, st.get("current"), connected)

    def fill_servers(self, servers, current, connected):
        while (row := self.listbox.get_first_child()) is not None:
            self.listbox.remove(row)
        for s in servers[:60]:
            using = s["url"] == current
            suffix = Gtk.Box(spacing=8)
            if using:
                suffix.append(Gtk.Image(icon_name="object-select-symbolic", tooltip_text="در حال استفاده"))
            suffix.append(label(latency(s.get("latency")), "dim-label stat"))
            row = make_row(city(s.get("city")) + (" · " + s["isp"] if s.get("isp") else ""), ltr(s["url"]), suffix,
                           activatable=False)
            row.set_activatable(connected and not using)
            row.url = s["url"]
            self.listbox.append(row)
        if not servers:
            self.listbox.append(make_row("لیست خالی است", "«به‌روزرسانی» را بزن تا سرورها دوباره تست شوند."))

    def on_row(self, _lb, row):
        if getattr(row, "url", None) and self.main.st.get("state") == "connected":
            self.main.post("/api/use", url=row.url)
            self.toasts.show("سرور عوض شد")

    def on_add(self, _w):
        url = self.add_entry.get_text().strip()
        if not url:
            return self.toasts.show("اول آدرس سرور را بنویس")
        self.add_btn.set_sensitive(False)

        def done(res):
            self.add_btn.set_sensitive(True)
            if res.get("ok"):
                self.add_entry.set_text("")
                self.add_entry.remove_css_class("error")
                self.toasts.show("اضافه شد؛ در به‌روزرسانی بعدی تست می‌شود")
            else:  # keep what the user typed so they can fix it
                self.add_entry.add_css_class("error")
                self.toasts.show("آدرس درست نیست. مثل socks5://IP:پورت")
            return False
        self.main.post("/api/add", done=done, url=url)

    def on_notify(self, _sw, on):
        self.main.gui["notify"] = on
        config.save_json(GUI_SETTINGS, self.main.gui)
        return False

    def add_log(self, line):
        self.logbuf.insert(self.logbuf.get_end_iter(), line + "\n")
        self.logview.scroll_to_iter(self.logbuf.get_end_iter(), 0, False, 0, 0)

    def on_copy_log(self, _b):
        self.get_clipboard().set(self.logbuf.get_text(self.logbuf.get_start_iter(), self.logbuf.get_end_iter(), False))
        self.toasts.show("گزارش کپی شد")


SHORTCUTS = [("<Control>Return", "اتصال یا قطع اتصال"), ("<Control>comma", "تنظیمات و سرورها"),
             ("F5", "به‌روزرسانی لیست سرورها"), ("<Control>w", "بستن پنجره (سرویس روشن می‌ماند)"),
             ("<Control>question", "میانبرهای کیبورد")]


def shortcuts_window(parent):
    items = "".join(
        f'<child><object class="GtkShortcutsShortcut"><property name="accelerator">{GLib.markup_escape_text(a)}</property>'
        f'<property name="title">{t}</property></object></child>' for a, t in SHORTCUTS)
    ui = ('<interface><object class="GtkShortcutsWindow" id="w"><property name="modal">1</property><child>'
          '<object class="GtkShortcutsSection"><child><object class="GtkShortcutsGroup">'
          f'<property name="title">دروازه</property>{items}</object></child></object></child></object></interface>')
    win = Gtk.Builder.new_from_string(ui, -1).get_object("w")
    win.set_transient_for(parent)
    return win


def main():
    config.ensure_dir()
    Gtk.Widget.set_default_direction(Gtk.TextDirection.RTL)
    app = (Adw.Application if Adw else Gtk.Application)(application_id=APP_ID)

    def action(name, cb, accels=()):
        act = Gio.SimpleAction.new(name, None)
        act.connect("activate", lambda *_: cb())
        app.add_action(act)
        if accels:
            app.set_accels_for_action(f"app.{name}", list(accels))

    def win():
        return next((w for w in app.get_windows() if isinstance(w, Window)), None)

    def about():
        if Adw and hasattr(Adw, "AboutDialog"):
            d = Adw.AboutDialog(application_name="دروازه", application_icon=APP_ID, version=__version__,
                                comments="سایت‌های ایرانی از هر جای دنیا، با IP ایران.",
                                website="https://github.com/darvazeh/darvazeh", license_type=Gtk.License.MIT_X11,
                                issue_url="https://github.com/darvazeh/darvazeh/issues")
            d.present(win())
        else:
            Gtk.AboutDialog(transient_for=win(), modal=True, program_name="دروازه", logo_icon_name=APP_ID,
                            version=__version__, comments="سایت‌های ایرانی از هر جای دنیا، با IP ایران.",
                            website="https://github.com/darvazeh/darvazeh", license_type=Gtk.License.MIT_X11).present()

    def open_log():
        Gio.AppInfo.launch_default_for_uri(GLib.filename_to_uri(config.DATA_DIR, None), None)

    def setup(a):
        prov = Gtk.CssProvider()
        css = CSS + (FALLBACK_ADW_ONLY if Adw else FALLBACK)
        prov.load_from_string(css) if hasattr(prov, "load_from_string") else prov.load_from_data(css.encode())
        Gtk.StyleContext.add_provider_for_display(Gdk.Display.get_default(), prov,
                                                  Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)
        if Adw:  # follow the system: light, dark and high contrast
            Adw.StyleManager.get_default().set_color_scheme(Adw.ColorScheme.DEFAULT)
        else:
            Gtk.Settings.get_default().set_property("gtk-application-prefer-dark-theme", True)
        action("show", lambda: (win() or Window(a)).present())
        action("toggle", lambda: win() and win().on_power(), ["<Control>Return"])
        action("update", lambda: win() and win().post("/api/update"), ["F5", "<Control>r"])
        action("preferences", lambda: win() and win().open_prefs(), ["<Control>comma"])
        action("shortcuts", lambda: shortcuts_window(win()).present(), ["<Control>question"])
        action("open-log", open_log)
        action("about", about)
        # closing the window never disconnects: the service keeps running in the background
        a.set_accels_for_action("window.close", ["<Control>w", "<Control>q"])

    app.connect("startup", setup)
    app.connect("activate", lambda a: (win() or Window(a)).present())
    app.run([])


if __name__ == "__main__":
    main()
