package main

import (
	"strings"
	"testing"

	"github.com/darvazeh/darvazeh/core/api"
)

func TestMakeViewDown(t *testing.T) {
	v := MakeView(api.Status{}, false)
	if v.Icon != IconOff || v.PowerEnabled || v.StateLine != "سرویس در دسترس نیست" {
		t.Fatalf("%+v", v)
	}
}

func TestMakeViewConnected(t *testing.T) {
	cur := "socks5://1.2.3.4:1080"
	st := api.Status{
		State: "connected", Mode: "all", Current: &cur,
		Exit:      api.Exit{ExitIP: "1.2.3.4", City: "Tehran"},
		BytesDown: 2048, BytesUp: 10,
		Servers:       []api.Server{{URL: cur, City: "Tehran", Latency: 0.41}, {URL: "http://5.6.7.8:80", Latency: 1}},
		StaleBrowsers: []string{"firefox"},
	}
	v := MakeView(st, true)
	if v.Icon != IconOn || v.PowerTitle != "قطع اتصال" || v.ModeIran || !v.CanUse {
		t.Fatalf("%+v", v)
	}
	if v.DetailLine != "تهران · \u20661.2.3.4\u2069 · ↓ \u20662.0 KB\u2069 · ↑ \u206610 B\u2069" || v.Tooltip != "دروازه: متصل · تهران" {
		t.Fatalf("detail %q", v.DetailLine)
	}
	if len(v.Servers) != 2 || !v.Servers[0].Current || v.Servers[1].Current {
		t.Fatalf("servers %+v", v.Servers)
	}
	if v.Servers[0].Title != "تهران · \u2066410 ms\u2069 · \u20661.2.3.4:1080\u2069" || !strings.HasPrefix(v.Servers[1].Title, "ایران") {
		t.Fatalf("titles %+v", v.Servers)
	}
	if v.StaleBrowser != "firefox" || v.ServersTitle != "سرورها (2)" {
		t.Fatalf("%+v", v)
	}
}

func TestMakeViewConnectingProgressAndLimit(t *testing.T) {
	st := api.Status{State: "connecting", Mode: "iran", Progress: []any{12.0, 40.0, "Testing servers"}}
	for i := 0; i < 40; i++ {
		st.Servers = append(st.Servers, api.Server{URL: "socks5://x"})
	}
	v := MakeView(st, true)
	if v.Icon != IconBusy || v.DetailLine != "Testing servers (\u206612/40\u2069)" || !v.ModeIran || v.CanUse {
		t.Fatalf("%+v", v)
	}
	if len(v.Servers) != maxServers {
		t.Fatalf("%d servers", len(v.Servers))
	}
}

func TestHuman(t *testing.T) {
	for n, want := range map[int64]string{0: "0 B", 1023: "1023 B", 1536: "1.5 KB", 5 << 20: "5.0 MB", 3 << 40: "3072.0 GB"} {
		if got := Human(n); got != want {
			t.Errorf("Human(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestValidServerURL(t *testing.T) {
	for s, want := range map[string]bool{
		"socks5://1.2.3.4:1080": true, "socks4://h:1": true, "http://h:8080": true,
		"https://h": false, "socks5://": false, "socks5://a b": false, "": false,
	} {
		if ValidServerURL(s) != want {
			t.Errorf("ValidServerURL(%q) != %v", s, want)
		}
	}
}

func TestCity(t *testing.T) {
	if City("Tehran") != "تهران" || City(" mashhad ") != "مشهد" || City("") != "" || City("Neyshabur") != "\u2066Neyshabur\u2069" {
		t.Fatal("City")
	}
	if Millis(0.4096) != "410 ms" {
		t.Fatal(Millis(0.4096))
	}
}
