//go:build windows

package main

import (
	_ "embed"
	"encoding/base64"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/darvazeh/darvazeh/core"
	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	//go:embed ui/index.html
	uiHTML string
	//go:embed ui/logo.svg
	logoSVG []byte
)

// page is the window's HTML with the logo inlined (the page has no file access).
func page() string {
	return strings.Replace(uiHTML, "{{LOGO}}", "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString(logoSVG), 1)
}

// Window size in device-independent pixels (96 DPI).
const (
	winWidth  = 400
	winHeight = 720
)

var (
	dwmapi                = windows.NewLazySystemDLL("dwmapi.dll")
	dwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	getDpiForWindow       = user32.NewProc("GetDpiForWindow")
	setWindowPos          = user32.NewProc("SetWindowPos")
	systemParametersInfo  = user32.NewProc("SystemParametersInfoW")
	setForegroundWindow   = user32.NewProc("SetForegroundWindow")
	showWindow            = user32.NewProc("ShowWindow")
	loadImage             = user32.NewProc("LoadImageW")
	sendMessage           = user32.NewProc("SendMessageW")
	postMessage           = user32.NewProc("PostMessageW")
	getWindowRect         = user32.NewProc("GetWindowRect")
)

const (
	dwmUseImmersiveDark = 20
	dwmWindowCornerPref = 33
	dwmCornerRound      = 2
	spiGetWorkArea      = 0x0030
	swpNoSize           = 0x0001
	swpNoZOrder         = 0x0004
	swpNoActivate       = 0x0010
	swRestore           = 9
	wmSetIcon           = 0x0080
	wmClose             = 0x0010
	imageIcon           = 1
	lrLoadFromFile      = 0x0010
	lrDefaultSize       = 0x0040
	iconSmall, iconBig  = 0, 1
	defaultDPI          = 96
)

var (
	windowMu    sync.Mutex
	openWindow  webview2.WebView
	windowHwnd  uintptr
	appIconPath string
)

// showWindowUI opens the Darvazeh window, or brings it to the front if it is
// already open. It returns at once; the window runs on its own thread.
func (t *Tray) showWindowUI() {
	windowMu.Lock()
	if openWindow != nil {
		hwnd := windowHwnd
		windowMu.Unlock()
		_, _, _ = showWindow.Call(hwnd, swRestore)
		_, _, _ = setForegroundWindow.Call(hwnd)
		return
	}
	windowMu.Unlock()
	go t.runWindow()
}

// closeWindowUI closes the window if it is open.
func closeWindowUI() {
	windowMu.Lock()
	hwnd := windowHwnd
	windowMu.Unlock()
	if hwnd != 0 {
		_, _, _ = postMessage.Call(hwnd, wmClose, 0, 0)
	}
}

func (t *Tray) runWindow() {
	// A Win32 window belongs to the thread that made it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(os.Getenv("LOCALAPPDATA"), "Darvazeh", "WebView2"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: "Darvazeh", Width: winWidth, Height: winHeight,
		},
	})
	if w == nil {
		log.Print("WebView2 is not available")
		message("برای باز کردن پنجره‌ی Darvazeh، Microsoft Edge WebView2 Runtime لازم است.\nاز منوی آیکون کنار ساعت هم می‌توانی همه‌کار را انجام دهی.", true)
		openURL("https://go.microsoft.com/fwlink/p/?LinkId=2124703")
		return
	}
	hwnd := uintptr(w.Window())
	windowMu.Lock()
	openWindow, windowHwnd = w, hwnd
	windowMu.Unlock()
	defer func() {
		windowMu.Lock()
		openWindow, windowHwnd = nil, 0
		windowMu.Unlock()
		w.Destroy()
	}()

	dpi, _, _ := getDpiForWindow.Call(hwnd)
	if dpi == 0 {
		dpi = defaultDPI
	}
	w.SetSize(int(winWidth*dpi/defaultDPI), int(winHeight*dpi/defaultDPI), webview2.HintFixed)
	styleWindow(hwnd)
	placeNearTray(hwnd)

	t.bind(w)
	w.SetHtml(page())
	_, _, _ = setForegroundWindow.Call(hwnd)
	w.Run()
}

// bind gives the page the few calls it needs. The page never talks to the
// API itself: Go adds the X-Darvazeh header and skips the proxy.
func (t *Tray) bind(w webview2.WebView) {
	must := func(err error) {
		if err != nil {
			log.Print(err)
		}
	}
	tipDone := filepath.Join(t.Dir, "tray-tip-done")
	must(w.Bind("darvazehStatus", func() map[string]any {
		st, err := t.Client.Status()
		_, tipErr := os.Stat(tipDone)
		return map[string]any{
			"alive": err == nil, "status": st, "startup": startupEnabled(),
			"version": core.Version, "showTip": os.IsNotExist(tipErr),
		}
	}))
	must(w.Bind("darvazehDismissTip", func() { _ = os.WriteFile(tipDone, nil, 0o644) }))
	must(w.Bind("darvazehCopy", func(text string) bool { return setClipboardText(text) == nil }))
	must(w.Bind("darvazehOpenLogs", func() { openURL(t.Dir) }))
	must(w.Bind("darvazehPost", func(name string, key string, value string) bool {
		var ok bool
		var err error
		if key == "" {
			ok, err = t.Client.Post(name)
		} else {
			ok, err = t.Client.Post(name, key, value)
		}
		if err != nil {
			log.Printf("%s: %v", name, err)
		}
		go t.refresh()
		return ok && err == nil
	}))
	must(w.Bind("darvazehSetStartup", func(on bool) bool {
		if err := setStartup(on, t.Exe); err != nil {
			log.Print(err)
		}
		go t.syncStartup()
		return startupEnabled()
	}))
	must(w.Bind("darvazehOpen", func(u string) {
		if u == repoURL || u == issueURL {
			openURL(u)
		}
	}))
	must(w.Bind("darvazehClose", func() { closeWindowUI() }))
	must(w.Bind("darvazehRestartService", func() { t.Service.Ensure() }))
}

// styleWindow gives the window the Windows 11 look: rounded corners, the
// app icon and a dark title bar when Windows uses dark mode.
func styleWindow(hwnd uintptr) {
	if dark := darkMode(); dark {
		on := uint32(1)
		_, _, _ = dwmSetWindowAttribute.Call(hwnd, dwmUseImmersiveDark, uintptr(unsafe.Pointer(&on)), 4)
	}
	pref := uint32(dwmCornerRound)
	_, _, _ = dwmSetWindowAttribute.Call(hwnd, dwmWindowCornerPref, uintptr(unsafe.Pointer(&pref)), 4)

	if p := appIcon(); p != "" {
		path, _ := windows.UTF16PtrFromString(p)
		for _, which := range []uintptr{iconSmall, iconBig} {
			h, _, _ := loadImage.Call(0, uintptr(unsafe.Pointer(path)), imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize)
			if h != 0 {
				_, _, _ = sendMessage.Call(hwnd, wmSetIcon, which, h)
			}
		}
	}
}

// appIcon writes the window icon next to the settings once and returns its path.
func appIcon() string {
	if appIconPath != "" {
		return appIconPath
	}
	p := filepath.Join(os.Getenv("LOCALAPPDATA"), "Darvazeh", "app.ico")
	if err := os.WriteFile(p, icon("app"), 0o644); err != nil {
		return ""
	}
	appIconPath = p
	return p
}

// placeNearTray puts the window in the bottom-right corner of the work area,
// where the tray icon is on a default taskbar.
func placeNearTray(hwnd uintptr) {
	var wa, wr windows.Rect
	if r, _, _ := systemParametersInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0); r == 0 {
		return
	}
	if r, _, _ := getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&wr))); r == 0 {
		return
	}
	w, h := wr.Right-wr.Left, wr.Bottom-wr.Top
	margin := int32(12)
	x, y := wa.Right-w-margin, wa.Bottom-h-margin
	if x < wa.Left {
		x = wa.Left
	}
	if y < wa.Top {
		y = wa.Top
	}
	_, _, _ = setWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), 0, 0, swpNoZOrder|swpNoActivate|swpNoSize)
}

const personalize = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`

func themeValue(name string, def uint64) uint64 {
	k, err := registry.OpenKey(registry.CURRENT_USER, personalize, registry.QUERY_VALUE)
	if err != nil {
		return def
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue(name)
	if err != nil {
		return def
	}
	return v
}

// darkMode reports whether apps use the dark theme.
func darkMode() bool { return themeValue("AppsUseLightTheme", 1) == 0 }

// taskbarLight reports whether the taskbar uses the light theme (Windows 10
// and 11 default to a dark taskbar).
func taskbarLight() bool { return themeValue("SystemUsesLightTheme", 0) == 1 }
