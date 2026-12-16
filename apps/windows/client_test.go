package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darvazeh/darvazeh/core/api"
)

// The client must work against the real API handler from core.
func TestClientAgainstCoreAPI(t *testing.T) {
	idle := api.NewIdle()
	srv := httptest.NewServer(api.Handler(8899, idle))
	defer srv.Close()
	c := NewClient(8899)
	c.Base = srv.URL

	if !c.Alive() {
		t.Fatal("not alive")
	}
	ok, err := c.Post("mode", "v", "all")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	st, err := c.Status()
	if err != nil || st.Mode != "all" || st.State != "disconnected" {
		t.Fatalf("%+v %v", st, err)
	}
	if ok, _ := c.Post("add", "url", "socks5://1.2.3.4:1080"); ok {
		t.Fatal("idle controller accepted a server")
	}
	if _, err := c.Post("nope"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("err = %v", err)
	}
}

func TestClientDown(t *testing.T) {
	c := NewClient(1) // nothing listens on port 1
	if c.Alive() {
		t.Fatal("alive")
	}
	if MakeView(api.Status{}, c.Alive()).Icon != IconOff {
		t.Fatal("icon")
	}
}
