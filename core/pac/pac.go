// Package pac builds the proxy auto-config file that browsers load once.
//
// Browsers always ask the relay first; if the relay is not running they go
// DIRECT, so the internet never breaks when Darvazeh is closed.
package pac

import "fmt"

// File returns the PAC file for a relay listening on 127.0.0.1:port.
// Keep it byte-for-byte identical to pac() in apps/linux/src/darvazeh/relay.py.
func File(port int) string {
	return "function FindProxyForURL(url, host) {\n" +
		"  if (isPlainHostName(host) || host == 'localhost' || shExpMatch(host, '127.*') ||\n" +
		"      shExpMatch(host, '10.*') || shExpMatch(host, '192.168.*') || shExpMatch(host, '*.local'))\n" +
		"    return 'DIRECT';\n" +
		fmt.Sprintf("  return 'PROXY 127.0.0.1:%d; DIRECT';\n", port) +
		"}\n"
}
