package controller

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/darvazeh/darvazeh/core/api"
	"github.com/darvazeh/darvazeh/core/checker"
	"github.com/darvazeh/darvazeh/core/config"
	"github.com/darvazeh/darvazeh/core/internal/testproxy"
	"github.com/darvazeh/darvazeh/core/pool"
)

// TestConnectDisconnect runs the whole service against a fake Iranian proxy,
// a fake Iranian site and a fake IP check service.
func TestConnectDisconnect(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	defer site.Close()
	ipapi := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"success","query":"5.6.7.8","countryCode":"IR","city":"Tehran","isp":"TCI"}`)
	}))
	defer ipapi.Close()
	oldSites, oldIP := checker.IranSites, checker.IPCheckURL
	checker.IranSites, checker.IPCheckURL = []string{site.URL}, ipapi.URL
	defer func() { checker.IranSites, checker.IPCheckURL = oldSites, oldIP }()

	proxy, _ := testproxy.Socks5(t)
	d := config.New(t.TempDir())
	// A fresh saved list with the fake proxy, so connecting does not download lists.
	p := pool.Load(d)
	p.Record("socks5://"+proxy, &checker.Info{ExitIP: "5.6.7.8", Latency: 0.2}, "test")
	_ = d.SaveJSON(d.Proxies(), map[string]any{"last_update": float64(time.Now().Unix()),
		"entries": map[string]any{"socks5://" + proxy: map[string]any{"latency": 0.2, "fails": 0}}})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	c := New(d)
	c.SetPort(port)
	c.Relay.Local = api.Handler(port, c)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go c.Relay.Serve(ctx, ln)
	go c.Run(ctx)

	c.Connect()
	deadline := time.Now().Add(20 * time.Second)
	for c.Status().State != "connected" {
		if time.Now().After(deadline) {
			t.Fatalf("not connected: %+v\n%v", c.Status(), c.Log(0))
		}
		time.Sleep(50 * time.Millisecond)
	}
	st := c.Status()
	if st.Current == nil || *st.Current != "socks5://"+proxy || st.Exit.City != "Tehran" || len(st.Servers) != 1 {
		t.Fatalf("status %+v", st)
	}
	c.SetMode("all")
	if c.Status().Mode != "all" || d.LoadSettings().Mode != "all" {
		t.Fatal("mode not saved")
	}
	c.Disconnect()
	if st := c.Status(); st.State != "disconnected" || st.Current != nil {
		t.Fatalf("status %+v", st)
	}
	if !c.Add("socks5://9.9.9.9:1080") || c.Add("junk") {
		t.Fatal("add")
	}
	if len(c.Log(0)) == 0 {
		t.Fatal("no log")
	}
}
