// Package upstream opens connections through an Iranian proxy
// (http CONNECT, SOCKS4 or SOCKS5) and builds HTTP clients that use one.
package upstream

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Timeouts for reaching a proxy and for its handshake.
const (
	ConnectTimeout   = 12 * time.Second
	HandshakeTimeout = 12 * time.Second
)

// DeadError means the proxy itself failed (refused, timed out): switch proxy.
type DeadError struct{ Err error }

func (e *DeadError) Error() string { return e.Err.Error() }
func (e *DeadError) Unwrap() error { return e.Err }

// TargetError means the proxy works but refused this destination: keep it.
type TargetError struct{ Msg string }

func (e *TargetError) Error() string { return e.Msg }

// IsDead reports whether err is a DeadError.
func IsDead(err error) bool { var d *DeadError; return errors.As(err, &d) }

func dead(format string, a ...any) error { return &DeadError{fmt.Errorf(format, a...)} }

var dialer = &net.Dialer{Timeout: ConnectTimeout, KeepAlive: 30 * time.Second}

// Dial connects to host:port through proxy (scheme://ip:port).
func Dial(ctx context.Context, proxy, host string, port int) (net.Conn, error) {
	scheme, addr, ok := strings.Cut(proxy, "://")
	if !ok {
		return nil, dead("bad proxy %q", proxy)
	}
	dctx, cancel := context.WithTimeout(ctx, ConnectTimeout)
	c, err := dialer.DialContext(dctx, "tcp", addr)
	cancel()
	if err != nil {
		return nil, dead("cannot reach proxy: %v", err)
	}
	// Abort the handshake when ctx is cancelled (another proxy won the race).
	stop := context.AfterFunc(ctx, func() { _ = c.SetDeadline(time.Unix(1, 0)) })
	_ = c.SetDeadline(time.Now().Add(HandshakeTimeout))
	switch scheme {
	case "http":
		err = httpConnect(c, host, port)
	case "socks5":
		err = socks5(c, host, port)
	case "socks4":
		err = socks4(ctx, c, host, port)
	default:
		err = dead("unsupported scheme %s", scheme)
	}
	cancelled := !stop()
	if err == nil && cancelled {
		err = ctx.Err()
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	_ = c.SetDeadline(time.Time{})
	return c, nil
}

type bufConn struct {
	net.Conn
	r *bufio.Reader
}

func (b *bufConn) Read(p []byte) (int, error) { return b.r.Read(p) }

func httpConnect(c net.Conn, host string, port int) error {
	hp := net.JoinHostPort(host, strconv.Itoa(port))
	if _, err := fmt.Fprintf(c, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", hp, hp); err != nil {
		return dead("proxy write: %v", err)
	}
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, &http.Request{Method: "CONNECT"})
	if err != nil {
		return dead("no reply from proxy: %v", err)
	}
	if resp.StatusCode != 200 {
		return &TargetError{"proxy answered " + resp.Status}
	}
	if br.Buffered() > 0 { // rare: data right after the 200
		return &TargetError{"proxy sent data early"}
	}
	return nil
}

func socks5(c net.Conn, host string, port int) error {
	if _, err := c.Write([]byte{5, 1, 0}); err != nil {
		return dead("socks5 write: %v", err)
	}
	var g [2]byte
	if _, err := io.ReadFull(c, g[:]); err != nil {
		return dead("socks5 greeting failed: %v", err)
	}
	if g[0] != 5 || g[1] != 0 {
		return dead("socks5 proxy wants authentication")
	}
	if len(host) > 255 {
		return &TargetError{"host name too long"}
	}
	req := []byte{5, 1, 0, 3, byte(len(host))}
	req = append(req, host...)
	req = binary.BigEndian.AppendUint16(req, uint16(port))
	if _, err := c.Write(req); err != nil {
		return dead("socks5 write: %v", err)
	}
	var h [4]byte
	if _, err := io.ReadFull(c, h[:]); err != nil {
		return dead("socks5 reply failed: %v", err)
	}
	if h[1] != 0 {
		return &TargetError{fmt.Sprintf("socks5 error %d", h[1])}
	}
	n := 0
	switch h[3] {
	case 1:
		n = 4
	case 4:
		n = 16
	default:
		var l [1]byte
		if _, err := io.ReadFull(c, l[:]); err != nil {
			return dead("socks5 reply failed: %v", err)
		}
		n = int(l[0])
	}
	if _, err := io.ReadFull(c, make([]byte, n+2)); err != nil {
		return dead("socks5 reply failed: %v", err)
	}
	return nil
}

func socks4(ctx context.Context, c net.Conn, host string, port int) error {
	ip := net.ParseIP(host).To4()
	if ip == nil {
		ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", host)
		if err != nil || len(ips) == 0 {
			return &TargetError{"cannot resolve " + host}
		}
		ip = ips[0].To4()
	}
	req := []byte{4, 1}
	req = binary.BigEndian.AppendUint16(req, uint16(port))
	req = append(append(req, ip...), 0)
	if _, err := c.Write(req); err != nil {
		return dead("socks4 write: %v", err)
	}
	var r [8]byte
	if _, err := io.ReadFull(c, r[:]); err != nil {
		return dead("socks4 reply failed: %v", err)
	}
	if r[1] != 0x5A {
		return &TargetError{fmt.Sprintf("socks4 rejected (%d)", r[1])}
	}
	return nil
}

// SplitHostPort is net.SplitHostPort with a numeric port.
func SplitHostPort(hp string) (string, int, error) {
	h, p, err := net.SplitHostPort(hp)
	if err != nil {
		return "", 0, err
	}
	n, err := strconv.Atoi(p)
	return h, n, err
}

// Transport returns an http.Transport that sends every request through proxy.
// HTTP proxies get plain-HTTP requests in absolute form (many refuse CONNECT
// to port 80); SOCKS proxies carry a tunnel.
func Transport(proxy string) *http.Transport {
	t := &http.Transport{
		Proxy:               nil,
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: HandshakeTimeout,
	}
	if strings.HasPrefix(proxy, "http://") {
		u, _ := url.Parse(proxy)
		t.Proxy = http.ProxyURL(u)
		t.DialContext = dialer.DialContext
		return t
	}
	t.DialContext = func(ctx context.Context, _, addr string) (net.Conn, error) {
		h, p, err := SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		return Dial(ctx, proxy, h, p)
	}
	return t
}
