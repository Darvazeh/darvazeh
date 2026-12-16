package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(t *testing.T, h http.Handler, method, target string, header bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	if header {
		req.Header.Set("X-Darvazeh", "1")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPACNeedsNoHeader(t *testing.T) {
	rec := do(t, Handler(8899, NewIdle()), "GET", "/proxy.pac", false)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "127.0.0.1:8899") {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestAPINeedsHeader(t *testing.T) {
	if rec := do(t, Handler(8899, NewIdle()), "GET", "/api/status", false); rec.Code != 403 {
		t.Fatalf("want 403, got %d", rec.Code)
	}
}

func TestStatusShape(t *testing.T) {
	rec := do(t, Handler(8899, NewIdle()), "GET", "/api/status", true)
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"state", "mode", "auto_connect", "since", "current", "exit", "bytes_up",
		"bytes_down", "connections", "progress", "updating", "pool_age_hours", "servers", "stale_browsers", "log_seq"} {
		if _, ok := m[k]; !ok {
			t.Errorf("status lacks %q", k)
		}
	}
	if m["state"] != "disconnected" {
		t.Errorf("state = %v", m["state"])
	}
}

func TestPostOnlyAndUnknown(t *testing.T) {
	h := Handler(8899, NewIdle())
	if rec := do(t, h, "GET", "/api/connect", true); rec.Code != 405 {
		t.Errorf("GET connect: want 405, got %d", rec.Code)
	}
	if rec := do(t, h, "POST", "/api/nope", true); rec.Code != 404 {
		t.Errorf("unknown: want 404, got %d", rec.Code)
	}
}

func TestSetMode(t *testing.T) {
	idle := NewIdle()
	h := Handler(8899, idle)
	if rec := do(t, h, "POST", "/api/mode?v=all", true); rec.Code != 200 {
		t.Fatalf("got %d", rec.Code)
	}
	if idle.Status().Mode != "all" {
		t.Fatal("mode not changed")
	}
}
