// Package testproxy is a minimal SOCKS5 proxy for tests.
package testproxy

import (
	"encoding/binary"
	"io"
	"net"
	"strconv"
	"testing"
)

// Socks5 starts a SOCKS5 proxy (no auth, domain-name requests only) and
// returns its address and a channel with every target it was asked for.
func Socks5(t testing.TB) (addr string, targets chan string) {
	t.Helper()
	return Socks5To(t, "")
}

// Socks5To is Socks5, but connects every request to fixed when it is not "".
func Socks5To(t testing.TB, fixed string) (addr string, targets chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	targets = make(chan string, 1000)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go serve(c, targets, fixed)
		}
	}()
	return ln.Addr().String(), targets
}

func serve(c net.Conn, targets chan string, fixed string) {
	defer c.Close()
	b := make([]byte, 5)
	if _, err := io.ReadFull(c, b[:3]); err != nil {
		return
	}
	c.Write([]byte{5, 0})
	if _, err := io.ReadFull(c, b[:5]); err != nil || b[3] != 3 {
		return
	}
	host := make([]byte, b[4])
	var p [2]byte
	io.ReadFull(c, host)
	io.ReadFull(c, p[:])
	target := net.JoinHostPort(string(host), strconv.Itoa(int(binary.BigEndian.Uint16(p[:]))))
	select {
	case targets <- target:
	default:
	}
	if fixed != "" {
		target = fixed
	}
	u, err := net.Dial("tcp", target)
	if err != nil {
		c.Write([]byte{5, 5, 0, 1, 0, 0, 0, 0, 0, 0})
		return
	}
	defer u.Close()
	c.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
	go func() { io.Copy(u, c); u.Close() }()
	io.Copy(c, u)
}
