// Package sources downloads public proxy lists and keeps the Iranian ones.
//
// Two kinds of sources: lists the publisher already filtered to Iran
// (IranOnly), and big worldwide lists, of which only addresses inside Iranian
// IP blocks are kept. Every candidate is tested by package checker anyway.
// Ported from apps/linux/src/darvazeh/sources.py; sources.json is shared.
package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/darvazeh/darvazeh/core/config"
)

// Source is one entry of sources.json.
type Source struct {
	Name     string `json:"name"`
	IranOnly bool   `json:"iran_only"`
	Kind     string `json:"kind"`             // "lines" or "proxifly_json"
	Scheme   string `json:"scheme,omitempty"` // for lines without a scheme
	URL      string `json:"url"`
}

const gh = "https://raw.githubusercontent.com/"

// Defaults is written to sources.json on first run, so people can edit it.
var Defaults = []Source{
	{"Databay IR http", true, "lines", "http", gh + "databay-labs/free-proxy-list/master/by-country/ir/http.txt"},
	{"Databay IR socks4", true, "lines", "socks4", gh + "databay-labs/free-proxy-list/master/by-country/ir/socks4.txt"},
	{"Databay IR socks5", true, "lines", "socks5", gh + "databay-labs/free-proxy-list/master/by-country/ir/socks5.txt"},
	{"Proxifly IR", true, "proxifly_json", "", gh + "proxifly/free-proxy-list/main/proxies/countries/IR/data.json"},
	{"Proxifly all", false, "lines", "http", gh + "proxifly/free-proxy-list/main/proxies/all/data.txt"},
	{"TheSpeedX http", false, "lines", "http", gh + "TheSpeedX/PROXY-List/master/http.txt"},
	{"TheSpeedX socks4", false, "lines", "socks4", gh + "TheSpeedX/PROXY-List/master/socks4.txt"},
	{"TheSpeedX socks5", false, "lines", "socks5", gh + "TheSpeedX/PROXY-List/master/socks5.txt"},
	{"monosans http", false, "lines", "http", gh + "monosans/proxy-list/main/proxies/http.txt"},
}

var lineRe = regexp.MustCompile(`^(?:(http|https|socks4|socks5)://)?(\d{1,3}(?:\.\d{1,3}){3}):(\d{1,5})\s*$`)

// Fetch downloads url directly (never through the system proxy).
func Fetch(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Darvazeh/1.0")
	resp, err := directClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	return string(b), err
}

var directClient = &http.Client{Transport: &http.Transport{Proxy: nil}}

// Load reads sources.json, writing the defaults first if it does not exist.
func Load(d *config.Dir) []Source {
	if _, err := os.Stat(d.Sources()); os.IsNotExist(err) {
		_ = d.SaveJSON(d.Sources(), Defaults)
	}
	var s []Source
	if !config.LoadJSON(d.Sources(), &s) {
		return Defaults
	}
	return s
}

// Normalize returns scheme://ip:port, or "" if any part is invalid.
func Normalize(scheme, ip, port string) string {
	a := net.ParseIP(ip)
	if a == nil || a.To4() == nil {
		return ""
	}
	p, err := strconv.Atoi(port)
	if err != nil || p <= 0 || p >= 65536 {
		return ""
	}
	if scheme != "http" && scheme != "socks4" && scheme != "socks5" {
		return ""
	}
	return fmt.Sprintf("%s://%s:%d", scheme, a.To4(), p)
}

// ParseLine reads one "scheme://ip:port" or "ip:port" (then def is the scheme).
func ParseLine(line, def string) string {
	m := lineRe.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return ""
	}
	scheme := m[1]
	if scheme == "" {
		scheme = def
	}
	return Normalize(scheme, m[2], m[3])
}

// Parse returns the proxy URLs in a downloaded list.
func Parse(s Source, text string) []string {
	var out []string
	if s.Kind == "proxifly_json" {
		var items []struct {
			Proxy string `json:"proxy"`
		}
		if json.Unmarshal([]byte(text), &items) != nil {
			return out
		}
		for _, it := range items {
			if u := ParseLine(it.Proxy, ""); u != "" {
				out = append(out, u)
			}
		}
		return out
	}
	def := s.Scheme
	if def == "" {
		def = "http"
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if u := ParseLine(line, def); u != "" {
			out = append(out, u)
		}
	}
	return out
}

const customHeader = "# Your own proxies, one per line, e.g.\n# socks5://1.2.3.4:1080\n# http://5.6.7.8:3128\n"

// ReadCustom returns your own proxies from custom_proxies.txt.
func ReadCustom(d *config.Dir) []string {
	b, err := os.ReadFile(d.Custom())
	if os.IsNotExist(err) {
		if d.Ensure() == nil {
			_ = os.WriteFile(d.Custom(), []byte(customHeader), 0o644)
		}
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		if u := ParseLine(line, "http"); u != "" {
			out = append(out, u)
		}
	}
	return out
}

// AddCustom appends url to custom_proxies.txt and returns it normalized, or "" if invalid.
func AddCustom(d *config.Dir, url string) string {
	u := ParseLine(url, "http")
	if u == "" {
		return ""
	}
	for _, c := range ReadCustom(d) {
		if c == u {
			return u
		}
	}
	if d.Ensure() != nil {
		return ""
	}
	f, err := os.OpenFile(d.Custom(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return ""
	}
	defer f.Close()
	if _, err := f.WriteString(u + "\n"); err != nil {
		return ""
	}
	return u
}

// HostOf returns the IP of a proxy URL.
func HostOf(url string) string {
	_, rest, _ := strings.Cut(url, "://")
	h, _, err := net.SplitHostPort(rest)
	if err != nil {
		return rest
	}
	return h
}
