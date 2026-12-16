package sysproxy

import (
	"strings"
)

// MacOS installs and removes the PAC on macOS using networksetup.
// macOS keeps the proxy setting per network service (Wi-Fi, Ethernet, ...),
// so it is set on every enabled service. Changing it asks once for an
// administrator password.
type MacOS struct{ Run Runner }

// Services lists the enabled network services. networksetup prints a header
// line first and marks disabled services with a leading "*".
func (m MacOS) Services() ([]string, error) {
	out, err := m.Run("networksetup", "-listallnetworkservices")
	if err != nil {
		return nil, err
	}
	var services []string
	for i, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if i == 0 || line == "" || strings.HasPrefix(line, "*") {
			continue
		}
		services = append(services, line)
	}
	return services, nil
}

// Install points every enabled service at the PAC and returns what was there before.
func (m MacOS) Install(port int) (Backup, error) {
	services, err := m.Services()
	if err != nil {
		return nil, err
	}
	b := Backup{}
	for _, s := range services {
		url, on := m.current(s)
		b[s] = url + "\t" + on
		if _, err := m.Run("networksetup", "-setautoproxyurl", s, PACURL(port)); err != nil {
			return b, err
		}
		if _, err := m.Run("networksetup", "-setautoproxystate", s, "on"); err != nil {
			return b, err
		}
	}
	return b, nil
}

// Uninstall puts back each service's previous PAC URL and on/off state.
func (m MacOS) Uninstall(b Backup) error {
	for s, v := range b {
		url, on, _ := strings.Cut(v, "\t")
		if url != "" {
			if _, err := m.Run("networksetup", "-setautoproxyurl", s, url); err != nil {
				return err
			}
		}
		state := "off"
		if on == "Yes" {
			state = "on"
		}
		if _, err := m.Run("networksetup", "-setautoproxystate", s, state); err != nil {
			return err
		}
	}
	return nil
}

// current reads "URL: ..." and "Enabled: Yes|No" from -getautoproxyurl.
func (m MacOS) current(service string) (url, enabled string) {
	out, err := m.Run("networksetup", "-getautoproxyurl", service)
	if err != nil {
		return "", "No"
	}
	enabled = "No"
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "URL":
			if v = strings.TrimSpace(v); v != "(null)" {
				url = v
			}
		case "Enabled":
			enabled = strings.TrimSpace(v)
		}
	}
	return url, enabled
}
