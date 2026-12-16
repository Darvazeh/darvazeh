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

# Brand "Firouzeh": turquoise, lapis, gold and chalk, with a faint girih pattern. The brand colours are set as
# libadwaita's named colours, so every standard widget picks them up; a light and a dark set follow the
# system style. In high contrast mode the brand steps aside and the system colours are used unchanged.
BRAND = {
    "dark": {"window_bg_color": "#0e2a3a", "window_fg_color": "#f4efe2", "view_bg_color": "#0b2331",
             "headerbar_bg_color": "#0e2a3a", "headerbar_fg_color": "#f4efe2", "headerbar_backdrop_color": "#0e2a3a",
             "card_bg_color": "alpha(white, .06)", "card_fg_color": "#f4efe2",
             "popover_bg_color": "#123447", "popover_fg_color": "#f4efe2", "dialog_bg_color": "#0e2a3a",
             "accent_bg_color": "#1a9e9a", "accent_fg_color": "#ffffff", "accent_color": "#5fe0d6",
             "success_color": "#5fe0d6", "warning_color": "#e9c46a", "dim_fg": "#a9c3cc",
             "brand_gold": "#e9c46a", "brand_knob_off": "#14315f", "brand_knob_on": "#f4efe2",
             "brand_border": "alpha(#e9c46a, .22)"},
    "light": {"window_bg_color": "#f6f1e6", "window_fg_color": "#10293a", "view_bg_color": "#fffdf8",
              "headerbar_bg_color": "#f6f1e6", "headerbar_fg_color": "#10293a", "headerbar_backdrop_color": "#f6f1e6",
              "card_bg_color": "#ffffff", "card_fg_color": "#10293a",
              "popover_bg_color": "#fffdf8", "popover_fg_color": "#10293a", "dialog_bg_color": "#f6f1e6",
              "accent_bg_color": "#1a9e9a", "accent_fg_color": "#ffffff", "accent_color": "#0b6e6a",
              "success_color": "#0b6e6a", "warning_color": "#8a6418", "dim_fg": "#5b6f78",
              "brand_gold": "#8a6418", "brand_knob_off": "#ffffff", "brand_knob_on": "#ffffff",
              "brand_border": "alpha(#8a6418, .22)"},
}
GIRIH = ('<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56"><g fill="none" stroke="{c}" stroke-width="1">'
         '<rect x="14" y="14" width="28" height="28"/><rect x="14" y="14" width="28" height="28" transform="rotate(45 28 28)"/>'
         '<circle cx="28" cy="28" r="6"/><path d="M0 0L14 14M56 0L42 14M0 56L14 42M56 56L42 42"/></g></svg>')
GIRIH_STROKE = {"dark": "rgba(233,196,106,0.06)", "light": "rgba(138,100,24,0.08)"}
# The gate: a Persian pointed arch (the app icon's shape), turquoise with a gold doorway.
GATE = ('<svg xmlns="http://www.w3.org/2000/svg" width="96" height="96" viewBox="0 0 24 24">'
        '<path d="M4 22V13C4 8.5 8 6 12 2C16 6 20 8.5 20 13V22Z" fill="{arch}"/>'
        '<path d="M8.5 22V14.5C8.5 12.3 10.4 10.7 12 9C13.6 10.7 15.5 12.3 15.5 14.5V22Z" fill="{door}"/></svg>')
GATE_ON = ("#1a9e9a", "#e9c46a")
GATE_OFF = {"dark": ("#3d5a7a", "#0e2a3a"), "light": ("#9fb1b9", "#ffffff")}


def brand_css(scheme):
    c = BRAND[scheme]
    css = "".join(f"@define-color {k} {v};\n" for k, v in c.items())
    girih = os.path.join(config.DATA_DIR, f"girih-{scheme}.svg")
    try:
        with open(girih, "w") as f:
            f.write(GIRIH.format(c=GIRIH_STROKE[scheme]))
        css += f'window.main {{ background-image: url("file://{girih}"); background-repeat: repeat; }}\n'
    except OSError:
        pass
    return css + """
window.main, window.prefs { background-color: @window_bg_color; color: @window_fg_color; }
headerbar { background: @headerbar_bg_color; color: @headerbar_fg_color; box-shadow: none; }
list.boxed-list { background: @card_bg_color; color: @card_fg_color; border-radius: 14px; border: 1px solid @brand_border; }
list.boxed-list > row { padding: 0; border-bottom: 1px solid @brand_border; background: transparent; }
list.boxed-list > row:last-child { border-bottom: none; }
.dim-label, .caption { color: @dim_fg; opacity: 1; }
"""


# Without libadwaita these classes don't exist, so give them the basics.
FALLBACK = """
.heading { font-weight: 700; }
.caption { font-size: 12px; }
.toast { background: #123447; color: white; border-radius: 999px; padding: 8px 18px; margin: 12px; }
.banner { background: alpha(@warning_color, .16); padding: 8px 14px; }
"""

CSS = """
* { font-family: "Vazirmatn", "Noto Sans Arabic UI", "Noto Sans Arabic", "Cantarell", sans-serif; }
.wordmark { font-family: "Lalezar", "Vazirmatn", sans-serif; font-size: 20px; }
.row-box { padding: 10px 14px; min-height: 30px; }

/* the one action: a big switch whose knob is the gate */
button.gate-switch {
  min-width: 184px; min-height: 76px; padding: 8px; border-radius: 999px;
  background: alpha(@window_fg_color, .08); border: 1px solid @brand_border; box-shadow: none;
  transition: background 250ms ease-out, box-shadow 300ms ease-out;
}
button.gate-switch:hover { background: alpha(@window_fg_color, .12); }
button.gate-switch:checked {
  background: @accent_bg_color;
  box-shadow: 0 0 44px alpha(@accent_bg_color, .55), inset 0 0 0 1px alpha(@brand_gold, .45);
}
button.gate-switch:disabled { opacity: .45; }
button.gate-switch.busy { animation: pulse 1.4s ease-in-out infinite; }
@keyframes pulse {
  0%   { box-shadow: 0 0 0 0    alpha(@brand_gold, .45); }
  70%  { box-shadow: 0 0 0 20px alpha(@brand_gold, 0); }
  100% { box-shadow: 0 0 0 0    alpha(@brand_gold, 0); }
}
.knob { min-width: 76px; min-height: 76px; border-radius: 999px; background: @brand_knob_off;
        box-shadow: 0 6px 18px rgba(0,0,0,.25); }
button.gate-switch:checked .knob { background: @brand_knob_on; }

.state-word { font-size: 46px; font-weight: 900; }
.state-on { color: @accent_color; }
.state-busy { color: @brand_gold; }
.tile { background: @card_bg_color; border: 1px solid @brand_border; border-radius: 14px; padding: 10px 6px; }
.mode > button { border-radius: 999px; padding: 4px 14px; }
.mode > button:checked { background: alpha(@accent_bg_color, .18); color: @accent_color;
                         box-shadow: inset 0 0 0 1px alpha(@brand_gold, .5); }
.stat { font-weight: 700; font-feature-settings: "tnum"; }
button:focus-visible, row:focus-visible { outline: 2px solid @accent_color; outline-offset: 2px; }
"""

STATE_TEXT = {"disconnected": "خاموش", "connecting": "در حال اتصال…", "connected": "وصل",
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


def gate_picture(size, colors):
    """The gate logo as a picture. SVG needs gdk-pixbuf's SVG loader; without it, a stock icon stands in."""
    arch, door = colors
    try:
        tex = Gdk.Texture.new_from_bytes(GLib.Bytes.new(GATE.format(arch=arch, door=door).encode()))
        return Gtk.Image(paintable=tex, pixel_size=size)  # Image keeps the exact size; a Picture would grow
    except Exception:
        return Gtk.Image(icon_name="network-vpn-symbolic", pixel_size=size)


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
        self.add_css_class("main")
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
        brand = Gtk.Box(spacing=8)
        brand.append(gate_picture(22, GATE_ON))
        brand.append(label("دروازه", "wordmark"))
        bar.set_title_widget(brand)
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

        # ---- state in one big word, then the one action: a switch whose knob is the gate
        head = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=6, margin_top=18)
        self.state_lbl = label("", "state-word")
        head.append(self.state_lbl)
        self.sub_lbl = label("", "dim-label", wrap=True)
        self.sub_lbl.set_justify(Gtk.Justification.CENTER)
        head.append(self.sub_lbl)
        self.progress = Gtk.ProgressBar(visible=False, margin_top=6, margin_start=48, margin_end=48)
        head.append(self.progress)
        root.append(head)

        self.power = Gtk.ToggleButton(halign=Gtk.Align.CENTER, margin_top=6, margin_bottom=4)
        self.power.add_css_class("gate-switch")
        track = Gtk.Box()
        self.knob = Gtk.Box(halign=Gtk.Align.START, valign=Gtk.Align.CENTER, hexpand=True)
        self.power.set_vexpand(False)
        self.power.set_valign(Gtk.Align.CENTER)
        self.knob.add_css_class("knob")
        self.knob_on = gate_picture(40, GATE_ON)
        self.knob_off = gate_picture(40, GATE_OFF["dark"])
        for pic in (self.knob_on, self.knob_off):
            pic.set_halign(Gtk.Align.CENTER)
            pic.set_valign(Gtk.Align.CENTER)
            pic.set_hexpand(True)  # centres the logo in the knob; the knob itself does not expand
            self.knob.append(pic)
        track.append(self.knob)
        self.power.set_child(track)
        self._power_guard = False
        self.power.connect("toggled", self.on_power)
        root.append(self.power)

        # ---- mode: a linked pair, the native GTK segmented control
        seg = Gtk.Box(halign=Gtk.Align.CENTER, spacing=6)
        seg.add_css_class("mode")
        self.rb_ir = Gtk.ToggleButton(label="فقط سایت‌های ایرانی")
        self.rb_all = Gtk.ToggleButton(label="همه‌ی ترافیک")
        self.rb_all.set_group(self.rb_ir)
        self.rb_ir.set_tooltip_text("فقط سایت‌های ایرانی از ایران رد می‌شوند؛ بقیه مستقیم و سریع. (پیشنهادی)")
        self.rb_all.set_tooltip_text("همه‌چیز از ایران رد می‌شود. سایت‌های خارجی ممکن است کند شوند.")
        for b in (self.rb_ir, self.rb_all):
            b.connect("toggled", self.on_mode)
            seg.append(b)
        root.append(seg)

        # ---- what the connection is doing (it never needs to scroll)
        self.tiles = Gtk.Box(homogeneous=True, spacing=8)
        self.stat = {}
        for k, title in (("ping", "پینگ"), ("down", "دانلود"), ("time", "زمان")):
            b = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=2)
            b.add_css_class("tile")
            v = label("", "stat")
            b.append(v)
            b.append(label(title, "caption dim-label"))
            self.tiles.append(b)
            self.stat[k] = v
        root.append(self.tiles)

        self.info = boxed_list()
        self.info.connect("row-activated", self.on_info_row)
        copy = Gtk.Button(icon_name="edit-copy-symbolic", tooltip_text="کپی IP")
        copy.add_css_class("flat")
        copy.update_property([Gtk.AccessibleProperty.LABEL], ["کپی IP"])
        copy.connect("clicked", self.on_copy_ip)
        self.row_loc = make_row("", "", copy)
        self.row_servers = make_row("سرورها", None, None, activatable=True)
        for r in (self.row_loc, self.row_servers):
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
        self.power.remove_css_class("busy")
        for c in ("state-on", "state-busy"):
            self.state_lbl.remove_css_class(c)
        if cls:
            self.state_lbl.add_css_class("state-" + cls)
        if state == "connecting":
            self.power.add_css_class("busy")
        on = state in ("connected", "connecting")
        self._power_guard = True
        self.power.set_active(on)
        self._power_guard = False
        # the knob slides to the end when on (left in RTL), like any switch
        self.knob.set_halign(Gtk.Align.END if on else Gtk.Align.START)
        self.knob_on.set_visible(on)
        self.knob_off.set_visible(not on)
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
                ex = st.get("exit") or {}
                # starts with a Persian word, so the line stays right-to-left
                self.sub_lbl.set_text("با IP ایران" + (f"، از {city(ex['city'])}" if ex.get("city") else ""))
            elif state == "disconnected":
                self.sub_lbl.set_text("یک لمس تا ایران")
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
        self.tiles.set_visible(connected)
        self.row_loc.set_visible(connected)
        if connected:
            ex = st.get("exit") or {}
            self.row_loc.title.set_text(f"{city(ex.get('city')) if ex.get('city') else 'ایران'}"
                                        + (f" · {ex['isp']}" if ex.get("isp") else ""))
            self.row_loc.subtitle.set_text("خروجی: " + ltr(ex.get("exit_ip") or "?"))
            self.row_loc.subtitle.set_visible(True)
            self.row_loc.set_tooltip_text("سرور: " + (st.get("current") or ""))
            self.stat["ping"].set_text(latency(ex.get("latency")))
            self.stat["down"].set_text(human(st.get("bytes_down", 0)))
            self.stat["time"].set_text(duration(time.time() - st.get("since", time.time())))
            self.tiles.set_tooltip_text("آپلود: " + human(st.get("bytes_up", 0)))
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
            n.set_body("برای اتصال دوباره، دروازه را باز کن و سوییچ را بزن.")
            n.set_priority(Gio.NotificationPriority.HIGH)
        else:
            return
        n.set_default_action("app.show")
        self.get_application().send_notification("state", n)

    # ------------------------------------------------------------ actions
    def on_power(self, _b=None):
        if self._power_guard or not self.power.get_sensitive():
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
        self.add_css_class("prefs")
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


def load_css(provider, css):
    if hasattr(provider, "load_from_string"):
        provider.load_from_string(css)
    else:
        provider.load_from_data(css.encode(), -1)


def add_css(display, css):
    prov = Gtk.CssProvider()
    load_css(prov, css)
    Gtk.StyleContext.add_provider_for_display(display, prov, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)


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
        display = Gdk.Display.get_default()
        add_css(display, CSS + ("" if Adw else FALLBACK))
        brand = Gtk.CssProvider()
        Gtk.StyleContext.add_provider_for_display(display, brand, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION + 1)

        def restyle(*_):
            if Adw:
                sm = Adw.StyleManager.get_default()
                scheme = "dark" if sm.get_dark() else "light"
                css = "" if sm.get_high_contrast() else brand_css(scheme)  # high contrast: system colours only
            else:
                scheme, css = "dark", brand_css("dark")
            load_css(brand, css)
            w = win()
            if w:
                if w.knob_off.get_paintable():
                    w.knob_off.set_from_paintable(gate_picture(40, GATE_OFF[scheme]).get_paintable())

        if Adw:  # follow the system: light, dark and high contrast
            sm = Adw.StyleManager.get_default()
            sm.set_color_scheme(Adw.ColorScheme.DEFAULT)
            sm.connect("notify::dark", restyle)
            sm.connect("notify::high-contrast", restyle)
        else:
            Gtk.Settings.get_default().set_property("gtk-application-prefer-dark-theme", True)
        restyle()
        a.restyle = restyle
        action("show", lambda: activate(a))
        action("toggle", lambda: win() and win().on_power(), ["<Control>Return"])
        action("update", lambda: win() and win().post("/api/update"), ["F5", "<Control>r"])
        action("preferences", lambda: win() and win().open_prefs(), ["<Control>comma"])
        action("shortcuts", lambda: shortcuts_window(win()).present(), ["<Control>question"])
        action("open-log", open_log)
        action("about", about)
        # closing the window never disconnects: the service keeps running in the background
        a.set_accels_for_action("window.close", ["<Control>w", "<Control>q"])

    app.connect("startup", setup)
    def activate(a):
        w = win()
        if not w:
            w = Window(a)
            a.restyle()  # pick the knob for the current style
        w.present()

    app.connect("activate", activate)
    app.run([])


if __name__ == "__main__":
    main()
