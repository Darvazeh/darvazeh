// Package sysproxy points the operating system's proxy settings at the
// Darvazeh PAC file, once, and restores them on uninstall.
//
// Browsers then always ask the relay first and fall back to DIRECT when it is
// not running, so connecting and disconnecting never touch these settings
// again (see docs/how-it-works.md).
//
// Linux is still handled by apps/linux/src/darvazeh/sysproxy.py.
package sysproxy

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrUnsupported is returned on platforms without an implementation yet.
var ErrUnsupported = errors.New("sysproxy: not implemented on this platform")

// PACURL is the address of the PAC file served by the relay.
func PACURL(port int) string { return fmt.Sprintf("http://127.0.0.1:%d/proxy.pac", port) }

// Runner runs a command and returns its standard output. Tests replace it.
type Runner func(name string, args ...string) (string, error)

// Exec runs real commands.
func Exec(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	return strings.TrimSpace(string(out)), err
}

// Backup is what Install found before it changed anything, so Uninstall can put it back.
type Backup map[string]string
