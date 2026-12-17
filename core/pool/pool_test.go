package pool

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/darvazeh/darvazeh/core/checker"
	"github.com/darvazeh/darvazeh/core/config"
	"github.com/darvazeh/darvazeh/core/internal/testproxy"
	"github.com/darvazeh/darvazeh/core/sources"
)

func TestRecordRankSaveLoad(t *testing.T) {
	d := config.New(t.TempDir())
	p := Load(d)
	p.Record("socks5://1.1.1.1:1", &checker.Info{ExitIP: "1.1.1.1", Latency: 0.9}, "a")
	p.Record("socks5://2.2.2.2:1", &checker.Info{ExitIP: "2.2.2.2", Latency: 0.3, City: "Tehran"}, "b")
	p.Record("socks5://3.3.3.3:1", &checker.Info{Latency: 0.1}, "c")
	p.Record("socks5://3.3.3.3:1", nil, "")
	p.Record("socks5://4.4.4.4:1", nil, "") // unknown and failing: ignored
	r := p.Ranked()
	if len(r) != 2 || r[0].URL != "socks5://2.2.2.2:1" || r[1].URL != "socks5://1.1.1.1:1" {
		t.Fatalf("ranked %+v", r)
	}
	if err := p.Save(); err != nil {
		t.Fatal(err)
	}
	q := Load(d)
	if e, ok := q.Get("socks5://3.3.3.3:1"); !ok || e.Fails != 1 || e.Source != "c" {
		t.Fatalf("reloaded %+v", e)
	}
	if q.Ranked()[0].City != "Tehran" {
		t.Fatal("city lost")
	}
	if q.Updated() || q.AgeHours() < 1e8 {
		t.Fatal("never updated")
	}
}

func TestPrune(t *testing.T) {
	p := Load(config.New(t.TempDir()))
	p.Record("socks5://1.1.1.1:1", &checker.Info{Latency: 1}, "")
	p.entries["socks5://1.1.1.1:1"].LastOK = 1
	for i := 0; i < 3; i++ {
		p.Record("socks5://1.1.1.1:1", nil, "")
	}
	p.Prune()
	if len(p.URLs()) != 0 {
		t.Fatal("not pruned")
	}
}

// UpdateQuick tests only the checked list and keeps what works.
func TestUpdateQuick(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	defer site.Close()
	ipapi := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"success","query":"5.6.7.8","countryCode":"IR","city":"Tehran","isp":"TCI"}`)
	}))
	defer ipapi.Close()
	proxy, _ := testproxy.Socks5(t)
	list := fmt.Sprintf(`{"version":1,"updated":%d,"proxies":[{"url":"socks5://%s"},{"url":"socks5://127.0.0.1:1"}]}`,
		time.Now().Unix(), proxy)
	checked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, list) }))
	defer checked.Close()
	oldSites, oldIP, oldURL := checker.IranSites, checker.IPCheckURL, sources.CheckedURL
	checker.IranSites, checker.IPCheckURL, sources.CheckedURL = []string{site.URL}, ipapi.URL, checked.URL
	defer func() { checker.IranSites, checker.IPCheckURL, sources.CheckedURL = oldSites, oldIP, oldURL }()

	d := config.New(t.TempDir())
	_ = d.Ensure()
	_ = os.WriteFile(d.IRRanges(), []byte("5.0.0.0/8\n"), 0o644) // fresh: not downloaded
	p := Load(d)
	total, ok, err := p.Update(context.Background(), &sources.Ranges{}, func(int, int, string) {})
	if err != nil || total != 2 || ok != 1 {
		t.Fatalf("total %d ok %d err %v", total, ok, err)
	}
	if r := p.Ranked(); len(r) != 1 || r[0].City != "Tehran" || !p.Updated() {
		t.Fatalf("ranked %+v", r)
	}
}
