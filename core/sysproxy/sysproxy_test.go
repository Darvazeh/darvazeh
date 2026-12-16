package sysproxy

import (
	"strings"
	"testing"
)

// fake answers commands from a table and records every call.
type fake struct {
	answers map[string]string
	calls   []string
}

func (f *fake) run(name string, args ...string) (string, error) {
	cmd := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, cmd)
	return f.answers[cmd], nil
}

func TestWindowsInstallKeepsOldValue(t *testing.T) {
	f := &fake{answers: map[string]string{
		"reg query " + winKey + " /v AutoConfigURL": "\n" + winKey + "\n    AutoConfigURL    REG_SZ    http://corp/proxy.pac\n",
	}}
	w := Windows{Run: f.run}
	b, err := w.Install(8899)
	if err != nil {
		t.Fatal(err)
	}
	if b["AutoConfigURL"] != "http://corp/proxy.pac" {
		t.Fatalf("backup = %q", b)
	}
	want := "reg add " + winKey + " /v AutoConfigURL /t REG_SZ /d http://127.0.0.1:8899/proxy.pac /f"
	if f.calls[len(f.calls)-1] != want {
		t.Fatalf("last call %q, want %q", f.calls[len(f.calls)-1], want)
	}
	if err := w.Uninstall(b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.calls[len(f.calls)-1], "/d http://corp/proxy.pac") {
		t.Fatalf("did not restore: %q", f.calls[len(f.calls)-1])
	}
}

func TestWindowsUninstallDeletesWhenNothingBefore(t *testing.T) {
	f := &fake{answers: map[string]string{}}
	w := Windows{Run: f.run}
	b, _ := w.Install(8899)
	_ = w.Uninstall(b)
	if got := f.calls[len(f.calls)-1]; got != "reg delete "+winKey+" /v AutoConfigURL /f" {
		t.Fatalf("got %q", got)
	}
}

func TestMacOSInstallSkipsDisabledServices(t *testing.T) {
	f := &fake{answers: map[string]string{
		"networksetup -listallnetworkservices":              "An asterisk (*) denotes that a network service is disabled.\nWi-Fi\n*Thunderbolt Bridge\nUSB 10/100/1000 LAN\n",
		"networksetup -getautoproxyurl Wi-Fi":               "URL: (null)\nEnabled: No\n",
		"networksetup -getautoproxyurl USB 10/100/1000 LAN": "URL: http://corp/proxy.pac\nEnabled: Yes\n",
	}}
	m := MacOS{Run: f.run}
	b, err := m.Install(8899)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 2 || b["USB 10/100/1000 LAN"] != "http://corp/proxy.pac\tYes" || b["Wi-Fi"] != "\tNo" {
		t.Fatalf("backup = %q", b)
	}
	joined := strings.Join(f.calls, "\n")
	if strings.Contains(joined, "Thunderbolt") {
		t.Fatal("touched a disabled service")
	}
	if !strings.Contains(joined, "networksetup -setautoproxyurl Wi-Fi http://127.0.0.1:8899/proxy.pac") {
		t.Fatalf("Wi-Fi not set:\n%s", joined)
	}
	f.calls = nil
	if err := m.Uninstall(b); err != nil {
		t.Fatal(err)
	}
	joined = strings.Join(f.calls, "\n")
	if !strings.Contains(joined, "-setautoproxystate Wi-Fi off") || !strings.Contains(joined, "-setautoproxyurl USB 10/100/1000 LAN http://corp/proxy.pac") {
		t.Fatalf("restore wrong:\n%s", joined)
	}
}

func TestWindowsInstalled(t *testing.T) {
	f := &fake{answers: map[string]string{
		"reg query " + winKey + " /v AutoConfigURL": "    AutoConfigURL    REG_SZ    http://127.0.0.1:8899/proxy.pac\n",
	}}
	w := Windows{Run: f.run}
	if !w.Installed(8899) || w.Installed(9000) {
		t.Fatal("Installed is wrong")
	}
}
