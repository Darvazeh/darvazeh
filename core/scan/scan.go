// Package scan builds checked.json, the pre-tested server list that apps
// download first when they connect (see sources.CheckedURL).
//
// A GitHub Actions job (.github/workflows/proxy-list.yml) runs
// cmd/proxyscan every 30 minutes: it tests every candidate of the public
// lists like an app would (pool.UpdateFull), then measures each working
// server (latency, download speed), adds the run to history.json and ranks
// the servers by uptime, latency and speed.
//
// The runner is not in Iran, so its latency and speed are not what a user
// sees; they rank servers against each other, and each app still tests the
// best few from where it is before using them.
package scan

import (
	"context"
	"io"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/darvazeh/darvazeh/core/checker"
	"github.com/darvazeh/darvazeh/core/pool"
	"github.com/darvazeh/darvazeh/core/sources"
	"github.com/darvazeh/darvazeh/core/upstream"
)

// HistoryRuns is how many recent runs uptime is computed over (48 runs of
// 30 minutes = one day).
const HistoryRuns = 48

// SpeedURLs are downloaded through each server to measure its speed; the
// first that answers is used. Big Iranian pages, sent uncompressed.
var SpeedURLs = []string{"https://www.digikala.com/", "https://www.aparat.com/"}

// SpeedBytes and SpeedTime bound one speed test.
var (
	SpeedBytes int64 = 2 << 20
	SpeedTime        = 10 * time.Second
)

// Result is one working server, measured.
type Result struct {
	URL     string
	Info    checker.Info
	Latency float64 // median seconds to the first byte, 0 if unknown
	SpeedKB float64 // kilobytes per second, 0 if unknown
}

// Measure finds latency (median of 3) and download speed through proxy.
func Measure(ctx context.Context, proxy string) (latency, speedKB float64) {
	var ts []float64
	for i := 0; i < 3 && ctx.Err() == nil; i++ {
		site := checker.IranSites[i%len(checker.IranSites)]
		if code, _, t := checker.Get(ctx, proxy, site, 8*time.Second, false); code >= 200 && code < 400 {
			ts = append(ts, t)
		}
	}
	if len(ts) > 0 {
		sort.Float64s(ts)
		latency = math.Max(round(ts[len(ts)/2], 2), 0.01)
	}
	for _, u := range SpeedURLs {
		if s := speed(ctx, proxy, u); s > 0 {
			return latency, s
		}
	}
	return latency, 0
}

// speed downloads up to SpeedBytes of url and returns KB/s from the first byte on.
func speed(ctx context.Context, proxy, url string) float64 {
	ctx, cancel := context.WithTimeout(ctx, SpeedTime+5*time.Second)
	defer cancel()
	tr := upstream.Transport(proxy)
	tr.DisableCompression = true
	defer tr.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 Darvazeh")
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := (&http.Client{Transport: tr}).Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return 0
	}
	start := time.Now()
	stop := time.AfterFunc(SpeedTime, cancel)
	defer stop.Stop()
	n, _ := io.Copy(io.Discard, io.LimitReader(resp.Body, SpeedBytes))
	secs := time.Since(start).Seconds()
	if n < 32<<10 || secs <= 0 { // too little to say anything
		return 0
	}
	return round(float64(n)/1024/secs, 0)
}

// MeasureAll measures every working server of p, workers at a time.
func MeasureAll(ctx context.Context, p *pool.Pool, workers int) []Result {
	ranked := p.Ranked()
	out := make([]Result, len(ranked))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				e := ranked[i]
				lat, sp := Measure(ctx, e.URL)
				if lat == 0 {
					lat = e.Latency
				}
				out[i] = Result{URL: e.URL, Latency: lat, SpeedKB: sp,
					Info: checker.Info{ExitIP: e.ExitIP, City: e.City, ISP: e.ISP, Latency: e.Latency}}
			}
		}()
	}
	for i := range ranked {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return out
}

// History is history.json: server URL -> results of recent runs, oldest
// first, "1" worked and "0" did not.
type History map[string]string

// Add records one run: working servers get "1"; servers seen before that
// did not work get "0". Servers that failed every recent run are dropped.
func (h History) Add(working []string) {
	ok := map[string]bool{}
	for _, u := range working {
		ok[u] = true
	}
	for u := range ok {
		h[u] += "1"
	}
	for u, s := range h {
		if !ok[u] {
			s += "0"
		}
		if len(s) > HistoryRuns {
			s = s[len(s)-HistoryRuns:]
		}
		if !strings.Contains(s, "1") {
			delete(h, u)
			continue
		}
		h[u] = s
	}
}

// Uptime is the share of recorded runs in which url worked, and how many runs that is.
func (h History) Uptime(url string) (float64, int) {
	s := h[url]
	if s == "" {
		return 0, 0
	}
	return float64(strings.Count(s, "1")) / float64(len(s)), len(s)
}

// Score ranks a server, 0..1: 60% uptime, 25% latency, 15% speed.
// A server seen in few runs has its uptime pulled towards one half, so a new
// server that worked once does not beat one that worked all day.
func Score(uptime float64, checks int, latency, speedKB float64) float64 {
	const prior = 4 // runs worth of "50% uptime" assumed before any data
	up := (uptime*float64(checks) + 0.5*prior) / float64(checks+prior)
	lat := 0.0
	if latency > 0 {
		lat = 1 / (1 + latency) // 0.2 s -> 0.83, 1 s -> 0.5, 3 s -> 0.25
	}
	sp := math.Min(speedKB/1000, 1) // 1 MB/s or more is full marks
	return round(0.6*up+0.25*lat+0.15*sp, 3)
}

// Build turns measured servers into checked.json, best first.
func Build(results []Result, h History, tested int, now time.Time) sources.CheckedList {
	l := sources.CheckedList{Version: 1, Updated: float64(now.Unix()), Tested: tested, Proxies: []sources.Checked{}}
	for _, r := range results {
		up, n := h.Uptime(r.URL)
		l.Proxies = append(l.Proxies, sources.Checked{
			URL: r.URL, ExitIP: r.Info.ExitIP, City: r.Info.City, ISP: r.Info.ISP,
			Latency: r.Latency, SpeedKB: r.SpeedKB, Uptime: round(up, 2), Checks: n,
			Score: Score(up, n, r.Latency, r.SpeedKB),
		})
	}
	sort.SliceStable(l.Proxies, func(i, j int) bool {
		a, b := l.Proxies[i], l.Proxies[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		return a.URL < b.URL
	})
	return l
}

func round(v float64, digits int) float64 {
	p := math.Pow(10, float64(digits))
	return math.Round(v*p) / p
}
