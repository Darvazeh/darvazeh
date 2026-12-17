// Package pool keeps the tested proxies (proxies.json) and refreshes them.
// Ported from apps/linux/src/darvazeh/pool.py; the file format is shared.
package pool

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/darvazeh/darvazeh/core/checker"
	"github.com/darvazeh/darvazeh/core/config"
	"github.com/darvazeh/darvazeh/core/sources"
)

// A server is forgotten after this many failed checks in a row ...
const dropAfterFails = 3

// ... and no success for this long.
const dropIfNotOKFor = 3 * 24 * time.Hour

// Entry is one proxy in proxies.json.
type Entry struct {
	URL       string  `json:"url"`
	ExitIP    string  `json:"exit_ip,omitempty"`
	City      string  `json:"city"`
	ISP       string  `json:"isp"`
	Latency   float64 `json:"latency"`
	FirstSeen float64 `json:"first_seen,omitempty"`
	LastOK    float64 `json:"last_ok,omitempty"`
	LastFail  float64 `json:"last_fail,omitempty"`
	Fails     int     `json:"fails"`
	Source    string  `json:"source,omitempty"`
}

// Pool is every proxy seen, with its last test result.
type Pool struct {
	dir        *config.Dir
	mu         sync.Mutex
	entries    map[string]*Entry
	lastUpdate float64
}

type file struct {
	LastUpdate float64           `json:"last_update"`
	Entries    map[string]*Entry `json:"entries"`
}

func now() float64 { return float64(time.Now().UnixNano()) / 1e9 }

// Load reads proxies.json from d.
func Load(d *config.Dir) *Pool {
	var f file
	config.LoadJSON(d.Proxies(), &f)
	if f.Entries == nil {
		f.Entries = map[string]*Entry{}
	}
	for u, e := range f.Entries {
		if e == nil {
			delete(f.Entries, u)
			continue
		}
		e.URL = u
		if e.Latency == 0 {
			e.Latency = 99
		}
	}
	return &Pool{dir: d, entries: f.Entries, lastUpdate: f.LastUpdate}
}

// Save writes proxies.json.
func (p *Pool) Save() error {
	p.mu.Lock()
	f := file{LastUpdate: p.lastUpdate, Entries: make(map[string]*Entry, len(p.entries))}
	for u, e := range p.entries {
		c := *e
		f.Entries[u] = &c
	}
	p.mu.Unlock()
	return p.dir.SaveJSON(p.dir.Proxies(), f)
}

// Record stores a test result: info for a working proxy, nil for a failed one.
func (p *Pool) Record(url string, info *checker.Info, source string) {
	t := now()
	p.mu.Lock()
	defer p.mu.Unlock()
	e := p.entries[url]
	if info != nil {
		if e == nil {
			e = &Entry{FirstSeen: t}
			p.entries[url] = e
		}
		e.URL, e.ExitIP, e.Latency, e.LastOK, e.Fails = url, info.ExitIP, info.Latency, t, 0
		if info.City != "" || e.City == "" {
			e.City = info.City
		}
		if info.ISP != "" || e.ISP == "" {
			e.ISP = info.ISP
		}
		if e.Source == "" {
			e.Source = source
		}
	} else if e != nil {
		e.Fails++
		e.LastFail = t
	}
}

// Get returns a copy of the entry for url.
func (p *Pool) Get(url string) (Entry, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if e, ok := p.entries[url]; ok {
		return *e, true
	}
	return Entry{}, false
}

// URLs lists every known proxy with its source.
func (p *Pool) URLs() map[string]string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make(map[string]string, len(p.entries))
	for u, e := range p.entries {
		out[u] = e.Source
	}
	return out
}

// Ranked returns the working proxies, fastest first.
func (p *Pool) Ranked() []Entry {
	p.mu.Lock()
	var good []Entry
	for _, e := range p.entries {
		if e.Fails == 0 {
			good = append(good, *e)
		}
	}
	p.mu.Unlock()
	sort.SliceStable(good, func(i, j int) bool {
		if good[i].Latency != good[j].Latency {
			return good[i].Latency < good[j].Latency
		}
		return good[i].URL < good[j].URL
	})
	return good
}

// Prune forgets proxies that keep failing.
func (p *Pool) Prune() {
	t := now()
	p.mu.Lock()
	defer p.mu.Unlock()
	for u, e := range p.entries {
		if e.Fails >= dropAfterFails && t-e.LastOK > dropIfNotOKFor.Seconds() {
			delete(p.entries, u)
		}
	}
}

// AgeHours is how long ago the list was last refreshed (huge if never).
func (p *Pool) AgeHours() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.lastUpdate == 0 {
		return 1e9
	}
	return (now() - p.lastUpdate) / 3600
}

// Updated reports whether the list was ever refreshed.
func (p *Pool) Updated() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.lastUpdate != 0 }

// Progress reports done/total and a message while working.
type Progress func(done, total int, msg string)

// Workers is how many proxies are tested at once.
var Workers = 40

// QuickLimit is how many servers of the checked list a quick update tests.
var QuickLimit = 60

// Update refreshes the list. It first tries the checked list (sources.CheckedURL:
// a few dozen servers that already worked minutes ago, a few seconds to test),
// and does a full update only when that list is unavailable or none of it works.
// It returns the number of candidates and of working proxies.
func (p *Pool) Update(ctx context.Context, ranges *sources.Ranges, progress Progress) (total, ok int, err error) {
	if sources.CheckedURL != "" {
		total, ok, err = p.UpdateQuick(ctx, ranges, progress)
		if (err == nil && ok > 0) || ctx.Err() != nil {
			return total, ok, err
		}
		if err != nil {
			p.dir.Log(fmt.Sprintf("checked list unavailable (%v), testing every list instead", err))
		} else {
			p.dir.Log("no server of the checked list works from here, testing every list instead")
		}
	}
	return p.UpdateFull(ctx, ranges, progress)
}

// UpdateQuick tests the checked list, your own servers and the ones that
// worked last time, and saves.
func (p *Pool) UpdateQuick(ctx context.Context, ranges *sources.Ranges, progress Progress) (total, ok int, err error) {
	d := p.dir
	progress(0, 0, "Downloading the checked server list ...")
	l, err := sources.FetchChecked(ctx, sources.CheckedURL)
	if err != nil {
		return 0, 0, err
	}
	ranges.Refresh(ctx, d)
	candidates := map[string]string{}
	for i, c := range l.Proxies {
		if i >= QuickLimit {
			break
		}
		candidates[c.URL] = "checked"
	}
	d.Log(fmt.Sprintf("checked list: %d servers, testing the best %d", len(l.Proxies), len(candidates)))
	for _, u := range sources.ReadCustom(d) {
		candidates[u] = "custom"
	}
	for _, e := range p.Ranked() {
		if _, seen := candidates[e.URL]; !seen {
			candidates[e.URL] = e.Source
		}
	}
	return p.testAndSave(ctx, candidates, ranges, progress)
}

// UpdateFull downloads every source, keeps Iranian candidates, tests them all and saves.
func (p *Pool) UpdateFull(ctx context.Context, ranges *sources.Ranges, progress Progress) (total, ok int, err error) {
	d := p.dir
	ranges.Refresh(ctx, d)
	candidates := map[string]string{}
	srcs := sources.Load(d)
	for i, src := range srcs {
		if ctx.Err() != nil {
			return 0, 0, ctx.Err()
		}
		progress(0, 0, fmt.Sprintf("Downloading list %d/%d: %s", i+1, len(srcs), src.Name))
		text, err := sources.Fetch(ctx, src.URL)
		if err != nil {
			d.Log(fmt.Sprintf("source failed %s: %v", src.Name, err))
			continue
		}
		urls := sources.Parse(src, text)
		kept := 0
		for _, u := range urls {
			if src.IranOnly || ranges.Contains(sources.HostOf(u)) {
				if _, seen := candidates[u]; !seen {
					candidates[u] = src.Name
					kept++
				}
			}
		}
		d.Log(fmt.Sprintf("source %s: %d proxies, %d new Iranian candidates", src.Name, len(urls), kept))
	}
	for _, u := range sources.ReadCustom(d) {
		candidates[u] = "custom"
	}
	for u, s := range p.URLs() {
		if _, seen := candidates[u]; !seen {
			if s == "" {
				s = "previous"
			}
			candidates[u] = s
		}
	}
	return p.testAndSave(ctx, candidates, ranges, progress)
}

func (p *Pool) testAndSave(ctx context.Context, candidates map[string]string, ranges *sources.Ranges,
	progress Progress) (total, ok int, err error) {
	d := p.dir
	total = len(candidates)
	progress(0, total, fmt.Sprintf("Testing %d Iranian candidates ...", total))
	ok = p.Test(ctx, candidates, ranges, 10*time.Second, func(done, good int) {
		progress(done, total, fmt.Sprintf("Tested %d/%d - working: %d", done, total, good))
	})
	if ctx.Err() != nil {
		return total, ok, ctx.Err()
	}
	p.geoFill(ctx)
	p.mu.Lock()
	p.lastUpdate = now()
	p.mu.Unlock()
	p.Prune()
	err = p.Save()
	d.Log(fmt.Sprintf("update finished: %d candidates, %d working", total, ok))
	return total, ok, err
}

// Test checks urls (url -> source) in parallel and records the results.
// step is called after each test with the counts so far.
func (p *Pool) Test(ctx context.Context, urls map[string]string, ranges *sources.Ranges,
	timeout time.Duration, step func(done, ok int)) int {
	type job struct{ url, src string }
	jobs := make(chan job)
	var mu sync.Mutex
	done, ok := 0, 0
	var wg sync.WaitGroup
	n := Workers
	if n > len(urls) {
		n = len(urls)
	}
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				info := checker.Check(ctx, j.url, ranges, timeout)
				if ctx.Err() != nil {
					continue
				}
				p.Record(j.url, info, j.src)
				mu.Lock()
				done++
				if info != nil {
					ok++
				}
				d, o := done, ok
				mu.Unlock()
				step(d, o)
			}
		}()
	}
	for u, s := range urls {
		if ctx.Err() != nil {
			break
		}
		jobs <- job{u, s}
	}
	close(jobs)
	wg.Wait()
	return ok
}

func (p *Pool) geoFill(ctx context.Context) {
	var ips []string
	for _, e := range p.Ranked() {
		if e.City == "" && e.ExitIP != "" {
			ips = append(ips, e.ExitIP)
		}
	}
	res := checker.GeoFill(ctx, ips)
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, e := range p.entries {
		if g, found := res[e.ExitIP]; found && e.City == "" {
			e.City, e.ISP = g[0], g[1]
		}
	}
}
