package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// CheckedURL is the server list that the "Proxy list" GitHub job
// (.github/workflows/proxy-list.yml, core/cmd/proxyscan) tests every 30
// minutes: only servers that work and exit from Iran, best first. Starting
// from it, connecting tests a few dozen servers instead of thousands.
// "" turns it off (then every update downloads and tests the raw lists).
var CheckedURL = CheckedBase + "checked.json"

// CheckedBase is where the job publishes its files (the proxy-list branch).
const CheckedBase = gh + "darvazeh/darvazeh/proxy-list/"

// CheckedMaxAge is how old the checked list may be before it is ignored
// (the job stopped running), and the raw lists are used instead.
const CheckedMaxAge = 12 * time.Hour

// Checked is one server of the checked list.
type Checked struct {
	URL     string  `json:"url"`
	ExitIP  string  `json:"exit_ip"`
	City    string  `json:"city"`
	ISP     string  `json:"isp"`
	Latency float64 `json:"latency"`    // seconds to the first byte of an Iranian site, median of 3
	SpeedKB float64 `json:"speed_kbps"` // download speed through the server, kilobytes per second
	Uptime  float64 `json:"uptime"`     // share of the recent runs in which it worked, 0..1
	Checks  int     `json:"checks"`     // how many recent runs that share counts
	Score   float64 `json:"score"`      // 0..1, the list is sorted by it
}

// CheckedList is checked.json.
type CheckedList struct {
	Version int       `json:"version"`
	Updated float64   `json:"updated"` // Unix time of the run
	Tested  int       `json:"tested"`  // candidates tested in that run
	Proxies []Checked `json:"proxies"`
}

// ParseChecked reads checked.json and keeps only valid server URLs, in order.
func ParseChecked(b []byte) (*CheckedList, error) {
	var l CheckedList
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, err
	}
	if l.Version != 1 {
		return nil, fmt.Errorf("unknown checked list version %d", l.Version)
	}
	ok := l.Proxies[:0]
	seen := map[string]bool{}
	for _, p := range l.Proxies {
		if u := ParseLine(p.URL, ""); u != "" && !seen[u] {
			seen[u] = true
			p.URL = u
			ok = append(ok, p)
		}
	}
	l.Proxies = ok
	return &l, nil
}

// FetchChecked downloads the checked list from url and refuses a stale one.
func FetchChecked(ctx context.Context, url string) (*CheckedList, error) {
	text, err := Fetch(ctx, url)
	if err != nil {
		return nil, err
	}
	l, err := ParseChecked([]byte(text))
	if err != nil {
		return nil, err
	}
	age := time.Since(time.Unix(int64(l.Updated), 0))
	if age > CheckedMaxAge {
		return nil, fmt.Errorf("checked list is %.0f hours old", age.Hours())
	}
	return l, nil
}
