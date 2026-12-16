// Package api serves the local control API described in docs/api.md.
//
// Every UI (GTK window, tray icon, mobile app) drives the service only through
// this API, so the Go core and the Python service in apps/linux are
// interchangeable.
package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/darvazeh/darvazeh/core/pac"
)

// Exit describes where traffic leaves Iran.
type Exit struct {
	ExitIP  string  `json:"exit_ip,omitempty"`
	City    string  `json:"city,omitempty"`
	ISP     string  `json:"isp,omitempty"`
	Latency float64 `json:"latency,omitempty"`
}

// Server is one tested Iranian proxy.
type Server struct {
	URL     string  `json:"url"`
	City    string  `json:"city"`
	ISP     string  `json:"isp"`
	Latency float64 `json:"latency"`
}

// Status is the answer of GET /api/status. Fields are only ever added, never renamed.
type Status struct {
	State         string   `json:"state"` // disconnected | connecting | connected
	Mode          string   `json:"mode"`  // iran | all
	AutoConnect   bool     `json:"auto_connect"`
	Since         float64  `json:"since"`
	Current       *string  `json:"current"`
	Exit          Exit     `json:"exit"`
	BytesUp       int64    `json:"bytes_up"`
	BytesDown     int64    `json:"bytes_down"`
	Connections   int      `json:"connections"`
	Progress      []any    `json:"progress"` // [done, total, message] or null
	Updating      bool     `json:"updating"`
	PoolAgeHours  float64  `json:"pool_age_hours"`
	Servers       []Server `json:"servers"`
	StaleBrowsers []string `json:"stale_browsers"`
	LogSeq        int      `json:"log_seq"`
}

// Controller is what the API drives. The real one (server pool, relay,
// health checks) is being ported from apps/linux/src/darvazeh/controller.py.
type Controller interface {
	Status() Status
	Log(since int) []string
	Connect()
	Disconnect()
	SetMode(mode string)
	SetAutoConnect(on bool)
	Use(url string)
	Update()
	Add(url string) bool
	RestartBrowser(name string)
}

// Handler returns the HTTP handler for the PAC file and the /api/ paths.
func Handler(port int, c Controller) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/proxy.pac", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(pac.File(port)))
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		// A custom header forces a CORS preflight, so web pages can't drive the API.
		if r.Header.Get("X-Darvazeh") == "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		q := r.URL.Query()
		path := strings.TrimPrefix(r.URL.Path, "/api/")
		switch path {
		case "status":
			writeJSON(w, c.Status())
			return
		case "log":
			since := 0
			if v := q.Get("since"); v != "" {
				if err := json.Unmarshal([]byte(v), &since); err != nil {
					http.Error(w, "bad since", http.StatusBadRequest)
					return
				}
			}
			writeJSON(w, c.Log(since))
			return
		}
		post := map[string]func() any{
			"connect":         func() any { c.Connect(); return ok(true) },
			"disconnect":      func() any { c.Disconnect(); return ok(true) },
			"mode":            func() any { c.SetMode(q.Get("v")); return ok(true) },
			"auto_connect":    func() any { c.SetAutoConnect(q.Get("v") == "1"); return ok(true) },
			"use":             func() any { c.Use(q.Get("url")); return ok(true) },
			"update":          func() any { c.Update(); return ok(true) },
			"add":             func() any { return ok(c.Add(q.Get("url"))) },
			"restart_browser": func() any { c.RestartBrowser(q.Get("name")); return ok(true) },
		}
		fn, known := post[path]
		switch {
		case !known:
			http.Error(w, "unknown", http.StatusNotFound)
		case r.Method != http.MethodPost:
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
		default:
			writeJSON(w, fn())
		}
	})
	return mux
}

func ok(v bool) map[string]bool { return map[string]bool{"ok": v} }

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}
