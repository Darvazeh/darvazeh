package sysproxy

import "strings"

// Windows keeps the per-user proxy setting (used by Edge, Chrome and most apps
// through WinINET) in this registry key. Writing AutoConfigURL there needs no
// administrator rights. Firefox has its own setting and is handled separately.
const winKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// Windows installs and removes the PAC on Windows using reg.exe.
type Windows struct{ Run Runner }

// Install sets AutoConfigURL and returns the previous value. Running
// browsers are told at once (RefreshWindows).
func (w Windows) Install(port int) (Backup, error) {
	old, _ := w.query("AutoConfigURL")
	if _, err := w.Run("reg", "add", winKey, "/v", "AutoConfigURL", "/t", "REG_SZ", "/d", PACURL(port), "/f"); err != nil {
		return nil, err
	}
	RefreshWindows()
	return Backup{"AutoConfigURL": old}, nil
}

// Installed reports whether AutoConfigURL already points at the PAC for port.
func (w Windows) Installed(port int) bool {
	v, err := w.query("AutoConfigURL")
	return err == nil && v == PACURL(port)
}

// Uninstall restores the value Install found, or deletes it if there was none.
func (w Windows) Uninstall(b Backup) error {
	defer RefreshWindows()
	if old := b["AutoConfigURL"]; old != "" {
		_, err := w.Run("reg", "add", winKey, "/v", "AutoConfigURL", "/t", "REG_SZ", "/d", old, "/f")
		return err
	}
	_, err := w.Run("reg", "delete", winKey, "/v", "AutoConfigURL", "/f")
	return err
}

// query reads one REG_SZ value. reg.exe prints e.g.
//
//	AutoConfigURL    REG_SZ    http://example/proxy.pac
func (w Windows) query(name string) (string, error) {
	out, err := w.Run("reg", "query", winKey, "/v", name)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) >= 3 && f[0] == name && f[1] == "REG_SZ" {
			return strings.Join(f[2:], " "), nil
		}
	}
	return "", nil
}
