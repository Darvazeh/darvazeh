package scan

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darvazeh/darvazeh/core/checker"
	"github.com/darvazeh/darvazeh/core/internal/testproxy"
	"github.com/darvazeh/darvazeh/core/sources"
)

func TestHistory(t *testing.T) {
	h := History{"http://1.1.1.1:80": "1", "http://2.2.2.2:80": "0001"}
	h.Add([]string{"http://1.1.1.1:80", "http://3.3.3.3:80"})
	h.Add([]string{"http://3.3.3.3:80"})
	if h["http://1.1.1.1:80"] != "110" || h["http://3.3.3.3:80"] != "11" || h["http://2.2.2.2:80"] != "000100" {
		t.Fatalf("history %v", h)
	}
	for i := 0; i < HistoryRuns; i++ {
		h.Add(nil)
	}
	if len(h) != 0 {
		t.Fatalf("dead servers kept: %v", h)
	}
	h.Add([]string{"http://1.1.1.1:80"})
	if up, n := h.Uptime("http://1.1.1.1:80"); up != 1 || n != 1 {
		t.Fatal(up, n)
	}
}

func TestScoreOrder(t *testing.T) {
	steady := Score(1, 48, 0.5, 300)
	newcomer := Score(1, 1, 0.5, 300)
	flaky := Score(0.3, 48, 0.2, 2000)
	fast := Score(1, 48, 0.2, 1000)
	if !(fast > steady && steady > newcomer && newcomer > flaky) {
		t.Fatalf("fast %v steady %v new %v flaky %v", fast, steady, newcomer, flaky)
	}
	if s := Score(1, 1000, 0.0001, 1e9); s > 1 {
		t.Fatal(s)
	}
}

func TestBuildSorted(t *testing.T) {
	h := History{"http://1.1.1.1:80": "1010", "http://2.2.2.2:80": "1111"}
	l := Build([]Result{{URL: "http://1.1.1.1:80", Latency: 0.3}, {URL: "http://2.2.2.2:80", Latency: 0.3}}, h, 9, time.Unix(100, 0))
	if l.Version != 1 || l.Updated != 100 || l.Tested != 9 || l.Proxies[0].URL != "http://2.2.2.2:80" || l.Proxies[1].Uptime != 0.5 {
		t.Fatalf("%+v", l)
	}
}

func TestMeasure(t *testing.T) {
	page := strings.Repeat("x", 300<<10)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, page) }))
	defer site.Close()
	oldSites, oldSpeed := checker.IranSites, SpeedURLs
	checker.IranSites, SpeedURLs = []string{site.URL}, []string{site.URL}
	defer func() { checker.IranSites, SpeedURLs = oldSites, oldSpeed }()
	addr, _ := testproxy.Socks5(t)
	lat, sp := Measure(context.Background(), "socks5://"+addr)
	if lat <= 0 || sp <= 0 {
		t.Fatalf("latency %v speed %v", lat, sp)
	}
	if lat, sp := Measure(context.Background(), "socks5://127.0.0.1:1"); lat != 0 || sp != 0 {
		t.Fatalf("dead proxy measured %v %v", lat, sp)
	}
}

func TestShadowrocket(t *testing.T) {
	l := sources.CheckedList{Version: 1, Proxies: []sources.Checked{
		{URL: "socks4://1.1.1.1:1080", City: "Tehran"},
		{URL: "socks5://2.2.2.2:1080", City: "Tehran, Iran"},
		{URL: "http://3.3.3.3:8080"},
	}}
	conf := ShadowrocketConf(l, []string{"digikala.com"}, false)
	for _, want := range []string{
		"IR 01 Tehran Iran = socks5, 2.2.2.2, 1080\n",
		"IR 02 Iran = http, 3.3.3.3, 8080\n",
		"Iran = url-test, IR 01 Tehran Iran, IR 02 Iran, url=",
		"DOMAIN-SUFFIX, digikala.com, Iran\n",
		"GEOIP, IR, Iran\nFINAL, DIRECT\n",
		"update-url = https://raw.githubusercontent.com/darvazeh/darvazeh/proxy-list/ios/iran.conf\n",
	} {
		if !strings.Contains(conf, want) {
			t.Fatalf("missing %q in\n%s", want, conf)
		}
	}
	if strings.Contains(conf, "1.1.1.1") {
		t.Fatal("socks4 in config")
	}
	if all := ShadowrocketConf(l, nil, true); !strings.HasSuffix(all, "[Rule]\nFINAL, Iran\n") {
		t.Fatal(all)
	}
	sub, err := base64.StdEncoding.DecodeString(Subscription(l))
	if err != nil {
		t.Fatal(err)
	}
	want := "socks://" + base64.RawURLEncoding.EncodeToString([]byte("2.2.2.2:1080")) + "?remarks=IR+01+Tehran+Iran\n" +
		"http://" + base64.RawURLEncoding.EncodeToString([]byte("3.3.3.3:8080")) + "?remarks=IR+02+Iran\n"
	if string(sub) != want {
		t.Fatalf("got %q", sub)
	}
}
