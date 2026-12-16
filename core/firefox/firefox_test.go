package firefox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func profile(t *testing.T, root, name string) string {
	t.Helper()
	d := filepath.Join(root, name)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "prefs.js"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return d
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestBlockMatchesLinuxApp(t *testing.T) {
	want := "// >>> Darvazeh (remove this block to undo)\n" +
		"user_pref(\"network.proxy.type\", 2);\n" +
		"user_pref(\"network.proxy.autoconfig_url\", \"http://127.0.0.1:8899/proxy.pac\");\n" +
		"user_pref(\"network.proxy.failover_direct\", true);\n" +
		"// <<< Darvazeh\n"
	if got := Block(8899); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestInstallUninstallKeepsUserPrefs(t *testing.T) {
	root := t.TempDir()
	a := profile(t, root, "a.default")
	b := profile(t, root, "b.dev")
	_ = os.MkdirAll(filepath.Join(root, "Crash Reports"), 0o755) // no prefs.js: not a profile
	mine := "user_pref(\"browser.startup.page\", 3);\n"
	if err := os.WriteFile(filepath.Join(a, "user.js"), []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}
	roots := []string{root, filepath.Join(root, "missing")}
	if Installed(roots, 8899) {
		t.Fatal("installed before Install")
	}
	for i := 0; i < 2; i++ { // twice: must not duplicate the block
		if err := Install(roots, 8899); err != nil {
			t.Fatal(err)
		}
	}
	if !Installed(roots, 8899) || Installed(roots, 9000) {
		t.Fatal("Installed is wrong")
	}
	if got := read(t, filepath.Join(a, "user.js")); got != mine+Block(8899) {
		t.Fatalf("a/user.js = %q", got)
	}
	if strings.Count(read(t, filepath.Join(b, "user.js")), "Darvazeh (remove") != 1 {
		t.Fatal("block duplicated")
	}
	if _, err := os.Stat(filepath.Join(root, "Crash Reports", "user.js")); err == nil {
		t.Fatal("wrote into a folder that is not a profile")
	}

	// Meanwhile Firefox copied the PAC into prefs.js.
	prefs := "user_pref(\"network.proxy.autoconfig_url\", \"http://127.0.0.1:8899/proxy.pac\");\n" +
		"user_pref(\"network.proxy.type\", 2);\nuser_pref(\"browser.startup.page\", 3);\n"
	if err := os.WriteFile(filepath.Join(b, "prefs.js"), []byte(prefs), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Uninstall(roots); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(a, "user.js")); got != mine {
		t.Fatalf("a/user.js after uninstall = %q", got)
	}
	if _, err := os.Stat(filepath.Join(b, "user.js")); !os.IsNotExist(err) {
		t.Fatal("empty user.js left behind")
	}
	if got := read(t, filepath.Join(b, "prefs.js")); got != "user_pref(\"browser.startup.page\", 3);\n" {
		t.Fatalf("prefs.js = %q", got)
	}
}

func TestStripLegacyAndCRLF(t *testing.T) {
	in := "a\r\n// >>> IranConnect (remove this block to undo)\r\nx\r\n// <<< IranConnect\r\nb\r\n"
	if got := strip(in); got != "a\nb\n" {
		t.Fatalf("got %q", got)
	}
}

func TestRoots(t *testing.T) {
	w := Roots("windows", `C:\Users\u`, `C:\Users\u\AppData\Roaming`)
	if len(w) != 1 || !strings.HasSuffix(w[0], filepath.Join("Mozilla", "Firefox", "Profiles")) {
		t.Fatal(w)
	}
	if r := Roots("darwin", "/Users/u", ""); r[0] != filepath.Join("/Users/u", "Library", "Application Support", "Firefox", "Profiles") {
		t.Fatal(r)
	}
	if r := Roots("linux", "/home/u", ""); len(r) != 4 || r[0] != filepath.Join("/home/u", ".mozilla", "firefox") {
		t.Fatal(r)
	}
}
