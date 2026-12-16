package main

import (
	"fmt"
	"strings"

	"github.com/darvazeh/darvazeh/core/api"
)

// Icon names match the files in icons/.
const (
	IconOff  = "off"
	IconBusy = "busy"
	IconOn   = "on"
)

// maxServers is how many servers the tray menu lists.
const maxServers = 15

// ServerRow is one entry of the servers submenu.
type ServerRow struct {
	URL     string
	Title   string
	Current bool
}

// View is everything the tray shows, computed from one /api/status answer.
// It has no Windows code so it can be tested anywhere.
type View struct {
	Icon         string
	Tooltip      string
	StateLine    string
	DetailLine   string // empty hides it
	PowerTitle   string
	PowerEnabled bool
	ModeIran     bool
	AutoConnect  bool
	ServersTitle string
	Servers      []ServerRow
	CanUse       bool // clicking a server switches to it
	CanUpdate    bool
	StaleBrowser string // empty hides the restart item
}

// MakeView turns a status into what the tray shows. alive is false when the
// service does not answer.
func MakeView(st api.Status, alive bool) View {
	if !alive {
		return View{
			Icon: IconOff, Tooltip: "دروازه: سرویس در دسترس نیست",
			StateLine: "سرویس در دسترس نیست", DetailLine: "در حال راه‌اندازی دوباره‌ی سرویس پس‌زمینه…",
			PowerTitle: "اتصال", ModeIran: true, ServersTitle: "سرورها",
		}
	}
	v := View{
		ModeIran:     st.Mode != "all",
		AutoConnect:  st.AutoConnect,
		PowerEnabled: true,
		CanUpdate:    !st.Updating,
		CanUse:       st.State == "connected",
		ServersTitle: fmt.Sprintf("سرورها (%d)", len(st.Servers)),
	}
	if len(st.StaleBrowsers) > 0 {
		v.StaleBrowser = st.StaleBrowsers[0]
	}
	progress := progressText(st.Progress)
	switch st.State {
	case "connected":
		v.Icon, v.PowerTitle = IconOn, "قطع اتصال"
		city := City(st.Exit.City)
		if city == "" {
			city = "ایران"
		}
		v.StateLine = "متصل · IP ایران"
		parts := []string{city}
		if st.Exit.ExitIP != "" {
			parts = append(parts, LTR(st.Exit.ExitIP))
		}
		parts = append(parts, "↓ "+LTR(Human(st.BytesDown)), "↑ "+LTR(Human(st.BytesUp)))
		v.DetailLine = strings.Join(parts, " · ")
		v.Tooltip = "دروازه: متصل · " + city
	case "connecting":
		v.Icon, v.PowerTitle = IconBusy, "لغو اتصال"
		v.StateLine = "در حال اتصال…"
		v.DetailLine = progress
		v.Tooltip = "دروازه: در حال اتصال…"
	default:
		v.Icon, v.PowerTitle = IconOff, "اتصال"
		v.StateLine = "وصل نیستید"
		if st.Updating {
			v.DetailLine = progress
		}
		v.Tooltip = "دروازه: وصل نیستید"
	}
	for i, s := range st.Servers {
		if i == maxServers {
			break
		}
		city := City(s.City)
		if city == "" {
			city = "ایران"
		}
		title := city + " · " + LTR(Millis(s.Latency)) + " · " + LTR(hostOf(s.URL))
		cur := st.Current != nil && *st.Current == s.URL
		v.Servers = append(v.Servers, ServerRow{URL: s.URL, Title: title, Current: cur})
	}
	return v
}

func progressText(p []any) string {
	if len(p) != 3 {
		return ""
	}
	msg, _ := p[2].(string)
	done, _ := p[0].(float64)
	total, _ := p[1].(float64)
	if total > 0 {
		return fmt.Sprintf("%s (%s)", msg, LTR(fmt.Sprintf("%d/%d", int(done), int(total))))
	}
	return msg
}

// hostOf drops the scheme from a proxy URL for a shorter menu entry.
func hostOf(u string) string {
	if i := strings.Index(u, "://"); i >= 0 {
		return u[i+3:]
	}
	return u
}

// Human formats a byte count like the Linux app does.
func Human(n int64) string {
	f := float64(n)
	for _, unit := range []string{"B", "KB", "MB", "GB"} {
		if f < 1024 || unit == "GB" {
			if unit == "B" {
				return fmt.Sprintf("%d B", n)
			}
			return fmt.Sprintf("%.1f %s", f, unit)
		}
		f /= 1024
	}
	return ""
}

// LTR wraps Latin text (IPs, URLs, numbers with units) in a left-to-right
// isolate so it reads correctly inside a Persian line (docs/design.md).
func LTR(s string) string { return "\u2066" + s + "\u2069" }

// Millis formats a latency in seconds as milliseconds, as docs/design.md asks.
func Millis(sec float64) string { return fmt.Sprintf("%d ms", int(sec*1000+0.5)) }

var cities = map[string]string{
	"tehran": "تهران", "mashhad": "مشهد", "isfahan": "اصفهان", "esfahan": "اصفهان", "karaj": "کرج",
	"shiraz": "شیراز", "tabriz": "تبریز", "qom": "قم", "ahvaz": "اهواز", "kermanshah": "کرمانشاه",
	"urmia": "ارومیه", "rasht": "رشت", "zahedan": "زاهدان", "kerman": "کرمان", "hamadan": "همدان",
	"yazd": "یزد", "ardabil": "اردبیل", "bandar abbas": "بندرعباس", "arak": "اراک", "zanjan": "زنجان",
	"sanandaj": "سنندج", "qazvin": "قزوین", "khorramabad": "خرم‌آباد", "gorgan": "گرگان", "sari": "ساری",
	"semnan": "سمنان", "bushehr": "بوشهر", "birjand": "بیرجند", "ilam": "ایلام", "yasuj": "یاسوج",
	"shahr-e kord": "شهرکرد", "bojnurd": "بجنورد", "babol": "بابل", "kish": "کیش",
}

// City shows common Iranian city names in Persian; others stay as given,
// in a left-to-right isolate.
func City(name string) string {
	if fa, ok := cities[strings.ToLower(strings.TrimSpace(name))]; ok {
		return fa
	}
	if name == "" {
		return ""
	}
	return LTR(name)
}

// ValidServerURL reports whether s looks like a server /api/add accepts.
func ValidServerURL(s string) bool {
	for _, p := range []string{"socks5://", "socks4://", "http://"} {
		if strings.HasPrefix(s, p) && len(s) > len(p) && !strings.ContainsAny(s, " \t\r\n") {
			return true
		}
	}
	return false
}
