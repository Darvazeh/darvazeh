// Package config keeps Darvazeh's files and settings in one data directory.
//
// The file names and settings.json keys match apps/linux/src/darvazeh/config.py,
// so a data directory can be shared between the Python and Go services.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// Settings is settings.json. Unknown keys are kept when saving.
type Settings struct {
	// Mode is "iran" (only Iranian sites go through Iran) or "all".
	Mode               string   `json:"mode"`
	Port               int      `json:"port"`
	AutoUpdateHours    float64  `json:"auto_update_hours"`
	HealthCheckSeconds float64  `json:"health_check_seconds"`
	AutoConnect        bool     `json:"auto_connect"`
	IranDomains        []string `json:"iran_domains"`
}

// Defaults are the settings used for keys that settings.json does not set.
func Defaults() Settings {
	return Settings{
		Mode: "iran", Port: 8899, AutoUpdateHours: 6, HealthCheckSeconds: 60,
		IranDomains: []string{
			"digikala.com", "aparat.com", "filimo.com", "telewebion.com",
			"varzesh3.com", "torob.com", "sheypoor.com", "digistyle.com",
			"namava.ir", "divar.ir", "snapp.ir", "cafebazaar.ir",
		},
	}
}

// DefaultDir is where Darvazeh keeps its files on this platform.
func DefaultDir() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Darvazeh")
	case "windows":
		if d, err := os.UserConfigDir(); err == nil { // %AppData%
			return filepath.Join(d, "Darvazeh")
		}
	}
	return filepath.Join(home, ".local", "share", "darvazeh")
}

// Dir is one data directory and the files in it.
type Dir struct {
	Path string
	mu   sync.Mutex
}

func New(path string) *Dir { return &Dir{Path: path} }

func (d *Dir) file(name string) string { return filepath.Join(d.Path, name) }

func (d *Dir) Proxies() string  { return d.file("proxies.json") }
func (d *Dir) Sources() string  { return d.file("sources.json") }
func (d *Dir) Custom() string   { return d.file("custom_proxies.txt") }
func (d *Dir) IRRanges() string { return d.file("ir_ranges.txt") }
func (d *Dir) Settings() string { return d.file("settings.json") }
func (d *Dir) Backup() string   { return d.file("sysproxy_backup.json") }
func (d *Dir) LogFile() string  { return d.file("darvazeh.log") }

// Ensure creates the directory.
func (d *Dir) Ensure() error { return os.MkdirAll(d.Path, 0o755) }

// LoadJSON reads path into v. A missing or broken file leaves v as it was.
func LoadJSON(path string, v any) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return json.Unmarshal(b, v) == nil
}

// SaveJSON writes v to path atomically.
func (d *Dir) SaveJSON(path string, v any) error {
	if err := d.Ensure(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// LoadSettings reads settings.json over the defaults.
func (d *Dir) LoadSettings() Settings {
	s := Defaults()
	LoadJSON(d.Settings(), &s)
	if s.Mode != "all" {
		s.Mode = "iran"
	}
	if s.Port <= 0 || s.Port > 65535 {
		s.Port = 8899
	}
	return s
}

// SaveSettings writes s, keeping keys this version does not know.
func (d *Dir) SaveSettings(s Settings) error {
	all := map[string]any{}
	LoadJSON(d.Settings(), &all)
	b, _ := json.Marshal(s)
	var known map[string]any
	_ = json.Unmarshal(b, &known)
	for k, v := range known {
		all[k] = v
	}
	return d.SaveJSON(d.Settings(), all)
}

// Log appends a time-stamped line to darvazeh.log and returns it.
func (d *Dir) Log(msg string) string {
	line := time.Now().Format("2006-01-02 15:04:05 ") + msg
	if d.Ensure() == nil {
		if f, err := os.OpenFile(d.LogFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			_, _ = f.WriteString(line + "\n")
			_ = f.Close()
		}
	}
	return line
}
