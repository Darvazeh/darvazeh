package scan

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"

	"github.com/darvazeh/darvazeh/core/sources"
)

// Files for Shadowrocket on iPhone and iPad (docs/ios.md). Shadowrocket has
// no SOCKS4, so only socks5 and http servers are used.

// IOSMaxServers is how many servers go into the Shadowrocket files.
const IOSMaxServers = 40

// IOSTestURL is what Shadowrocket opens through each server to pick the fastest.
const IOSTestURL = "http://www.digikala.com/"

// iosServers returns the usable servers, best first, with unique names.
func iosServers(l sources.CheckedList) (names []string, servers []sources.Checked) {
	for _, c := range l.Proxies {
		if len(servers) == IOSMaxServers {
			break
		}
		if !strings.HasPrefix(c.URL, "socks5://") && !strings.HasPrefix(c.URL, "http://") {
			continue
		}
		city := clean(c.City)
		if city == "" {
			city = "Iran"
		}
		names = append(names, fmt.Sprintf("IR %02d %s", len(servers)+1, city))
		servers = append(servers, c)
	}
	return names, servers
}

// clean keeps a name safe inside a config line.
func clean(s string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		switch r {
		case ',', '=', '#', '\n', '\r', '[', ']':
			return ' '
		}
		return r
	}, s)), " ")
}

// ShadowrocketConf is a Shadowrocket config: the servers, a group that keeps
// the fastest one, and rules. With all=false only Iranian sites (the .ir
// domain, the app's iran_domains and Iranian IPs) go through Iran, like the
// app's default mode; with all=true everything does.
func ShadowrocketConf(l sources.CheckedList, iranDomains []string, all bool) string {
	names, servers := iosServers(l)
	var b strings.Builder
	mode := "only Iranian sites go through Iran"
	if all {
		mode = "everything goes through Iran"
	}
	fmt.Fprintf(&b, "# Darvazeh for Shadowrocket: %s.\n", mode)
	b.WriteString("# Rewritten every 30 minutes with servers that worked from Iran minutes ago.\n")
	b.WriteString("# Update it in Shadowrocket: Config > this file > Update. Guide: https://github.com/darvazeh/darvazeh/blob/main/docs/ios.md\n\n")
	b.WriteString("[General]\n")
	b.WriteString("skip-proxy = 192.168.0.0/16, 10.0.0.0/8, 172.16.0.0/12, localhost, *.local, captive.apple.com\n")
	b.WriteString("dns-server = system\n")
	b.WriteString("ipv6 = false\n")
	b.WriteString("update-url = " + sources.CheckedBase + (map[bool]string{false: "ios/iran.conf", true: "ios/all.conf"})[all] + "\n\n")
	b.WriteString("[Proxy]\n")
	for i, c := range servers {
		scheme, rest, _ := strings.Cut(c.URL, "://")
		host, port, _ := strings.Cut(rest, ":")
		if scheme == "socks5" {
			fmt.Fprintf(&b, "%s = socks5, %s, %s\n", names[i], host, port)
		} else {
			fmt.Fprintf(&b, "%s = http, %s, %s\n", names[i], host, port)
		}
	}
	b.WriteString("\n[Proxy Group]\n")
	if len(names) == 0 {
		b.WriteString("Iran = select, DIRECT\n")
	} else {
		fmt.Fprintf(&b, "Iran = url-test, %s, url=%s, interval=600, timeout=5, tolerance=100\n", strings.Join(names, ", "), IOSTestURL)
	}
	b.WriteString("\n[Rule]\n")
	if all {
		b.WriteString("FINAL, Iran\n")
		return b.String()
	}
	b.WriteString("DOMAIN-SUFFIX, ir, Iran\n")
	for _, d := range iranDomains {
		fmt.Fprintf(&b, "DOMAIN-SUFFIX, %s, Iran\n", clean(d))
	}
	b.WriteString("GEOIP, IR, Iran\n")
	b.WriteString("FINAL, DIRECT\n")
	return b.String()
}

// Subscription is a Shadowrocket subscription: one share link per server,
// base64 encoded. Each link is socks:// or http:// with base64("host:port")
// and the name in ?remarks=.
func Subscription(l sources.CheckedList) string {
	names, servers := iosServers(l)
	var lines []string
	for i, c := range servers {
		scheme, rest, _ := strings.Cut(c.URL, "://")
		if scheme == "socks5" {
			scheme = "socks"
		}
		lines = append(lines, scheme+"://"+base64.RawURLEncoding.EncodeToString([]byte(rest))+
			"?remarks="+url.QueryEscape(names[i]))
	}
	return base64.StdEncoding.EncodeToString([]byte(strings.Join(lines, "\n") + "\n"))
}
