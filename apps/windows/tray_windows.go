//go:build windows

package main

import (
	"embed"
	"log"
	"reflect"
	"strings"
	"sync"
	"time"

	"fyne.io/systray"
)

//go:embed icons/*.ico
var icons embed.FS

const (
	repoURL  = "https://github.com/darvazeh/darvazeh"
	issueURL = "https://github.com/darvazeh/darvazeh/issues/new/choose"
)

// Tray is the menu next to the Windows clock. Every action goes through the
// local API; the menu is rebuilt from /api/status once a second.
type Tray struct {
	Client  *Client
	Service *Service
	Exe     string
	Dir     string // %LOCALAPPDATA%\Darvazeh: logs and small UI state
	// OpenOnStart opens the window once the tray is up (first run, or started by hand).
	OpenOnStart bool

	mu    sync.Mutex
	view  View
	set   bool
	light bool // taskbar theme the icon was drawn for

	open, state, detail, power       *systray.MenuItem
	modeIran, modeAll                *systray.MenuItem
	servers, update, add, restart    *systray.MenuItem
	serverSlots                      []*systray.MenuItem
	slotURL                          []string
	autoConnect, startup, about, bug *systray.MenuItem
	quit                             *systray.MenuItem
}

func runTray(t *Tray) { systray.Run(t.onReady, t.onExit) }

// icon returns an embedded .ico. The "off" glyph has a light and a dark
// variant that follow the taskbar theme; on and connecting are coloured.
func icon(name string) []byte {
	if name == IconOff {
		name = "off-dark"
		if taskbarLight() {
			name = "off-light"
		}
	}
	b, err := icons.ReadFile("icons/" + name + ".ico")
	if err != nil {
		log.Print(err)
	}
	return b
}

func (t *Tray) onReady() {
	systray.SetIcon(icon(IconOff))
	systray.SetTooltip("Darvazeh")

	// Left click opens the window, right click this menu (the Windows convention).
	systray.SetOnTapped(t.showWindowUI)
	t.open = systray.AddMenuItem("باز کردن دروازه", "")
	systray.AddSeparator()
	t.state = systray.AddMenuItem("در حال راه‌اندازی سرویس…", "")
	t.state.Disable()
	t.detail = systray.AddMenuItem("", "")
	t.detail.Disable()
	t.detail.Hide()
	t.power = systray.AddMenuItem("اتصال", "پروکسی‌های رایگان امن نیستند؛ برای بانک و رمز عبور استفاده نکن.")
	t.restart = systray.AddMenuItem("", "مرورگری که قبل از نصب باز بوده یک‌بار باید ری‌استارت شود")
	t.restart.Hide()
	systray.AddSeparator()

	t.modeIran = systray.AddMenuItemCheckbox("فقط سایت‌های ایرانی (پیشنهادی)", "فقط سایت‌های ایرانی از ایران رد می‌شوند؛ بقیه مستقیم و سریع", true)
	t.modeAll = systray.AddMenuItemCheckbox("همه‌ی ترافیک", "همه‌چیز از ایران رد می‌شود؛ سایت‌های خارجی ممکن است کند شوند", false)
	systray.AddSeparator()

	t.servers = systray.AddMenuItem("سرورها", "")
	for i := 0; i < maxServers; i++ {
		it := t.servers.AddSubMenuItemCheckbox("", "برای استفاده از این سرور کلیک کن", false)
		it.Hide()
		t.serverSlots = append(t.serverSlots, it)
	}
	t.slotURL = make([]string, maxServers)
	t.servers.AddSeparator()
	t.update = t.servers.AddSubMenuItem("به‌روزرسانی لیست", "لیست سرورها را دوباره دانلود و تست کن")
	t.add = t.servers.AddSubMenuItem("افزودن سرور از کلیپ‌بورد", "یک آدرس مثل socks5://1.2.3.4:1080 را کپی کن و این را بزن")
	systray.AddSeparator()

	t.autoConnect = systray.AddMenuItemCheckbox("اتصال خودکار وقتی سرویس شروع می‌شود", "", false)
	t.startup = systray.AddMenuItemCheckbox("اجرا با ورود به ویندوز", "", startupEnabled())
	t.about = systray.AddMenuItem("درباره‌ی دروازه", repoURL)
	t.bug = systray.AddMenuItem("گزارش مشکل", issueURL)
	systray.AddSeparator()
	t.quit = systray.AddMenuItem("خروج", "دروازه بسته می‌شود و مرورگرها مستقیم وصل می‌شوند")

	go t.handleClicks()
	go waitForShowRequests(t.showWindowUI)
	if t.OpenOnStart {
		t.showWindowUI()
	}
	for i := range t.serverSlots {
		go t.handleServer(i)
	}
	go t.poll()
}

func (t *Tray) onExit() { t.Service.Stop() }

// post calls the API without blocking the menu.
func (t *Tray) post(name string, kv ...string) {
	go func() {
		if _, err := t.Client.Post(name, kv...); err != nil {
			log.Printf("%s: %v", name, err)
		}
		t.refresh()
	}()
}

func (t *Tray) current() View {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.view
}

func (t *Tray) handleClicks() {
	for {
		select {
		case <-t.open.ClickedCh:
			t.showWindowUI()
		case <-t.power.ClickedCh:
			if t.current().Icon == IconOff {
				t.post("connect")
			} else {
				t.post("disconnect")
			}
		case <-t.modeIran.ClickedCh:
			t.post("mode", "v", "iran")
		case <-t.modeAll.ClickedCh:
			t.post("mode", "v", "all")
		case <-t.update.ClickedCh:
			t.post("update")
		case <-t.add.ClickedCh:
			t.addFromClipboard()
		case <-t.restart.ClickedCh:
			if name := t.current().StaleBrowser; name != "" {
				t.post("restart_browser", "name", name)
			}
		case <-t.autoConnect.ClickedCh:
			v := "1"
			if t.current().AutoConnect {
				v = "0"
			}
			t.post("auto_connect", "v", v)
		case <-t.startup.ClickedCh:
			if err := setStartup(!startupEnabled(), t.Exe); err != nil {
				log.Print(err)
			}
			t.syncStartup()
		case <-t.about.ClickedCh:
			openURL(repoURL)
		case <-t.bug.ClickedCh:
			openURL(issueURL)
		case <-t.quit.ClickedCh:
			closeWindowUI()
			systray.Quit()
			return
		}
	}
}

func (t *Tray) handleServer(i int) {
	for range t.serverSlots[i].ClickedCh {
		t.mu.Lock()
		u, canUse := t.slotURL[i], t.view.CanUse
		t.mu.Unlock()
		if u == "" {
			continue
		}
		if !canUse {
			message("اول وصل شو، بعد سرور را انتخاب کن.", false)
			continue
		}
		t.post("use", "url", u)
	}
}

func (t *Tray) addFromClipboard() {
	u := strings.TrimSpace(clipboardText())
	if !ValidServerURL(u) {
		message("اول آدرس سرور را کپی کن، مثلاً:\nsocks5://1.2.3.4:1080\nsocks4://… یا http://… هم قبول است.", true)
		return
	}
	go func() {
		ok, err := t.Client.Post("add", "url", u)
		switch {
		case err != nil:
			message("سرویس دروازه جواب نداد. چند ثانیه بعد دوباره امتحان کن.", true)
		case !ok:
			message("این آدرس قبول نشد:\n"+LTR(u), true)
		default:
			message("سرور اضافه شد و تست می‌شود:\n"+LTR(u), false)
		}
		t.refresh()
	}()
}

// poll keeps darvazehd running and the menu up to date.
func (t *Tray) poll() {
	t.Service.Ensure()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for n := 1; ; n++ {
		if n%5 == 0 {
			t.Service.Ensure()
		}
		t.refresh()
		<-tick.C
	}
}

func (t *Tray) refresh() {
	st, err := t.Client.Status()
	t.apply(MakeView(st, err == nil))
}

func (t *Tray) apply(v View) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.set && reflect.DeepEqual(v, t.view) && taskbarLight() == t.light {
		return
	}
	first, old := !t.set, t.view
	t.view, t.set = v, true

	light := taskbarLight()
	if first || v.Icon != old.Icon || light != t.light {
		t.light = light
		systray.SetIcon(icon(v.Icon))
	}
	systray.SetTooltip(v.Tooltip)
	t.state.SetTitle(v.StateLine)
	if v.DetailLine == "" {
		t.detail.Hide()
	} else {
		t.detail.SetTitle(v.DetailLine)
		t.detail.Show()
	}
	t.power.SetTitle(v.PowerTitle)
	enable(t.power, v.PowerEnabled)
	check(t.modeIran, v.ModeIran)
	check(t.modeAll, !v.ModeIran)
	check(t.autoConnect, v.AutoConnect)
	enable(t.modeIran, v.PowerEnabled)
	enable(t.modeAll, v.PowerEnabled)
	enable(t.autoConnect, v.PowerEnabled)
	enable(t.update, v.CanUpdate)
	enable(t.add, v.PowerEnabled)
	if v.StaleBrowser == "" {
		t.restart.Hide()
	} else {
		t.restart.SetTitle("ری‌استارت " + LTR(v.StaleBrowser) + " تا از دروازه استفاده کند")
		t.restart.Show()
	}

	t.servers.SetTitle(v.ServersTitle)
	for i, slot := range t.serverSlots {
		if i < len(v.Servers) {
			s := v.Servers[i]
			t.slotURL[i] = s.URL
			slot.SetTitle(s.Title)
			check(slot, s.Current)
			slot.Show()
		} else {
			t.slotURL[i] = ""
			slot.Hide()
		}
	}
}

// syncStartup shows whether Darvazeh starts with Windows.
func (t *Tray) syncStartup() { check(t.startup, startupEnabled()) }

func check(it *systray.MenuItem, on bool) {
	if on {
		it.Check()
	} else {
		it.Uncheck()
	}
}

func enable(it *systray.MenuItem, on bool) {
	if on {
		it.Enable()
	} else {
		it.Disable()
	}
}
