package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/darvazeh/darvazeh/core/firefox"
	"github.com/darvazeh/darvazeh/core/sysproxy"
)

// SystemProxy is the part of sysproxy.Windows that Setup uses; tests replace it.
type SystemProxy interface {
	Install(port int) (sysproxy.Backup, error)
	Uninstall(b sysproxy.Backup) error
	Installed(port int) bool
}

// Setup points Windows and Firefox at the PAC file once, and undoes it on
// uninstall. Connecting and disconnecting never touch these settings: when
// darvazehd is not running the PAC falls back to DIRECT (docs/how-it-works.md).
type Setup struct {
	Dir          string // %LOCALAPPDATA%\Darvazeh
	Proxy        SystemProxy
	FirefoxRoots []string
}

func (s Setup) backupPath() string { return filepath.Join(s.Dir, "sysproxy_backup.json") }

// Install is safe to call on every start.
func (s Setup) Install(port int) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	var errs []error
	if !s.Proxy.Installed(port) {
		b, err := s.Proxy.Install(port)
		if err != nil {
			errs = append(errs, err)
		} else if _, statErr := os.Stat(s.backupPath()); os.IsNotExist(statErr) {
			// Keep the oldest backup: that is the user's own setting.
			errs = append(errs, s.saveBackup(b))
		}
	}
	if !firefox.Installed(s.FirefoxRoots, port) {
		errs = append(errs, firefox.Install(s.FirefoxRoots, port))
	}
	return errors.Join(errs...)
}

// Uninstall puts back what Install found.
func (s Setup) Uninstall(port int) error {
	var errs []error
	b, haveBackup, err := s.loadBackup()
	if err != nil {
		errs = append(errs, err)
	}
	// Without a backup, only touch the setting if it is ours, so a proxy the
	// user set up themselves is never deleted.
	if haveBackup || s.Proxy.Installed(port) {
		errs = append(errs, s.Proxy.Uninstall(b))
	}
	errs = append(errs, firefox.Uninstall(s.FirefoxRoots))
	if err := os.Remove(s.backupPath()); err != nil && !os.IsNotExist(err) {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func (s Setup) saveBackup(b sysproxy.Backup) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return os.WriteFile(s.backupPath(), data, 0o644)
}

func (s Setup) loadBackup() (sysproxy.Backup, bool, error) {
	data, err := os.ReadFile(s.backupPath())
	if os.IsNotExist(err) {
		return sysproxy.Backup{}, false, nil
	}
	if err != nil {
		return sysproxy.Backup{}, false, err
	}
	var b sysproxy.Backup
	if err := json.Unmarshal(data, &b); err != nil {
		return sysproxy.Backup{}, false, err
	}
	return b, true, nil
}
