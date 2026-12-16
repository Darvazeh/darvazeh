// Package checker tests one proxy: does it open Iranian sites, and does
// its traffic leave from Iran? Ported from apps/linux/src/darvazeh/checker.py.
package checker

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"time"

	"github.com/darvazeh/darvazeh/core/sources"
	"github.com/darvazeh/darvazeh/core/upstream"
)

// IPCheckURL answers from Iranian IPs (many US services refuse them because of
// sanctions). Plain HTTP on purpose: the free tier has no HTTPS.
var IPCheckURL = "http://ip-api.com/json/?fields=status,query,countryCode,city,isp"

// IranSites are opened through each proxy; one answering is enough.
var IranSites = []string{"https://www.digikala.com/", "https://www.aparat.com/"}

// geoBatchURL fills in city and ISP for many IPs at once.
var geoBatchURL = "http://ip-api.com/batch"

// Info is what a working proxy reports.
type Info struct {
	ExitIP  string  `json:"exit_ip"`
	City    string  `json:"city"`
	ISP     string  `json:"isp"`
	Latency float64 `json:"latency"`
}

// Get fetches url through proxy ("" = direct) and returns status, body and seconds taken.
func Get(ctx context.Context, proxy, url string, timeout time.Duration, body bool) (int, []byte, float64) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var tr *http.Transport
	if proxy == "" {
		tr = &http.Transport{Proxy: nil, DisableKeepAlives: true}
	} else {
		tr = upstream.Transport(proxy)
	}
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, nil, 0
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 Darvazeh")
	start := time.Now()
	resp, err := c.Do(req)
	if err != nil {
		return 0, nil, 0
	}
	defer resp.Body.Close()
	var b []byte
	if body {
		b, _ = io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	}
	return resp.StatusCode, b, time.Since(start).Seconds()
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

type ipAPI struct {
	Status      string `json:"status"`
	Query       string `json:"query"`
	CountryCode string `json:"countryCode"`
	City        string `json:"city"`
	ISP         string `json:"isp"`
}

// Check returns Info if proxy works from Iran, else nil.
func Check(ctx context.Context, proxy string, ranges *sources.Ranges, timeout time.Duration) *Info {
	latency := -1.0
	for _, site := range IranSites {
		if code, _, t := Get(ctx, proxy, site, timeout, false); code >= 200 && code < 400 {
			latency = t
			break
		}
	}
	if latency < 0 {
		return nil
	}
	code, body, _ := Get(ctx, proxy, IPCheckURL, timeout, true)
	var r ipAPI
	if code == 200 && json.Unmarshal(body, &r) == nil && r.Status == "success" {
		if r.CountryCode != "IR" {
			return nil // works, but exits from another country
		}
		return &Info{ExitIP: r.Query, City: r.City, ISP: r.ISP, Latency: round2(latency)}
	}
	// IP check unreachable through this proxy: trust the proxy's own address.
	ip := sources.HostOf(proxy)
	if ranges == nil || !ranges.Contains(ip) {
		return nil
	}
	return &Info{ExitIP: ip, Latency: round2(latency)}
}

// ExitInfo asks the IP check service, through proxy, where traffic leaves.
func ExitInfo(ctx context.Context, proxy string) *Info {
	code, body, _ := Get(ctx, proxy, IPCheckURL, 10*time.Second, true)
	var r ipAPI
	if code != 200 || json.Unmarshal(body, &r) != nil || r.Status != "success" {
		return nil
	}
	return &Info{ExitIP: r.Query, City: r.City, ISP: r.ISP}
}

// GeoFill looks up city and ISP for up to 100 exit IPs in one call.
// It returns ip -> [city, isp].
func GeoFill(ctx context.Context, ips []string) map[string][2]string {
	if len(ips) > 100 {
		ips = ips[:100]
	}
	out := map[string][2]string{}
	if len(ips) == 0 {
		return out
	}
	type q struct {
		Query  string `json:"query"`
		Fields string `json:"fields"`
	}
	qs := make([]q, len(ips))
	for i, ip := range ips {
		qs[i] = q{ip, "query,city,isp"}
	}
	b, _ := json.Marshal(qs)
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", geoBatchURL, bytes.NewReader(b))
	if err != nil {
		return out
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Transport: &http.Transport{Proxy: nil}}).Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	var res []ipAPI
	if json.NewDecoder(resp.Body).Decode(&res) != nil {
		return out
	}
	for _, r := range res {
		out[r.Query] = [2]string{r.City, r.ISP}
	}
	return out
}
