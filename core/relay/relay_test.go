package relay

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/darvazeh/darvazeh/core/internal/testproxy"
	"github.com/darvazeh/darvazeh/core/sources"
)

func TestRouting(t *testing.T) {
	r := New(&sources.Ranges{})
	r.SetUpstreams([]string{"socks5://1.2.3.4:1080"})
	r.SetIranDomains([]string{"digikala.com"})
	ctx := context.Background()
	if r.NeedsProxy(ctx, "es.tamin.ir") {
		t.Fatal("disconnected must go direct")
	}
	r.SetEnabled(true)
	cases := map[string]bool{"es.tamin.ir": true, "www.digikala.com": true, "digikala.com": true,
		"localhost": false, "127.0.0.1": false, "8.8.8.8": false}
	for h, want := range cases {
		if got := r.NeedsProxy(ctx, h); got != want {
			t.Errorf("%s: got %v", h, got)
		}
	}
	if v := r.decide("notdigikala.com"); v != nil {
		t.Error("should be decided by IP")
	}
	r.SetMode("all")
	if !r.NeedsProxy(ctx, "google.com") || r.NeedsProxy(ctx, "localhost") {
		t.Error("all mode")
	}
}

func startRelay(t *testing.T, r *Relay) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go r.Serve(ctx, ln)
	return ln.Addr().String()
}

func client(relay string) *http.Client {
	u, _ := url.Parse("http://" + relay)
	return &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(u)}, Timeout: 10 * time.Second}
}

func deadAddr(t *testing.T) string {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	a := ln.Addr().String()
	ln.Close()
	return a
}

func TestPlainHTTPThroughProxyWithFailover(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "hi "+r.URL.Path)
	}))
	defer site.Close()
	good, targets := testproxy.Socks5To(t, strings.TrimPrefix(site.URL, "http://"))
	r := New(&sources.Ranges{})
	switched := make(chan string, 4)
	r.OnSwitch = func(p, _ string) { switched <- p }
	r.SetUpstreams([]string{"socks5://" + deadAddr(t), "socks5://" + good})
	r.SetEnabled(true)
	r.SetMode("all")
	addr := startRelay(t, r)
	resp, err := client(addr).Get("http://example.ir/x")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(b) != "hi /x" {
		t.Fatalf("got %q", b)
	}
	if got := <-targets; got != "example.ir:80" {
		t.Fatalf("proxy saw %s", got)
	}
	if got := <-switched; got != "socks5://"+good || r.Current() != got {
		t.Fatalf("switched to %s, current %s", got, r.Current())
	}
	// Counters are updated when the handler returns, just after the client has the body.
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, down, _ := r.Stats(); down > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("bytes_down not counted")
		}
	}
}

func TestConnectDirectWhenDisconnected(t *testing.T) {
	echo, _ := net.Listen("tcp", "127.0.0.1:0")
	defer echo.Close()
	go func() {
		c, err := echo.Accept()
		if err == nil {
			io.Copy(c, c)
			c.Close()
		}
	}()
	addr := startRelay(t, New(nil))
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	io.WriteString(c, "CONNECT "+echo.Addr().String()+" HTTP/1.1\r\nHost: x\r\n\r\nearly")
	br := bufio.NewReader(c)
	line, _ := br.ReadString('\n')
	if !strings.Contains(line, "200") {
		t.Fatalf("got %q", line)
	}
	br.ReadString('\n')
	io.WriteString(c, "-ping")
	buf := make([]byte, 10)
	if _, err := io.ReadFull(br, buf); err != nil || string(buf) != "early-ping" {
		t.Fatalf("got %q %v", buf, err)
	}
}

func TestLocalAndDropAll(t *testing.T) {
	r := New(nil)
	r.Local = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "local") })
	addr := startRelay(t, r)
	resp, err := http.Get("http://" + addr + "/proxy.pac")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(b) != "local" {
		t.Fatalf("got %q", b)
	}
	// An open tunnel is closed by DropAll.
	echo, _ := net.Listen("tcp", "127.0.0.1:0")
	defer echo.Close()
	go func() {
		c, err := echo.Accept()
		if err == nil {
			io.Copy(io.Discard, c)
		}
	}()
	c, _ := net.Dial("tcp", addr)
	defer c.Close()
	io.WriteString(c, "CONNECT "+echo.Addr().String()+" HTTP/1.1\r\nHost: x\r\n\r\n")
	br := bufio.NewReader(c)
	br.ReadString('\n')
	br.ReadString('\n')
	r.DropAll()
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := br.ReadByte(); err == nil || strings.Contains(err.Error(), "timeout") {
		t.Fatalf("tunnel not closed: %v", err)
	}
}

func TestAllTargetErrorsKeepProxy(t *testing.T) {
	good, _ := testproxy.Socks5(t)
	r := New(nil)
	r.SetUpstreams([]string{"socks5://" + good})
	r.SetEnabled(true)
	r.SetMode("all")
	_, err := r.Open(context.Background(), "127.0.0.1", 1) // refused by target
	if err != nil && r.Current() != "socks5://"+good {
		t.Fatal("switched on a target error")
	}
	_ = err
}
