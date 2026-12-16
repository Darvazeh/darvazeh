// Package firefox points every Firefox profile at the Darvazeh PAC file.
//
// Firefox keeps its own proxy setting and, inside sandboxes such as the
// flatpak, ignores the system one, so each profile gets a user.js block that
// sets the PAC. The block is marked so Uninstall removes only what Darvazeh
// wrote. Ported from apps/linux/src/darvazeh/sysproxy.py.
package firefox

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	begin = "// >>> Darvazeh (remove this block to undo)"
	end   = "// <<< Darvazeh"
	// The project used to be called IranConnect; its blocks are removed too.
	legacyBegin = "// >>> IranConnect (remove this block to undo)"
	legacyEnd   = "// <<< IranConnect"
)

// PACURL is the address of the PAC file served by the relay.
func PACURL(port int) string { return fmt.Sprintf("http://127.0.0.1:%d/proxy.pac", port) }

// Roots lists the folders that hold Firefox profiles for goos, given the
// user's home folder and, on Windows, %APPDATA%.
func Roots(goos, home, appData string) []string {
	switch goos {
	case "windows":
		if appData == "" {
			appData = filepath.Join(home, "AppData", "Roaming")
		}
		return []string{filepath.Join(appData, "Mozilla", "Firefox", "Profiles")}
	case "darwin":
		return []string{filepath.Join(home, "Library", "Application Support", "Firefox", "Profiles")}
	default:
		return []string{
			filepath.Join(home, ".mozilla", "firefox"),
			filepath.Join(home, ".var", "app", "org.mozilla.firefox", ".mozilla", "firefox"),
			filepath.Join(home, ".var", "app", "org.mozilla.firefox", "config", "mozilla", "firefox"),
			filepath.Join(home, "snap", "firefox", "common", ".mozilla", "firefox"),
		}
	}
}

// DefaultRoots are the profile folders of the current user on this platform.
func DefaultRoots() []string {
	home, _ := os.UserHomeDir()
	return Roots(runtime.GOOS, home, os.Getenv("APPDATA"))
}

// Profiles lists the profile folders under roots: those that hold a prefs.js.
func Profiles(roots []string) []string {
	var found []string
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			d := filepath.Join(root, e.Name())
			if st, err := os.Stat(filepath.Join(d, "prefs.js")); err == nil && st.Mode().IsRegular() {
				found = append(found, d)
			}
		}
	}
	return found
}

// Block is what Install appends to user.js.
func Block(port int) string {
	return begin + "\n" +
		`user_pref("network.proxy.type", 2);` + "\n" +
		fmt.Sprintf(`user_pref("network.proxy.autoconfig_url", "%s");`, PACURL(port)) + "\n" +
		`user_pref("network.proxy.failover_direct", true);` + "\n" +
		end + "\n"
}

// strip removes every Darvazeh (and IranConnect) block from a user.js.
func strip(text string) string {
	var out []string
	skip, content := false, false
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		switch strings.TrimSpace(line) {
		case begin, legacyBegin:
			skip = true
			continue
		case end, legacyEnd:
			skip = false
			continue
		}
		if !skip {
			out = append(out, line)
			if strings.TrimSpace(line) != "" {
				content = true
			}
		}
	}
	if !content {
		return ""
	}
	return strings.TrimRight(strings.Join(out, "\n"), " \t\n") + "\n"
}

// Installed reports whether every profile under roots already has the block
// for port. It is false when there is no profile.
func Installed(roots []string, port int) bool {
	profiles := Profiles(roots)
	for _, d := range profiles {
		b, err := os.ReadFile(filepath.Join(d, "user.js"))
		if err != nil || !strings.Contains(strings.ReplaceAll(string(b), "\r\n", "\n"), Block(port)) {
			return false
		}
	}
	return len(profiles) > 0
}

// Install writes the block into user.js of every profile under roots,
// replacing an older block. It is safe to call on every start. Firefox reads
// user.js when it starts, so a Firefox that is already open needs one restart.
func Install(roots []string, port int) error {
	var errs []string
	for _, d := range Profiles(roots) {
		path := filepath.Join(d, "user.js")
		old, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			errs = append(errs, err.Error())
			continue
		}
		if err := os.WriteFile(path, []byte(strip(string(old))+Block(port)), 0o644); err != nil {
			errs = append(errs, err.Error())
		}
	}
	return joinErrs(errs)
}

// Uninstall removes the block from every profile under roots. user.js only
// sets prefs and prefs.js keeps the last value, so the proxy lines Darvazeh
// caused are taken out of prefs.js as well.
func Uninstall(roots []string) error {
	var errs []string
	for _, d := range Profiles(roots) {
		path := filepath.Join(d, "user.js")
		old, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		if s := strip(string(old)); s != "" {
			err = os.WriteFile(path, []byte(s), 0o644)
		} else {
			err = os.Remove(path)
		}
		if err != nil {
			errs = append(errs, err.Error())
		}
		if err := cleanPrefs(filepath.Join(d, "prefs.js")); err != nil {
			errs = append(errs, err.Error())
		}
	}
	return joinErrs(errs)
}

func cleanPrefs(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	txt := strings.ReplaceAll(string(b), "\r\n", "\n")
	if !strings.Contains(txt, "network.proxy.autoconfig_url") || !strings.Contains(txt, "127.0.0.1") {
		return nil
	}
	var keep []string
	for _, l := range strings.Split(strings.TrimRight(txt, "\n"), "\n") {
		if strings.HasPrefix(l, `user_pref("network.proxy.type"`) ||
			(strings.HasPrefix(l, `user_pref("network.proxy.autoconfig_url"`) && strings.Contains(l, "127.0.0.1")) {
			continue
		}
		keep = append(keep, l)
	}
	return os.WriteFile(path, []byte(strings.Join(keep, "\n")+"\n"), 0o644)
}

func joinErrs(errs []string) error {
	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("firefox: %s", strings.Join(errs, "; "))
}
