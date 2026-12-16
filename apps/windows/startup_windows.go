//go:build windows

package main

import (
	"golang.org/x/sys/windows/registry"
)

// Darvazeh starts at login through the per-user Run key: no administrator
// rights and no scheduled task needed.
const (
	runKey   = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue = "Darvazeh"
)

func startupEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

func setStartup(on bool, exe string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if on {
		return k.SetStringValue(runValue, `"`+exe+`" --background`)
	}
	if err := k.DeleteValue(runValue); err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}
