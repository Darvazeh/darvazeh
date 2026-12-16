package checker

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/darvazeh/darvazeh/core/internal/testproxy"
	"github.com/darvazeh/darvazeh/core/sources"
)

func fakeServices(t *testing.T, country string) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	ip := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"success","query":"5.6.7.8","countryCode":"`+country+`","city":"Tehran","isp":"X"}`)
	}))
	t.Cleanup(site.Close)
	t.Cleanup(ip.Close)
	oldSites, oldIP := IranSites, IPCheckURL
	IranSites, IPCheckURL = []string{site.URL}, ip.URL
	t.Cleanup(func() { IranSites, IPCheckURL = oldSites, oldIP })
}

func TestCheckIranianExit(t *testing.T) {
	fakeServices(t, "IR")
	addr, _ := testproxy.Socks5(t)
	info := Check(context.Background(), "socks5://"+addr, &sources.Ranges{}, 5*time.Second)
	if info == nil || info.ExitIP != "5.6.7.8" || info.City != "Tehran" {
		t.Fatalf("got %+v", info)
	}
}

func TestCheckForeignExit(t *testing.T) {
	fakeServices(t, "DE")
	addr, _ := testproxy.Socks5(t)
	if info := Check(context.Background(), "socks5://"+addr, &sources.Ranges{}, 5*time.Second); info != nil {
		t.Fatalf("got %+v", info)
	}
}

func TestCheckDeadProxy(t *testing.T) {
	fakeServices(t, "IR")
	if info := Check(context.Background(), "socks5://127.0.0.1:1", &sources.Ranges{}, 2*time.Second); info != nil {
		t.Fatalf("got %+v", info)
	}
}
