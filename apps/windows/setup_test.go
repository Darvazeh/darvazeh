package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/darvazeh/darvazeh/core/firefox"
	"github.com/darvazeh/darvazeh/core/sysproxy"
)

// fakeProxy stands in for the Windows registry value AutoConfigURL.
type fakeProxy struct{ value string }

func (f *fakeProxy) Install(port int) (sysproxy.Backup, error) {
	old := f.value
	f.value = sysproxy.PACURL(port)
	return sysproxy.Backup{"AutoConfigURL": old}, nil
}
func (f *fakeProxy) Uninstall(b sysproxy.Backup) error { f.value = b["AutoConfigURL"]; return nil }
func (f *fakeProxy) Installed(port int) bool           { return f.value == sysproxy.PACURL(port) }

func newSetup(t *testing.T, proxy string) (Setup, *fakeProxy, string) {
	t.Helper()
	root := t.TempDir()
	prof := filepath.Join(root, "ff", "x.default")
	if err := os.MkdirAll(prof, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(prof, "prefs.js"), nil, 0o644)
	p := &fakeProxy{value: proxy}
	return Setup{Dir: filepath.Join(root, "app"), Proxy: p, FirefoxRoots: []string{filepath.Join(root, "ff")}}, p, prof
}

func TestSetupKeepsOldestBackupAndRestores(t *testing.T) {
	s, p, prof := newSetup(t, "http://corp/proxy.pac")
	if err := s.Install(8899); err != nil {
		t.Fatal(err)
	}
	if !p.Installed(8899) || !firefox.Installed(s.FirefoxRoots, 8899) {
		t.Fatal("not installed")
	}
	// The user changed the port: the backup must still hold the corporate PAC.
	if err := s.Install(9000); err != nil {
		t.Fatal(err)
	}
	if err := s.Uninstall(9000); err != nil {
		t.Fatal(err)
	}
	if p.value != "http://corp/proxy.pac" {
		t.Fatalf("restored %q", p.value)
	}
	if _, err := os.Stat(filepath.Join(prof, "user.js")); !os.IsNotExist(err) {
		t.Fatal("Firefox block left behind")
	}
	if _, err := os.Stat(s.backupPath()); !os.IsNotExist(err) {
		t.Fatal("backup left behind")
	}
}

func TestUninstallWithoutBackupLeavesForeignProxy(t *testing.T) {
	s, p, _ := newSetup(t, "http://corp/proxy.pac")
	if err := s.Uninstall(8899); err != nil {
		t.Fatal(err)
	}
	if p.value != "http://corp/proxy.pac" {
		t.Fatalf("touched a proxy that is not ours: %q", p.value)
	}
}

func TestInstallIsIdempotent(t *testing.T) {
	s, p, _ := newSetup(t, "")
	for i := 0; i < 3; i++ {
		if err := s.Install(8899); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Uninstall(8899); err != nil {
		t.Fatal(err)
	}
	if p.value != "" {
		t.Fatalf("value %q", p.value)
	}
}
