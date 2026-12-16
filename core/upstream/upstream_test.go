package upstream

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darvazeh/darvazeh/core/internal/testproxy"
)

func TestSocks5Transport(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "hello") }))
	defer srv.Close()
	addr, targets := testproxy.Socks5(t)
	c := &http.Client{Transport: Transport("socks5://" + addr)}
	resp, err := c.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(b) != "hello" {
		t.Fatalf("got %q", b)
	}
	if got := <-targets; got != strings.TrimPrefix(srv.URL, "http://") {
		t.Fatalf("target %s", got)
	}
}

func TestDeadProxy(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	_, err := Dial(context.Background(), "socks5://"+addr, "example.com", 80)
	if !IsDead(err) {
		t.Fatalf("want dead, got %v", err)
	}
}

func TestHTTPConnectRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no", http.StatusForbidden)
	}))
	defer srv.Close()
	_, err := Dial(context.Background(), "http://"+strings.TrimPrefix(srv.URL, "http://"), "example.com", 443)
	if err == nil || IsDead(err) {
		t.Fatalf("want target error, got %v", err)
	}
}
