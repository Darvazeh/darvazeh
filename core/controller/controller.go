// Package controller is the Darvazeh service: relay + server pool + health
// checks, driven through the local API (it implements api.Controller).
// Ported from apps/linux/src/darvazeh/controller.py.
//
// The relay listens all the time and browsers reach it through the PAC file;
// Connect and Disconnect only switch the relay between "through Iran" and
// "direct", so open browsers react at once.
package controller

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/darvazeh/darvazeh/core/api"
	"github.com/darvazeh/darvazeh/core/checker"
	"github.com/darvazeh/darvazeh/core/config"
	"github.com/darvazeh/darvazeh/core/pool"
	"github.com/darvazeh/darvazeh/core/relay"
	"github.com/darvazeh/darvazeh/core/sources"
)

const (
	lowPool           = 3    // refresh early when fewer working servers are left ...
	earlyRefreshHours = 0.25 // ... but not more often than every 15 minutes
	logLines          = 300
)

var _ api.Controller = (*Controller)(nil)

// Controller runs the service. Create it with New, then call Run.
type Controller struct {
	Dir    *config.Dir
	Relay  *relay.Relay
	Pool   *pool.Pool
	Ranges *sources.Ranges

	// Desktop hooks, optional: browsers that need one restart to pick up the
	// PAC, and how to restart one.
	StaleBrowsersFunc  func() []string
	RestartBrowserFunc func(name string)

	mu         sync.Mutex
	settings   config.Settings
	port       int
	state      string
	since      float64
	exit       api.Exit
	progress   []any
	updating   bool
	logs       []logLine
	logSeq     int
	ctx        context.Context
	cancelConn context.CancelFunc
	busy       sync.Mutex // one list update at a time
	lastHealth time.Time
}

type logLine struct {
	seq  int
	text string
}

// New loads settings and the saved server list from d.
func New(d *config.Dir) *Controller {
	s := d.LoadSettings()
	ranges := &sources.Ranges{}
	c := &Controller{Dir: d, Pool: pool.Load(d), Ranges: ranges, settings: s, port: s.Port,
		state: "disconnected", ctx: context.Background()}
	c.Relay = relay.New(ranges)
	c.Relay.SetMode(s.Mode)
	c.Relay.SetIranDomains(s.IranDomains)
	c.Relay.OnSwitch = func(proxy, reason string) {
		c.setExitFromPool(proxy)
		c.logf("Switched to %s (%s)", proxy, reason)
	}
	return c
}

// SetPort tells the controller which port the relay listens on, when -port
// overrides settings.json. It is not saved.
func (c *Controller) SetPort(port int) { c.mu.Lock(); c.port = port; c.mu.Unlock() }

// Settings returns the current settings.
func (c *Controller) Settings() config.Settings { c.mu.Lock(); defer c.mu.Unlock(); return c.settings }

// Run starts background work (health checks, scheduled refresh, auto-connect)
// and returns when ctx is done.
func (c *Controller) Run(ctx context.Context) {
	c.mu.Lock()
	c.ctx = ctx
	auto := c.settings.AutoConnect
	c.mu.Unlock()
	b, _ := readFile(c.Dir.IRRanges())
	c.Ranges.Load(b)
	c.logf("Service ready on 127.0.0.1:%d", c.port)
	if auto {
		c.Connect()
	}
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			c.Disconnect()
			return
		case <-t.C:
			c.tick(ctx)
		}
	}
}

func (c *Controller) tick(ctx context.Context) {
	s := c.Settings()
	c.mu.Lock()
	due := c.state == "connected" && time.Since(c.lastHealth) > time.Duration(s.HealthCheckSeconds*float64(time.Second))
	if due {
		c.lastHealth = time.Now()
	}
	c.mu.Unlock()
	if due {
		cur := c.Relay.Current()
		if cur != "" {
			info := checker.Check(ctx, cur, c.Ranges, 10*time.Second)
			if info == nil && c.state_() == "connected" && c.Relay.Current() == cur {
				c.Pool.Record(cur, nil, "")
				c.Relay.Rotate("health check failed", cur)
			} else if info != nil {
				c.Pool.Record(cur, info, "")
			}
		}
	}
	age := c.Pool.AgeHours()
	low := len(c.Pool.Ranked()) < lowPool && age > earlyRefreshHours
	if (age > s.AutoUpdateHours || low) && c.Pool.Updated() && c.busy.TryLock() {
		c.busy.Unlock()
		if low {
			c.logf("Fewer than %d working servers left - refreshing the list early.", lowPool)
		}
		c.updateList(ctx)
	}
}

// ---------------------------------------------------------------- events

func (c *Controller) logf(format string, a ...any) {
	line := c.Dir.Log(fmt.Sprintf(format, a...))
	c.mu.Lock()
	c.logSeq++
	c.logs = append(c.logs, logLine{c.logSeq, line})
	if len(c.logs) > logLines {
		c.logs = c.logs[len(c.logs)-logLines:]
	}
	c.mu.Unlock()
}

func (c *Controller) setProgress(done, total int, msg string) {
	c.mu.Lock()
	c.progress = []any{done, total, msg}
	c.mu.Unlock()
}

func (c *Controller) clearProgress() { c.mu.Lock(); c.progress = nil; c.mu.Unlock() }

func (c *Controller) state_() string { c.mu.Lock(); defer c.mu.Unlock(); return c.state }

func (c *Controller) setExitFromPool(url string) {
	e, _ := c.Pool.Get(url)
	c.mu.Lock()
	c.exit = api.Exit{ExitIP: e.ExitIP, City: e.City, ISP: e.ISP, Latency: e.Latency}
	c.mu.Unlock()
}

// ---------------------------------------------------------------- list

func (c *Controller) updateList(ctx context.Context) {
	c.busy.Lock()
	defer c.busy.Unlock()
	c.mu.Lock()
	c.updating = true
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.updating, c.progress = false, nil
		c.mu.Unlock()
	}()
	c.logf("Updating proxy list ...")
	total, ok, err := c.Pool.Update(ctx, c.Ranges, c.setProgress)
	if err != nil && ctx.Err() == nil {
		c.logf("List update failed: %v", err)
	}
	if ctx.Err() == nil {
		c.logf("List updated: %d working Iranian proxies out of %d candidates.", ok, total)
	}
	if c.state_() == "connected" {
		c.refreshUpstreams()
	}
}

func (c *Controller) refreshUpstreams() {
	cur := c.Relay.Current()
	urls := []string{}
	for _, e := range c.Pool.Ranked() {
		if e.URL != cur {
			urls = append(urls, e.URL)
		}
	}
	if cur != "" {
		urls = append([]string{cur}, urls...)
	}
	if len(urls) > 0 {
		c.Relay.SetUpstreams(urls)
	}
}

// quickPick re-tests the best n servers in parallel and returns the working
// ones, fastest first.
func (c *Controller) quickPick(ctx context.Context, n int) []string {
	ranked := c.Pool.Ranked()
	if len(ranked) > n {
		ranked = ranked[:n]
	}
	if len(ranked) == 0 {
		return nil
	}
	c.setProgress(0, len(ranked), fmt.Sprintf("Testing the best %d servers ...", len(ranked)))
	type res struct {
		url string
		lat float64
	}
	var mu sync.Mutex
	var good []res
	var wg sync.WaitGroup
	done := 0
	for _, e := range ranked {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			info := checker.Check(ctx, u, c.Ranges, 8*time.Second)
			if ctx.Err() != nil {
				return
			}
			c.Pool.Record(u, info, "")
			mu.Lock()
			done++
			if info != nil {
				good = append(good, res{u, info.Latency})
			}
			c.setProgress(done, len(ranked), fmt.Sprintf("Tested %d/%d - working: %d", done, len(ranked), len(good)))
			mu.Unlock()
		}(e.URL)
	}
	wg.Wait()
	_ = c.Pool.Save()
	sort.Slice(good, func(i, j int) bool { return good[i].lat < good[j].lat })
	out := make([]string, len(good))
	for i, g := range good {
		out[i] = g.url
	}
	return out
}

// ---------------------------------------------------------------- api.Controller

// Connect starts connecting in the background (no-op unless disconnected).
func (c *Controller) Connect() {
	c.mu.Lock()
	if c.state != "disconnected" {
		c.mu.Unlock()
		return
	}
	c.state = "connecting"
	ctx, cancel := context.WithCancel(c.ctx)
	c.cancelConn = cancel
	c.mu.Unlock()
	go func() {
		ok := false
		func() {
			defer func() {
				if r := recover(); r != nil {
					c.logf("Connect failed: %v", r)
				}
			}()
			ok = c.connect(ctx)
		}()
		c.clearProgress()
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.state != "connecting" { // disconnected meanwhile
			return
		}
		if ok {
			c.state = "connected"
			c.since = float64(time.Now().UnixNano()) / 1e9
		} else {
			c.Relay.SetEnabled(false)
			c.state = "disconnected"
		}
	}()
}

func (c *Controller) connect(ctx context.Context) bool {
	s := c.Settings()
	var best []string
	if c.Pool.AgeHours() > s.AutoUpdateHours || len(c.Pool.Ranked()) == 0 {
		c.updateList(ctx)
		// Every server was just tested: no need to test the best ones again.
		for _, e := range c.Pool.Ranked() {
			best = append(best, e.URL)
		}
	} else {
		best = c.quickPick(ctx, 15)
	}
	if len(best) == 0 && ctx.Err() == nil {
		c.logf("None of the saved servers answered - updating the list ...")
		c.updateList(ctx)
		best = c.quickPick(ctx, 10)
	}
	if ctx.Err() != nil {
		return false
	}
	if len(best) == 0 {
		c.logf("No working Iranian server right now. Try again in a while.")
		return false
	}
	urls := append([]string(nil), best...)
	inBest := map[string]bool{}
	for _, u := range best {
		inBest[u] = true
	}
	for _, e := range c.Pool.Ranked() {
		if !inBest[e.URL] {
			urls = append(urls, e.URL)
		}
	}
	c.Relay.SetUpstreams(urls)
	c.Relay.SetEnabled(true)
	// End-to-end test through the relay (these sites always go through Iran).
	c.setProgress(0, 0, "Checking the connection ...")
	c.mu.Lock()
	local := fmt.Sprintf("http://127.0.0.1:%d", c.port)
	c.mu.Unlock()
	passed := false
	for attempt := 0; attempt < 4 && ctx.Err() == nil; attempt++ {
		site := checker.IranSites[attempt%len(checker.IranSites)]
		if code, _, _ := checker.Get(ctx, local, site, 25*time.Second, false); code >= 200 && code < 400 {
			passed = true
			break
		}
	}
	if ctx.Err() != nil {
		return false
	}
	if !passed {
		c.logf("Servers answered but the connection test failed. Try again.")
		return false
	}
	cur := c.Relay.Current()
	c.setExitFromPool(cur)
	if info := checker.ExitInfo(ctx, cur); info != nil {
		c.mu.Lock()
		c.exit.ExitIP, c.exit.City, c.exit.ISP = info.ExitIP, info.City, info.ISP
		c.mu.Unlock()
	}
	c.mu.Lock()
	c.lastHealth = time.Now()
	c.mu.Unlock()
	c.Relay.DropAll()
	c.logf("Connected via %s (mode: %s)", cur, c.Relay.Mode())
	return true
}

// Disconnect goes back to the normal connection and drops open tunnels.
func (c *Controller) Disconnect() {
	c.mu.Lock()
	was := c.state
	if c.cancelConn != nil {
		c.cancelConn()
		c.cancelConn = nil
	}
	c.state, c.since, c.exit = "disconnected", 0, api.Exit{}
	c.mu.Unlock()
	c.Relay.SetEnabled(false)
	c.Relay.DropAll()
	if was != "disconnected" {
		c.logf("Disconnected. Your normal connection is in use.")
	}
}

// SetMode switches between "iran" and "all".
func (c *Controller) SetMode(mode string) {
	if mode != "iran" && mode != "all" {
		return
	}
	c.mu.Lock()
	c.settings.Mode = mode
	s := c.settings
	c.mu.Unlock()
	_ = c.Dir.SaveSettings(s)
	c.Relay.SetMode(mode)
	c.Relay.DropAll()
	if mode == "all" {
		c.logf("Mode: all traffic through Iran")
	} else {
		c.logf("Mode: only Iranian sites through Iran")
	}
}

// SetAutoConnect saves whether to connect when the service starts.
func (c *Controller) SetAutoConnect(on bool) {
	c.mu.Lock()
	c.settings.AutoConnect = on
	s := c.settings
	c.mu.Unlock()
	_ = c.Dir.SaveSettings(s)
}

// Use puts url first (only while connected).
func (c *Controller) Use(url string) {
	if c.state_() != "connected" {
		return
	}
	urls := []string{url}
	found := false
	for _, u := range c.Relay.Upstreams() {
		if u == url {
			found = true
		} else {
			urls = append(urls, u)
		}
	}
	if !found {
		if _, ok := c.Pool.Get(url); !ok {
			return
		}
	}
	c.Relay.SetUpstreams(urls)
	c.Relay.DropAll()
	c.setExitFromPool(url)
	c.logf("Now using %s", url)
}

// Update refreshes the server list in the background.
func (c *Controller) Update() {
	c.mu.Lock()
	busy := c.updating
	ctx := c.ctx
	c.mu.Unlock()
	if !busy && c.busy.TryLock() {
		c.busy.Unlock()
		go c.updateList(ctx)
	}
}

// Add saves your own server; it is tested on the next list update.
func (c *Controller) Add(url string) bool {
	u := sources.AddCustom(c.Dir, url)
	if u != "" {
		c.logf("Added %s. It will be tested on the next list update.", u)
	}
	return u != ""
}

// RestartBrowser restarts a browser named in stale_browsers.
func (c *Controller) RestartBrowser(name string) {
	if c.RestartBrowserFunc == nil {
		return
	}
	for _, b := range c.stale() {
		if b == name {
			c.logf("Restarting %s ...", name)
			go c.RestartBrowserFunc(name)
		}
	}
}

func (c *Controller) stale() []string {
	if c.StaleBrowsersFunc == nil {
		return []string{}
	}
	if s := c.StaleBrowsersFunc(); s != nil {
		return s
	}
	return []string{}
}

// Log returns log lines newer than since.
func (c *Controller) Log(since int) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []string{}
	for _, l := range c.logs {
		if l.seq > since {
			out = append(out, l.text)
		}
	}
	return out
}

// Status is the answer of /api/status.
func (c *Controller) Status() api.Status {
	up, down, conns := c.Relay.Stats()
	servers := []api.Server{}
	for _, e := range c.Pool.Ranked() {
		servers = append(servers, api.Server{URL: e.URL, City: e.City, ISP: e.ISP, Latency: e.Latency})
	}
	stale := c.stale()
	c.mu.Lock()
	defer c.mu.Unlock()
	st := api.Status{
		State: c.state, Mode: c.settings.Mode, AutoConnect: c.settings.AutoConnect, Since: c.since,
		BytesUp: up, BytesDown: down, Connections: int(conns), Progress: c.progress,
		Updating: c.updating, PoolAgeHours: c.Pool.AgeHours(), Servers: servers,
		StaleBrowsers: stale, LogSeq: c.logSeq,
	}
	if c.state == "connected" {
		cur := c.Relay.Current()
		st.Current = &cur
		st.Exit = c.exit
	}
	return st
}
