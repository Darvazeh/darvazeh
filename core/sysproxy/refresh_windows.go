//go:build windows

package sysproxy

import "syscall"

const (
	internetOptionRefresh         = 37
	internetOptionSettingsChanged = 39
)

var internetSetOption = syscall.NewLazyDLL("wininet.dll").NewProc("InternetSetOptionW")

// RefreshWindows tells running WinINET programs (Edge, Chrome and most apps)
// that the proxy setting changed, so they reload it at once instead of on
// their next start.
func RefreshWindows() {
	if internetSetOption.Find() != nil {
		return
	}
	_, _, _ = internetSetOption.Call(0, internetOptionSettingsChanged, 0, 0)
	_, _, _ = internetSetOption.Call(0, internetOptionRefresh, 0, 0)
}
