//go:build !windows

package sysproxy

// RefreshWindows does nothing outside Windows.
func RefreshWindows() {}
