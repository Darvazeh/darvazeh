// Package relay is the local HTTP proxy on 127.0.0.1 that browsers reach
// through the PAC file. Ported from apps/linux/src/darvazeh/relay.py.
//
// Every proxied connection goes through the current Iranian proxy. Free
// proxies are flaky, so connections race several of them and the relay
// switches to another on its own when one dies; system settings never change
// while connected. In "iran" mode only Iranian destinations (.ir, the domain
// list in settings, hosts inside Iranian IP blocks) use the proxy; the rest,
// and everything while disconnected, connects directly.
//
// Requests addressed to the relay itself (origin form, like /proxy.pac or
// /api/status) go to Local, which serves the PAC file and the local API.
package relay

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/darvazeh/darvazeh/core/sources"
	"github.com/darvazeh/darvazeh/core/upstream"
)

// Racing: up to RaceWidth proxies are tried for one connection, a new one
// every RaceDelay while none has answered.
var (
	RaceWidth = 6
	RaceDelay = 2 * time.Second
)

const dnsTTL = 10 * time.Minute

// Relay routes browser traffic. The zero value is not usable; call New.
type Relay struct {
	// Local serves requests addressed to the relay itself.
	Local http.Handler
	// OnSwitch is called when the relay moves to another proxy on its own.
	OnSwitch func(proxy, reason string)

	mu          sync.Mutex
	upstreams   []string
	idx         int
	mode        string
	enabled     bool
	iranDomains []string
	ranges      *sources.Ranges
	slowCount   int
	dns         map[string]dnsHit
	clients     map[net.Conn]int

	bytesUp, bytesDown atomic.Int64
	connections        atomic.Int64
	transports         sync.Map // upstream URL or "" -> *http.Transport
}

type dnsHit struct {
	iran bool
	at   time.Time
}

// New returns a relay in "iran" mode, disabled (everything direct).
func New(ranges *sources.Ranges) *Relay {
	return &Relay{mode: "iran", ranges: ranges, dns: map[string]dnsHit{}, clients: map[net.Conn]int{},
		OnSwitch: func(string, string) {}}
}

// ---------------------------------------------------------------- control

// Current is the proxy tried first, "" if none.
func (r *Relay) Current() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.upstreams) == 0 {
		return ""
	}
	return r.upstreams[r.idx]
}

// Upstreams returns the proxies in use, in order.
func (r *Relay) Upstreams() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := append([]string(nil), r.upstreams[r.idx:]...)
	return append(out, r.upstreams[:r.idx]...)
}

// SetUpstreams replaces the proxy list; the first one is used first.
func (r *Relay) SetUpstreams(urls []string) {
	r.mu.Lock()
	r.upstreams, r.idx = append([]string(nil), urls...), 0
	r.mu.Unlock()
}

// SetEnabled turns proxying on (connected) or off (everything direct).
func (r *Relay) SetEnabled(on bool) { r.mu.Lock(); r.enabled = on; r.mu.Unlock() }

// SetMode sets "iran" or "all".
func (r *Relay) SetMode(m string) { r.mu.Lock(); r.mode = m; r.mu.Unlock() }

// Mode returns "iran" or "all".
func (r *Relay) Mode() string { r.mu.Lock(); defer r.mu.Unlock(); return r.mode }

// SetIranDomains sets extra domains that always count as Iranian.
func (r *Relay) SetIranDomains(d []string) {
	r.mu.Lock()
	r.iranDomains = make([]string, len(d))
	for i, s := range d {
		r.iranDomains[i] = strings.ToLower(strings.TrimSuffix(s, "."))
	}
	r.mu.Unlock()
}

// Stats returns bytes sent, bytes received and open proxied connections.
func (r *Relay) Stats() (up, down, conns int64) {
	return r.bytesUp.Load(), r.bytesDown.Load(), r.connections.Load()
}

// Rotate moves to the next proxy, unless someone already moved away from failed.
func (r *Relay) Rotate(reason, failed string) {
	r.mu.Lock()
	if len(r.upstreams) == 0 || (failed != "" && r.upstreams[r.idx] != failed) {
		r.mu.Unlock()
		return
	}
	r.idx = (r.idx + 1) % len(r.upstreams)
	cur := r.upstreams[r.idx]
	r.slowCount = 0
	r.mu.Unlock()
	r.OnSwitch(cur, reason)
}

// SwitchTo makes url the first proxy.
func (r *Relay) SwitchTo(url, reason string) {
	r.mu.Lock()
	i := -1
	for j, u := range r.upstreams {
		if u == url {
			i = j
		}
	}
	if i < 0 || i == r.idx {
		r.mu.Unlock()
		return
	}
	r.idx, r.slowCount = i, 0
	r.mu.Unlock()
	r.OnSwitch(url, reason)
}

// DropAll closes every open proxied connection so browsers reconnect through
// the new route (they keep reusing connections opened before a change).
func (r *Relay) DropAll() {
	r.mu.Lock()
	cs := r.clients
	r.clients = map[net.Conn]int{}
	r.mu.Unlock()
	for c := range cs {
		_ = c.Close()
	}
}

func (r *Relay) candidates(n int) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := len(r.upstreams)
	if n > k {
		n = k
	}
	out := make([]string, n)
	for i := range out {
		out[i] = r.upstreams[(r.idx+i)%k]
	}
	return out
}

// ---------------------------------------------------------------- routing

// decide returns true/false, or nil when the destination IP decides.
func (r *Relay) decide(host string) *bool {
	yes, no := true, false
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.enabled || len(r.upstreams) == 0 {
		return &no
	}
	if h == "localhost" || strings.HasPrefix(h, "127.") || h == "::1" {
		return &no
	}
	if r.mode == "all" || strings.HasSuffix(h, ".ir") {
		return &yes
	}
	for _, d := range r.iranDomains {
		if h == d || strings.HasSuffix(h, "."+d) {
			return &yes
		}
	}
	return nil
}

// NeedsProxy reports whether traffic to host should go through Iran.
func (r *Relay) NeedsProxy(ctx context.Context, host string) bool {
	if v := r.decide(host); v != nil {
		return *v
	}
	if r.ranges == nil {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		return r.ranges.Contains(host)
	}
	r.mu.Lock()
	hit, ok := r.dns[host]
	r.mu.Unlock()
	if ok && time.Since(hit.at) < dnsTTL {
		return hit.iran
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	iran := false
	if ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", host); err == nil && len(ips) > 0 {
		iran = r.ranges.Contains(ips[0].String())
	}
	r.mu.Lock()
	r.dns[host] = dnsHit{iran, time.Now()}
	r.mu.Unlock()
	return iran
}

var direct = &net.Dialer{Timeout: upstream.ConnectTimeout, KeepAlive: 30 * time.Second}

// Open connects to host:port through Iran or directly, as routing decides.
func (r *Relay) Open(ctx context.Context, host string, port int) (net.Conn, error) {
	if !r.NeedsProxy(ctx, host) {
		return direct.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	}
	return r.race(ctx, host, port)
}

type result struct {
	up   string
	conn net.Conn
	err  error
}

// race starts with the current proxy and, every RaceDelay without an answer,
// also tries the next one. The first to answer wins; the rest are cancelled.
func (r *Relay) race(ctx context.Context, host string, port int) (net.Conn, error) {
	cands := r.candidates(RaceWidth)
	if len(cands) == 0 {
		return nil, &upstream.DeadError{Err: errors.New("no Iranian proxies in the list")}
	}
	cur := cands[0]
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan result, len(cands))
	errs := map[string]error{}
	started, finished := 0, 0
	start := func() {
		up := cands[started]
		started++
		go func() {
			c, err := upstream.Dial(ctx, up, host, port)
			results <- result{up, c, err}
		}()
	}
	start()
	timer := time.NewTimer(RaceDelay)
	defer timer.Stop()
	var win *result
	for win == nil && finished < started {
		select {
		case res := <-results:
			finished++
			if res.err == nil {
				win = &res
				break
			}
			errs[res.up] = res.err
			if finished == started && started < len(cands) {
				start() // everyone so far failed: try the next one now
				timer.Reset(RaceDelay)
			}
		case <-timer.C:
			if started < len(cands) {
				start()
				timer.Reset(RaceDelay)
			}
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	cancel()
	go func(n int) { // close late winners
		for ; n > 0; n-- {
			if res := <-results; res.conn != nil {
				res.conn.Close()
			}
		}
	}(started - finished)
	if win != nil {
		switch {
		case win.up == cur:
			r.mu.Lock()
			r.slowCount = 0
			r.mu.Unlock()
		case upstream.IsDead(errs[cur]):
			r.SwitchTo(win.up, "previous proxy stopped answering")
		default:
			r.mu.Lock()
			r.slowCount++
			slow := r.slowCount >= 3
			r.mu.Unlock()
			if slow { // the current one keeps losing the race
				r.SwitchTo(win.up, "a faster proxy keeps answering first")
			}
		}
		return win.conn, nil
	}
	if upstream.IsDead(errs[cur]) && len(cands) > 1 {
		r.SwitchTo(cands[1], "proxy stopped answering")
	}
	allTarget := len(errs) > 0
	for _, e := range errs {
		var te *upstream.TargetError
		if !errors.As(e, &te) {
			allTarget = false
		}
	}
	if allTarget {
		return nil, errs[cur]
	}
	return nil, &upstream.DeadError{Err: errors.New("no Iranian proxy answered")}
}

// ---------------------------------------------------------------- serving

type connKey struct{}

// ConnContext is for http.Server.ConnContext: it lets DropAll find connections.
func (r *Relay) ConnContext(ctx context.Context, c net.Conn) context.Context {
	return context.WithValue(ctx, connKey{}, c)
}

func (r *Relay) track(ctx context.Context) func() {
	c, _ := ctx.Value(connKey{}).(net.Conn)
	r.connections.Add(1)
	if c != nil {
		r.mu.Lock()
		r.clients[c]++
		r.mu.Unlock()
	}
	return func() {
		r.connections.Add(-1)
		if c != nil {
			r.mu.Lock()
			if r.clients[c]--; r.clients[c] <= 0 {
				delete(r.clients, c)
			}
			r.mu.Unlock()
		}
	}
}

// ServeHTTP proxies CONNECT and absolute-form requests and hands the rest to Local.
func (r *Relay) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	switch {
	case req.Method == http.MethodConnect:
		defer r.track(req.Context())()
		r.serveConnect(w, req)
	case req.URL.IsAbs():
		defer r.track(req.Context())()
		r.serveHTTP(w, req)
	case r.Local != nil:
		r.Local.ServeHTTP(w, req)
	default:
		http.NotFound(w, req)
	}
}

func fail(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Connection", "close")
	w.WriteHeader(http.StatusBadGateway)
	_, _ = io.WriteString(w, "Darvazeh: "+err.Error())
}

func (r *Relay) serveConnect(w http.ResponseWriter, req *http.Request) {
	host, port, err := upstream.SplitHostPort(req.Host)
	if err != nil {
		host, port = req.Host, 443
	}
	up, err := r.Open(req.Context(), host, port)
	if err != nil {
		fail(w, err)
		return
	}
	defer up.Close()
	hj, ok := w.(http.Hijacker)
	if !ok {
		fail(w, errors.New("cannot hijack"))
		return
	}
	c, buf, err := hj.Hijack()
	if err != nil {
		return
	}
	defer c.Close()
	if _, err := io.WriteString(c, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	if n := buf.Reader.Buffered(); n > 0 {
		b, _ := buf.Reader.Peek(n)
		if _, err := up.Write(b); err != nil {
			return
		}
		r.bytesUp.Add(int64(n))
	}
	r.splice(c, up)
}

func (r *Relay) splice(client, up net.Conn) {
	done := make(chan struct{})
	go func() {
		n, _ := io.Copy(up, client)
		r.bytesUp.Add(n)
		closeWrite(up)
		close(done)
	}()
	n, _ := io.Copy(client, up)
	r.bytesDown.Add(n)
	closeWrite(client)
	<-done
}

func closeWrite(c net.Conn) {
	if cw, ok := c.(interface{ CloseWrite() error }); ok {
		_ = cw.CloseWrite()
	} else {
		_ = c.Close()
	}
}

// transport for plain HTTP: through an HTTP upstream in absolute form when
// that is the current proxy, otherwise over a tunnel from Open.
func (r *Relay) transport(viaHTTPProxy string) *http.Transport {
	if t, ok := r.transports.Load(viaHTTPProxy); ok {
		return t.(*http.Transport)
	}
	var t *http.Transport
	if viaHTTPProxy != "" {
		t = upstream.Transport(viaHTTPProxy)
		t.DisableKeepAlives = false
	} else {
		t = &http.Transport{Proxy: nil, DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			h, p, err := upstream.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			return r.Open(ctx, h, p)
		}}
	}
	t.MaxIdleConnsPerHost = 4
	t.IdleConnTimeout = 30 * time.Second
	t.ResponseHeaderTimeout = 60 * time.Second
	actual, _ := r.transports.LoadOrStore(viaHTTPProxy, t)
	return actual.(*http.Transport)
}

var hopHeaders = []string{"Connection", "Proxy-Connection", "Keep-Alive", "Proxy-Authenticate",
	"Proxy-Authorization", "Te", "Trailer", "Transfer-Encoding", "Upgrade"}

type countingReader struct {
	io.ReadCloser
	n *atomic.Int64
}

func (c countingReader) Read(p []byte) (int, error) {
	n, err := c.ReadCloser.Read(p)
	c.n.Add(int64(n))
	return n, err
}

func (r *Relay) serveHTTP(w http.ResponseWriter, req *http.Request) {
	via := ""
	if cur := r.Current(); strings.HasPrefix(cur, "http://") && r.NeedsProxy(req.Context(), req.URL.Hostname()) {
		via = cur
	}
	out := req.Clone(req.Context())
	out.RequestURI = ""
	for _, h := range hopHeaders {
		out.Header.Del(h)
	}
	if req.Body != nil {
		out.Body = countingReader{req.Body, &r.bytesUp}
	}
	resp, err := r.transport(via).RoundTrip(out)
	if err != nil {
		if via != "" {
			r.Rotate(fmt.Sprintf("proxy stopped answering (%v)", err), via)
		}
		fail(w, err)
		return
	}
	defer resp.Body.Close()
	for _, h := range hopHeaders {
		resp.Header.Del(h)
	}
	for k, vs := range resp.Header {
		w.Header()[k] = vs
	}
	w.WriteHeader(resp.StatusCode)
	n, _ := io.Copy(flushWriter{w}, resp.Body)
	r.bytesDown.Add(n)
}

type flushWriter struct{ w http.ResponseWriter }

func (f flushWriter) Write(p []byte) (int, error) {
	n, err := f.w.Write(p)
	if fl, ok := f.w.(http.Flusher); ok {
		fl.Flush()
	}
	return n, err
}

// Serve runs the relay on ln until ctx is done.
func (r *Relay) Serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{Handler: r, ConnContext: r.ConnContext, ReadHeaderTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	err := srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
